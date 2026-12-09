package app

import (
	"fmt"
	"math"
	"math/rand/v2"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/music"
)

// Infinite Canvas for Liked Songs, modeled directly after skiper73:
// a pure 2D GPU-translated infinite gallery grid (15vw square artwork slots,
// 5vw generous editorial spacing, neutral gallery canvas) with 1:1 drag-to-pan,
// 2D wheel/trackpad scroll, GSAP power3.out-style inertia deceleration (~1.05s),
// seamless bidirectional infinite wrapping via modulo slot pinning, click-to-play
// preview, and a Spin Wall glide that lands on and plays a random liked song.

const (
	canvasPoolCols = 8
	canvasPoolRows = 6
)

var (
	// Matches skiper73's measured GSAP power3.out deceleration (~1.0-1.2s).
	canvasGlideAnim = ui.Animation{Duration: 1050 * time.Millisecond, Ease: ui.CubicBezier(0.16, 1, 0.3, 1)}
	canvasFocusAnim = ui.Animation{Duration: 520 * time.Millisecond, Ease: ui.CubicBezier(0.16, 1, 0.3, 1)}
	canvasSpinAnim  = ui.Animation{Duration: 1450 * time.Millisecond, Ease: ui.CubicBezier(0.12, 0.90, 0.18, 1)}
	canvasHoverAnim = ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.12}}

	// skiper73 neutral gallery backdrop & crisp opaque-frosted HUD surfaces.
	canvasBgColor   = s.LightDark(s.Hex("#f5f4f3"), s.Hex("#111114"))
	canvasPillBg    = s.LightDark(s.RGBA(255, 255, 255, 0.94), s.RGBA(28, 28, 34, 0.92))
	canvasTopFade   = ui.LinearGradient{
		Angle: 180,
		Stops: []ui.GradientStop{
			{Color: s.LightDark(s.RGBA(245, 244, 243, 0.88), s.RGBA(17, 17, 20, 0.88)), At: 0},
			{Color: s.LightDark(s.RGBA(245, 244, 243, 0.68), s.RGBA(17, 17, 20, 0.68)), At: 0.60},
			{Color: s.LightDark(s.RGBA(245, 244, 243, 0), s.RGBA(17, 17, 20, 0)), At: 1},
		},
	}
	canvasBottomFade = ui.LinearGradient{
		Angle: 0,
		Stops: []ui.GradientStop{
			{Color: s.LightDark(s.RGBA(245, 244, 243, 0.86), s.RGBA(17, 17, 20, 0.86)), At: 0},
			{Color: s.LightDark(s.RGBA(245, 244, 243, 0.46), s.RGBA(17, 17, 20, 0.46)), At: 0.56},
			{Color: s.LightDark(s.RGBA(245, 244, 243, 0), s.RGBA(17, 17, 20, 0)), At: 1},
		},
	}
)

type canvasCell struct {
	wc, wr int
}

// canvasMetrics mirrors skiper73's 15vw square artwork slot + 5vw gap rhythm
// (192px cover + 64px gap = 256px pitch at 1280px width => 5x3 visible gallery).
func canvasMetrics(vw float32) (slot, gap, pitch float32) {
	slot = float32(math.Round(float64(vw * 0.15)))
	if slot < 152 {
		slot = 152
	} else if slot > 220 {
		slot = 220
	}
	gap = float32(math.Round(float64(vw * 0.05)))
	if gap < 40 {
		gap = 40
	} else if gap > 72 {
		gap = 72
	}
	return slot, gap, slot + gap
}

// pinnedCanvasCell returns the unique world cell congruent to (pc, pr) modulo
// the pool dimensions that sits closest to (centerCol, centerRow). Only the
// single off-screen column or row crossing the wrap boundary ever updates.
func pinnedCanvasCell(pc, pr int, centerCol, centerRow float32) canvasCell {
	wc := pc + canvasPoolCols*int(math.Round(float64(centerCol-float32(pc))/float64(canvasPoolCols)))
	wr := pr + canvasPoolRows*int(math.Round(float64(centerRow-float32(pr))/float64(canvasPoolRows)))
	return canvasCell{wc: wc, wr: wr}
}

// canvasRowStride picks a row stride so adjacent horizontal and vertical slots
// always display distinct liked songs whenever len(tracks) permits.
func canvasRowStride(n int) int {
	if n <= 1 {
		return 1
	}
	start := 5
	if n < 6 {
		start = 2
	}
	for stride := start; stride < start+n+4; stride++ {
		r := stride % n
		if r == 0 {
			continue
		}
		if n > 3 && (r == 1 || r == n-1) {
			continue
		}
		return stride
	}
	return 1
}

func canvasTrackIndex(wc, wr, n, rowStride int) int {
	if n <= 1 {
		return 0
	}
	return modIdx(wc+wr*rowStride, n)
}

// likedInfiniteCanvasSkeleton renders a matching 5x3 skiper73 gallery shimmer
// on the same neutral canvas backdrop so the first load of Liked Songs never
// flashes the legacy track-list layout.
func (a *app) likedInfiniteCanvasSkeleton() {
	c := ui.Current()
	sz := c.Size()
	sh := a.pageShimmer()

	ui.Box().Key("liked-canvas-skeleton").Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Overflow(s.Clip),
		s.Background(canvasBgColor),
	).Children(func() {
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0),
			ui.LivePose(func() s.Transform {
				win := sz.Get()
				slot, _, _ := canvasMetrics(win.Width)
				return s.Transform{
					X: (win.Width - slot) / 2,
					Y: (win.Height - slot) / 2,
				}
			}),
		).Children(func() {
			for wc := -2; wc <= 2; wc++ {
				for wr := -1; wr <= 1; wr++ {
					col, row := wc, wr
					ui.Box().Key(fmt.Sprintf("canvas-skel-%d-%d", col, row)).Style(
						s.Position(s.Absolute), s.Left(0), s.Top(0),
						s.Width(func() s.Length { slot, _, _ := canvasMetrics(sz.Get().Width); return s.Length(slot) }),
						s.Height(func() s.Length { slot, _, _ := canvasMetrics(sz.Get().Width); return s.Length(slot) }),
						s.Radius(2),
						s.Pose(func() s.Transform {
							_, _, pitch := canvasMetrics(sz.Get().Width)
							return s.Transform{X: float32(col) * pitch, Y: float32(row) * pitch}
						}),
					).Draw(func(pr *ui.Painter, r ui.Rect) {
						sh.paint(pr, r, 2)
					})
				}
			}
		})

		ui.Box().Key("liked-skel-top-mist").Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0),
			s.Height(categoryHeaderHeight),
		).PassThrough(true).Children(func() {
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
				ui.GradientFill(canvasTopFade),
			).PassThrough(true)
		})
		ui.Box().Key("liked-skel-bottom-mist").Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0),
			s.Height(116),
		).PassThrough(true).Children(func() {
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
				ui.GradientFill(canvasBottomFade),
			).PassThrough(true)
		})
	})
}

// likedInfiniteCanvas renders Liked Songs as a skiper73 Infinite Canvas:
// pure 2D GPU-translated gallery wrapping infinitely in all directions.
func (a *app) likedInfiniteCanvas(tracks []music.Track) {
	n := len(tracks)
	if n == 0 {
		a.empty(T("Songs you like will show here"))
		return
	}
	c := ui.Current()
	sz := c.Size()
	p := a.pal
	lib := a.library
	rowStride := canvasRowStride(n)

	// Pre-fetch one extra page if we have only a small first page and more exist.
	if n < 60 && lib.likedPaged.more && !lib.likedPaged.loading {
		a.loadLikedPage(lib)
	}

	initPos := a.likedCanvasPos.Peek()
	camCol := ui.NewAnimated(initPos.X, canvasGlideAnim)
	camRow := ui.NewAnimated(initPos.Y, canvasGlideAnim)

	// Target coordinates for accumulating smooth wheel/trackpad glides.
	targetCol := initPos.X
	targetRow := initPos.Y

	pendingSpinIdx := -1
	spinning := a.likedCanvasSpin
	hoverIdx := ui.NewSignal(-1)

	metricsMemo := ui.NewMemo(func() struct{ slot, gap, pitch float32 } {
		slot, gap, pitch := canvasMetrics(sz.Get().Width)
		return struct{ slot, gap, pitch float32 }{slot, gap, pitch}
	})

	playingMemo := ui.NewMemo(func() int {
		tr := a.ps.track.Get()
		if tr == nil {
			return -1
		}
		for i := range tracks {
			if sameTrack(&tracks[i], tr) {
				return i
			}
		}
		return -1
	})

	syncPos := func(col, row float32) {
		a.likedCanvasPos.Set(ui.Point{X: col, Y: row})
	}

	cancelSpin := func() {
		if pendingSpinIdx >= 0 || spinning.Peek() {
			pendingSpinIdx = -1
			spinning.Set(false)
		}
	}

	playTrackAt := func(idx int) {
		if idx < 0 || idx >= len(tracks) || tracks[idx].Unavailable {
			return
		}
		if idx == playingMemo.Peek() {
			a.pl.TogglePlay()
			return
		}
		a.pl.PlayQueue(tracks, idx)
	}

	// Center cell (wc, wr) directly in the middle of the viewport.
	focusCell := func(wc, wr int, anim ui.Animation) {
		targetCol = float32(wc)
		targetRow = float32(wr)
		if c.Preferences().ReduceMotion {
			camCol.Jump(targetCol)
			camRow.Jump(targetRow)
		} else {
			camCol.Animate(targetCol, anim)
			camRow.Animate(targetRow, anim)
		}
		syncPos(targetCol, targetRow)
	}

	spinWall := func() {
		curWC := int(math.Round(float64(camCol.Peek())))
		curWR := int(math.Round(float64(camRow.Peek())))
		curPlay := playingMemo.Peek()

		dirX := 1
		if rand.IntN(2) == 0 {
			dirX = -1
		}
		dirY := 1
		if rand.IntN(2) == 0 {
			dirY = -1
		}
		destWC := curWC + dirX*(5+rand.IntN(4))
		destWR := curWR + dirY*(2+rand.IntN(3))
		for tries := 0; tries < 8 && n > 1; tries++ {
			idx := canvasTrackIndex(destWC, destWR, n, rowStride)
			if idx != curPlay && !tracks[idx].Unavailable {
				break
			}
			destWC += dirX
		}
		pick := canvasTrackIndex(destWC, destWR, n, rowStride)

		if c.Preferences().ReduceMotion {
			pendingSpinIdx = -1
			spinning.Set(false)
			focusCell(destWC, destWR, canvasSpinAnim)
			a.pl.PlayQueue(tracks, pick)
			return
		}
		pendingSpinIdx = pick
		spinning.Set(true)
		focusCell(destWC, destWR, canvasSpinAnim)
	}

	// Automatically start playing the landed track once the spin settles.
	ui.Watch(func() bool {
		return camCol.Settled() && camRow.Settled()
	}, func(done, _ bool) {
		if !done {
			return
		}
		syncPos(camCol.Peek(), camRow.Peek())
		if pendingSpinIdx >= 0 {
			idx := pendingSpinIdx
			pendingSpinIdx = -1
			spinning.Set(false)
			if idx < len(tracks) && !tracks[idx].Unavailable {
				a.pl.PlayQueue(tracks, idx)
			}
		}
	})

	// Keyboard controls: arrow keys step one tile, R spins the canvas.
	ui.Show(func() bool { return !a.hasOverlayOpen() }, func() {
		step := func(dc, dr int) {
			cancelSpin()
			wc := int(math.Round(float64(targetCol))) + dc
			wr := int(math.Round(float64(targetRow))) + dr
			focusCell(wc, wr, canvasFocusAnim)
		}
		ui.Shortcut(0, ui.KeyLeft, func() { step(-1, 0) })
		ui.Shortcut(0, ui.KeyRight, func() { step(1, 0) })
		ui.Shortcut(0, ui.KeyUp, func() { step(0, -1) })
		ui.Shortcut(0, ui.KeyDown, func() { step(0, 1) })
		ui.Shortcut(0, ui.KeyR, spinWall)
	})

	// 1:1 drag-to-pan with GSAP power3.out inertia deceleration on release.
	var (
		down          bool
		dragging      bool
		suppressClick bool
		startX        float32
		startY        float32
		startCol      float32
		startRow      float32
		lastX         float32
		lastY         float32
		lastAt        time.Time
		velCol        float32
		velRow        float32
	)

	handlePointer := func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		pitch := metricsMemo.Peek().pitch
		switch ev.Kind {
		case ui.PointerPress:
			cancelSpin()
			camCol.Stop()
			camRow.Stop()
			down = true
			dragging = false
			suppressClick = false
			startX, startY = ev.Window.X, ev.Window.Y
			lastX, lastY = startX, startY
			lastAt = c.Now()
			startCol, startRow = camCol.Peek(), camRow.Peek()
			targetCol, targetRow = startCol, startRow
			velCol, velRow = 0, 0
		case ui.PointerMove:
			if !down {
				return
			}
			dx := ev.Window.X - startX
			dy := ev.Window.Y - startY
			if !dragging && math.Hypot(float64(dx), float64(dy)) > 5 {
				dragging = true
				suppressClick = true
				hoverIdx.Set(-1)
			}
			if dragging {
				now := c.Now()
				if dt := now.Sub(lastAt).Seconds(); dt > 0.001 {
					instCol := -(ev.Window.X - lastX) / pitch / float32(dt)
					instRow := -(ev.Window.Y - lastY) / pitch / float32(dt)
					velCol = velCol*0.35 + instCol*0.65
					velRow = velRow*0.35 + instRow*0.65
					lastX, lastY = ev.Window.X, ev.Window.Y
					lastAt = now
				}
				nextCol := startCol - dx/pitch
				nextRow := startRow - dy/pitch
				targetCol, targetRow = nextCol, nextRow
				camCol.Jump(nextCol)
				camRow.Jump(nextRow)
				syncPos(nextCol, nextRow)
			}
		case ui.PointerRelease, ui.PointerCancel:
			if !down {
				return
			}
			down = false
			if dragging {
				dragging = false
				curCol, curRow := camCol.Peek(), camRow.Peek()
				coastCol := max(float32(-3.0), min(float32(3.0), velCol*0.32))
				coastRow := max(float32(-2.4), min(float32(2.4), velRow*0.32))
				targetCol = curCol + coastCol
				targetRow = curRow + coastRow
				if math.Hypot(float64(coastCol), float64(coastRow)) > 0.05 && !c.Preferences().ReduceMotion {
					camCol.Animate(targetCol, canvasGlideAnim)
					camRow.Animate(targetRow, canvasGlideAnim)
					syncPos(targetCol, targetRow)
				} else {
					syncPos(curCol, curRow)
				}
			}
		}
	}

	// Smooth 2D wheel / trackpad scroll matching skiper73's 1:1 delta glide.
	handleScroll := func(ev ui.ScrollEvent) bool {
		if ev.DX == 0 && ev.DY == 0 {
			return false
		}
		cancelSpin()
		pitch := metricsMemo.Peek().pitch
		dCol := ev.DX / pitch
		dRow := ev.DY / pitch
		if ev.Momentum || c.Preferences().ReduceMotion {
			nextCol := camCol.Peek() + dCol
			nextRow := camRow.Peek() + dRow
			targetCol, targetRow = nextCol, nextRow
			camCol.Jump(nextCol)
			camRow.Jump(nextRow)
			syncPos(nextCol, nextRow)
			return true
		}
		targetCol += dCol
		targetRow += dRow
		camCol.Animate(targetCol, canvasGlideAnim)
		camRow.Animate(targetRow, canvasGlideAnim)
		syncPos(targetCol, targetRow)
		return true
	}

	stage := ui.Box().Key("liked-infinite-canvas").Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Overflow(s.Clip),
		s.Background(canvasBgColor),
		s.Cursor(s.CursorGrab),
	)
	stage.OnPointer(handlePointer)
	stage.OnScroll(handleScroll)

	stage.Children(func() {
		// Single pure-2D GPU-translated plane: moves every tile in one transform
		// with zero 3D perspective overhead and zero per-frame relayout.
		plane := ui.Box().Key("liked-canvas-plane").Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0),
			ui.LivePose(func() s.Transform {
				win := sz.Get()
				m := metricsMemo.Get()
				// Place world cell (camCol, camRow) dead-center in the viewport.
				tx := (win.Width-m.slot)/2 - camCol.Get()*m.pitch
				ty := (win.Height-m.slot)/2 - camRow.Get()*m.pitch
				return s.Transform{X: tx, Y: ty}
			}),
		)

		plane.Children(func() {
			for pc := range canvasPoolCols {
				for pr := range canvasPoolRows {
					slotC, slotR := pc, pr
					cellMemo := ui.NewMemo(func() canvasCell {
						return pinnedCanvasCell(slotC, slotR, camCol.Get(), camRow.Get())
					})

					ui.Box().Key(fmt.Sprintf("canvas-slot-%d-%d", slotC, slotR)).Style(
						s.Position(s.Absolute),
						s.Left(0), s.Top(0),
						s.Width(func() s.Length { return s.Length(metricsMemo.Get().slot) }),
						s.Height(func() s.Length { return s.Length(metricsMemo.Get().slot) }),
						s.Pose(func() s.Transform {
							cell := cellMemo.Get()
							m := metricsMemo.Get()
							return s.Transform{
								X: float32(cell.wc) * m.pitch,
								Y: float32(cell.wr) * m.pitch,
							}
						}),
					).Children(func() {
						ui.DynamicOn(cellMemo.Get, func(cell canvasCell) {
							idx := canvasTrackIndex(cell.wc, cell.wr, n, rowStride)
							tr := tracks[idx]
							isPlaying := ui.NewMemo(func() bool { return playingMemo.Get() == idx })
							isHovered := ui.NewMemo(func() bool { return hoverIdx.Get() == idx })

							lift := ui.AnimateTo(func() float32 {
								switch {
								case isPlaying.Get():
									return 1.04
								case isHovered.Get():
									return 1.025
								default:
									return 1
								}
							}, canvasHoverAnim)

							tile := ui.ButtonBase().Key("canvas-tile").Style(
								s.Width(s.Fill), s.Height(s.Fill),
								s.Radius(2), s.Overflow(s.Clip),
								s.Cursor(s.CursorPointer),
								s.Dynamic(func() s.Attr {
									if isPlaying.Get() {
										return s.Shadow(s.BoxShadow{X: 0, Y: 16, Blur: 32, Spread: -10, Color: p.cardShade})
									}
									return s.Of()
								}),
								ui.LivePose(ui.AnimatedPose{Scale: lift}),
							).FocusRing(false).Label(tr.Name).ContextMenu(a.songItems(&tr, ""))

							if tr.Unavailable {
								tile.Style(s.Opacity(0.4))
							}

							tile.OnPointer(handlePointer)
							tile.OnHover(func(in bool) {
								if in && !dragging {
									hoverIdx.Set(idx)
								} else if !in && hoverIdx.Peek() == idx {
									hoverIdx.Set(-1)
								}
							})
							tile.OnClick(func() {
								if suppressClick {
									suppressClick = false
									return
								}
								cancelSpin()
								playTrackAt(idx)
							})

							tile.Children(func() {
								a.coverFillFallback(tr.Album.ImageURL, tr.Name, 400, 2)

								// Editorial hover caption revealing song title & artist cleanly on demand.
								ui.Show(isHovered, func() {
									ui.Column().Key("canvas-caption").Style(
										s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
										s.Padding(12), s.Gap(2), s.Justify(s.End), s.TextColor(white),
										ui.GradientFill(ui.LinearGradient{
											Angle: 0,
											Stops: []ui.GradientStop{
												{Color: s.RGBA(0, 0, 0, 0.78), At: 0},
												{Color: s.RGBA(0, 0, 0, 0.25), At: 0.45},
												{Color: s.Transparent, At: 1},
											},
										}),
									).PassThrough(true).Children(func() {
										ui.Text(tr.Name).Style(s.FontSize(13), s.FontWeight(700), s.SingleLine(true))
										if artist := tr.ArtistNames(); artist != "" {
											ui.Text(artist).Style(s.FontSize(11), s.TextColor(white.Alpha(0.76)), s.SingleLine(true))
										}
									})
								})

								// Playing indicator border + subtle corner play badge.
								ui.Show(isPlaying, func() {
									ui.Box().Style(
										s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
										s.BorderWidth(2.5), s.BorderColor(p.accent),
									).PassThrough(true)
								})
							})
						})
					})
				}
			}
		})

		// Progressive top gradient blur matching Home's headerBackdrop.
		ui.Box().Key("liked-canvas-top-mist").Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0),
			s.Height(categoryHeaderHeight), s.ZIndex(30),
		).PassThrough(true).Children(func() {
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
			).PassThrough(true).Material(glass.Blur{
				Radius: 20,
				Mask:   headerBlurMask,
			})
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
				ui.GradientFill(canvasTopFade),
			).PassThrough(true)
		})

		// Progressive bottom gradient blur matching Home's bottom-mist.
		ui.Box().Key("liked-canvas-bottom-mist").Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0),
			s.Height(116), s.ZIndex(30),
		).PassThrough(true).Children(func() {
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
			).PassThrough(true).Material(glass.Blur{
				Radius: 16,
				Mask:   bottomMistMask,
			})
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
				ui.GradientFill(canvasBottomFade),
			).PassThrough(true)
		})

		// Bottom floating Spin dock pinned cleanly at its fixed position above
		// the player bar area, staying stationary regardless of Playbar state.
		ui.Row().Key("liked-wall-dock-wrap").Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(playerBarHeight+14),
			s.ZIndex(40), s.Justify(s.Center),
		).PassThrough(true).Children(func() {
			ui.Row().Key("liked-wall-dock").Style(
				s.Height(44), s.Padding(0, 6, 0, 16), s.Radius(22),
				s.Align(s.Center), s.Gap(12),
				s.Background(canvasPillBg),
				s.BorderWidth(1), s.BorderColor(p.barLine),
				s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 28, Spread: -8, Color: p.cardShade}),
			).Children(func() {
				ui.Column().Style(s.Gap(1), s.MaxWidth(230), s.MinWidth(136)).Children(func() {
					ui.Text(func() string {
						if spinning.Get() {
							return T("Spinning…")
						}
						if hi := hoverIdx.Get(); hi >= 0 && hi < len(tracks) {
							return tracks[hi].Name
						}
						if pi := playingMemo.Get(); pi >= 0 && pi < len(tracks) {
							return tracks[pi].Name
						}
						return a.builtinTitle("liked")
					}).Style(s.FontSize(12.5), s.FontWeight(600), s.TextColor(p.text), s.SingleLine(true))
					ui.Text(func() string {
						if spinning.Get() {
							return T("Drag or scroll to drift · Click to preview")
						}
						if hi := hoverIdx.Get(); hi >= 0 && hi < len(tracks) {
							if artist := tracks[hi].ArtistNames(); artist != "" {
								return artist
							}
						}
						if pi := playingMemo.Get(); pi >= 0 && pi < len(tracks) {
							if artist := tracks[pi].ArtistNames(); artist != "" {
								return artist
							}
						}
						return T("Drag or scroll to drift · Click to preview")
					}).Style(s.FontSize(10.5), s.TextColor(p.muted), s.SingleLine(true))
				})

				spinBtn := ui.ButtonBase().Key("liked-wall-spin").Style(
					s.Height(32), s.Padding(0, 14), s.Radius(16),
					s.Align(s.Center), s.Justify(s.Center), s.Gap(6),
					s.Background(p.button), s.TextColor(p.onButton),
					s.Hover(s.Background(pillHoverColor(p.button))),
					iconButtonFeedback(pillBtnTransition, 0.95),
				).FocusRing(false).Label(T("Spin Wall"))
				spinBtn.Children(func() {
					ui.Icon(iconShuffle).Style(s.Width(13), s.Height(13), s.TextColor(p.onButton))
					ui.Text(func() string {
						if spinning.Get() {
							return T("Spinning…")
						}
						return T("Spin Wall")
					}).Style(s.FontSize(12), s.FontWeight(700), s.TextColor(p.onButton), s.SingleLine(true))
				})
				spinBtn.OnClick(spinWall)
			})
		})
	})
}
