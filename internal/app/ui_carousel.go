package app

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/music"
)

const (
	// carouselStep is the horizontal drag/swipe distance (DIPs) that moves one slide.
	carouselStep = 190
	// carouselFocal is the virtual perspective focal distance matching skiper47's
	// coverflowEffect (depth: 100, modifier: 2.5 => 250pt depth per slide).
	carouselFocal = 760
	carouselDepth = 250
	// carouselMaxDots switches from individual dots to a compact counter pill on huge lists.
	carouselMaxDots = 12
)

var carouselDotTr = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 220 * time.Millisecond, Ease: cardSmoothEase}, Colors: true, Pose: true})

// coverflowPose computes the skiper47 forward-perspective coverflow geometry for
// a card at signed slide offset d (0 = centered, ±1 = adjacent, ±2 = outer wing).
// Keeping visible cards opaque prevents stacked cover edges from bleeding through;
// fadeLimit controls where far-back cards smoothly fade out (1.5 for 3-4 items so
// even 4-item lists stay symmetric, 2.5 for 5+ items).
func coverflowPose(d, cardSize, fadeLimit float32) (tx, ty, scale, opacity float32, z int) {
	absD := float32(math.Abs(float64(d)))
	sign := float32(1)
	if d < 0 {
		sign = -1
	}

	// True forward-perspective foreshortening (rotate: 0, depth: 100 * modifier: 2.5).
	scale = carouselFocal / (carouselFocal + absD*carouselDepth)

	// Perspective horizontal spacing: immediate neighbors tuck cleanly behind the
	// center card and outer wings compress further toward the horizon.
	near := min(absD, 1)
	far := max(float32(0), absD-1)
	tx = sign * cardSize * (0.76*near + 0.56*far)

	// Gentle downward drop for depth grounding.
	ty = absD * 5

	// Keep overlapping cards solid so rear edges never bleed through; fade only at horizon.
	fadeStart := fadeLimit - 0.35
	switch {
	case absD <= fadeStart:
		opacity = 1
	case absD <= fadeLimit:
		opacity = 1 - (absD-fadeStart)/0.35
	default:
		opacity = 0
	}

	// Higher ZIndex for cards closer to center so painting and hit-testing match depth.
	z = int(math.Round(float64(100 - absD*25)))
	return tx, ty, scale, opacity, z
}

// playlistCarouselItem pairs a playlist with its playback, navigation, and menu callbacks.
type playlistCarouselItem struct {
	pl music.Playlist
	coverActions
}

// playlistCarousel renders a skiper47-inspired forward-perspective coverflow carousel
// across the full gallery viewport: large centered focal cover, depth-scaled flanking
// covers, mouse drag + trackpad horizontal swipe, focused metadata bar, and clickable
// pagination dots (no side arrows).
func (a *app) playlistCarousel(key string, items []playlistCarouselItem, activeIdx *ui.Signal[int]) {
	n := len(items)
	if n == 0 {
		return
	}
	c := ui.Current()
	sz := c.Size()
	p := a.pal

	motion := newCarouselMotion(activeIdx, n, carouselStep, 2)

	fadeLimit := float32(2.50)
	if n <= 4 {
		fadeLimit = 1.55
	}

	// Generous skiper47-scale focal cover sized to the full gallery viewport.
	cardSizeFn := func() float32 {
		win := sz.Get()
		if win.Width <= 0 || win.Height <= 0 {
			return 340
		}
		availH := max(float32(200), win.Height-detailHeaderHeight-playerBarHeight-152)
		byW := win.Width * 0.34
		byH := availH * 0.88
		return min(float32(368), max(float32(200), min(byW, byH)))
	}

	ui.Column().Key("carousel-"+key).Style(
		s.Width(s.Fill), s.Align(s.Center), s.Gap(18),
	).Children(func() {
		// Perspective card stage spanning the full window width.
		stage := ui.Box().Key("stage").Style(
			s.Width(s.Fill),
			s.Height(func() s.Length { return s.Length(cardSizeFn() + 56) }),
			s.Cursor(s.CursorGrab),
		)
		stage.OnPointer(motion.pointer)
		stage.OnScroll(motion.scroll)

		stage.Children(func() {
			for i := range items {
				idx := i
				it := items[i]
				pl := it.pl

				visible := ui.NewMemo(func() bool {
					return math.Abs(float64(wrapDelta(idx, motion.position.Get(), n))) <= float64(fadeLimit+0.05)
				})

				ui.Show(visible, func() {
					hovered := ui.NewSignal(false)
					btnHovered := ui.NewSignal(false)
					isCenter := ui.NewMemo(func() bool {
						return modIdx(activeIdx.Get(), n) == idx
					})
					centerHover := ui.NewMemo(func() bool {
						return isCenter.Get() && (hovered.Get() || btnHovered.Get())
					})

					slide := ui.Box().Key(pl.ID).Style(
						s.Position(s.Absolute),
						s.Top(20),
						s.Left(func() s.Length {
							winW := sz.Get().Width
							cs := cardSizeFn()
							return s.Length(max(0, (winW-cs)/2))
						}),
						s.Width(func() s.Length { return s.Length(cardSizeFn()) }),
						s.Height(func() s.Length { return s.Length(cardSizeFn()) }),
						s.ZIndex(func() int {
							_, _, _, _, z := coverflowPose(wrapDelta(idx, motion.position.Get(), n), cardSizeFn(), fadeLimit)
							return z
						}),
						ui.LivePose(func() s.Transform {
							d := wrapDelta(idx, motion.position.Get(), n)
							tx, ty, sc, _, _ := coverflowPose(d, cardSizeFn(), fadeLimit)
							if centerHover.Get() {
								sc *= 1.018
								ty -= 3
							}
							return s.Transform{X: tx, Y: ty, Scale: sc}
						}),
						ui.LiveOpacity(func() float32 {
							_, _, _, op, _ := coverflowPose(wrapDelta(idx, motion.position.Get(), n), cardSizeFn(), fadeLimit)
							return op
						}),
					)
					slide.OnHover(func(in bool) { hovered.Set(in) })
					slide.Children(func() {
						art := ui.ButtonBase().Key("cover").Style(
							s.Width(s.Fill), s.Height(s.Fill), s.Radius(20),
							s.BorderWidth(1), s.BorderColor(coverBorderTint),
							s.Dynamic(func() s.Attr {
								if isCenter.Get() {
									if centerHover.Get() {
										return s.Shadow(s.BoxShadow{X: 0, Y: 24, Blur: 50, Spread: -8, Color: p.cardShade})
									}
									return s.Shadow(s.BoxShadow{X: 0, Y: 18, Blur: 42, Spread: -8, Color: p.cardShade})
								}
								return s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 24, Spread: -6, Color: p.cardShade})
							}),
							s.Pressed(s.Scale(0.985)),
							cardLiftAnim,
						).FocusRing(false).Label(pl.Name).ContextMenu(it.menu)
						art.OnPointer(motion.pointer)
						art.Children(func() {
							a.coverFillFallback(pl.ImageURL, pl.Name, 600, 20)
						})
						art.OnClick(func() {
							if motion.consumeDragClick() {
								return
							}
							if isCenter.Peek() {
								if it.open != nil {
									it.open()
								}
								return
							}
							motion.focus(idx)
						})
						if it.play != nil {
							a.coverPlayButton(centerHover, btnHovered, pl.Name, it.play)
						}
					})
				})
			}
		})

		// Centered metadata & actions for the active playlist.
		ui.Dynamic(func() {
			cur := modIdx(activeIdx.Get(), n)
			it := items[cur]
			pl := it.pl
			sub := playlistLine(&pl)

			ui.Column().Key("active-meta").Style(
				s.Align(s.Center), s.Gap(4), s.MaxWidth(420),
			).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
					titleBtn := ui.ButtonBase().Key("active-title").Style(
						s.Align(s.Center), s.Justify(s.Center),
						s.Hover(s.Opacity(0.72)),
						hoverOpacity15,
					).FocusRing(false)
					titleBtn.Children(func() {
						ui.Text(pl.Name).Style(
							s.FontSize(17), s.FontWeight(600), s.TextColor(cardTitleColor),
							s.SingleLine(true), s.MaxWidth(400),
						)
					})
					if it.open != nil {
						titleBtn.OnClick(it.open)
					}

					a.coverMoreButton("active-more", 24, 6, it.menu)
				})
				if sub != "" {
					ui.Text(sub).Style(
						s.FontSize(12.5), s.FontWeight(400), s.TextColor(cardSubColor),
						s.FontFeatures("tnum"), s.SingleLine(true),
					)
				}
			})
		})

		// Clickable pagination dots (or compact counter when there are many playlists).
		if n <= carouselMaxDots {
			ui.Row().Key("dots").Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(6), s.Margin(2, 0, 0, 0)).Children(func() {
				for i := range items {
					idx := i
					pl := items[i].pl
					active := ui.NewMemo(func() bool {
						return modIdx(activeIdx.Get(), n) == idx
					})
					dot := ui.ButtonBase().Key(fmt.Sprintf("dot-%d", idx)).Style(
						s.Height(6), s.Radius(3),
						s.Dynamic(func() s.Attr {
							if active.Get() {
								return s.Of(s.Width(18), s.Background(p.text))
							}
							return s.Of(s.Width(6), s.Background(p.line), s.Hover(s.Background(p.muted)))
						}),
						carouselDotTr,
					).FocusRing(false).Label(fmt.Sprintf("%s %d", pl.Name, idx+1)).Tooltip(pl.Name)
					dot.OnClick(func() { motion.focus(idx) })
				}
			})
		} else {
			ui.Text(func() string {
				return fmt.Sprintf("%d / %d", modIdx(activeIdx.Get(), n)+1, n)
			}).Style(s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(p.muted), s.Margin(2, 0, 0, 0))
		}
	})
}

// playlistCompactGallery centers 1-2 playlists at generous gallery scale when
// a tab has too few playlists for the perspective coverflow ring.
func (a *app) playlistCompactGallery(key string, items []playlistCarouselItem) {
	sz := ui.Current().Size()
	cardW := func() float32 {
		win := sz.Get()
		if win.Width <= 0 || win.Height <= 0 {
			return 260
		}
		availH := max(float32(200), win.Height-detailHeaderHeight-playerBarHeight-130)
		limit := float32(300)
		if len(items) == 2 {
			limit = 260
		}
		return min(limit, max(float32(180), min(win.Width*0.28, availH*0.78)))
	}
	ui.Row().Key("compact-"+key).Style(
		s.Align(s.Start), s.Justify(s.Center), s.Gap(32),
	).Children(func() {
		for i := range items {
			it := items[i]
			pl := it.pl
			ui.Box().Key(pl.ID).Style(s.Width(func() s.Length { return s.Length(cardW()) })).Children(func() {
				a.coverCardFull(pl.Name, pl.ImageURL, playlistLine(&pl), it.coverActions).Key(pl.ID)
			})
		}
	})
}
