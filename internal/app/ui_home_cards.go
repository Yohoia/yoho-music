package app

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/music"
)

var (
	accordionSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: 0.08}}
	deckMorphSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 460 * time.Millisecond, Bounce: 0.12}}
	accordionScrim  = ui.LinearGradient{
		Angle: 180,
		Stops: []ui.GradientStop{
			{Color: s.Transparent, At: 0.24},
			{Color: s.RGBA(10, 10, 14, 0.34), At: 0.62},
			{Color: s.RGBA(10, 10, 14, 0.78), At: 1},
		},
	}
	deckScrim = ui.LinearGradient{
		Angle: 180,
		Stops: []ui.GradientStop{
			{Color: s.RGBA(10, 10, 14, 0.14), At: 0},
			{Color: s.RGBA(10, 10, 14, 0.22), At: 0.45},
			{Color: s.RGBA(10, 10, 14, 0.76), At: 1},
		},
	}
	stationHoverAnim = ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}
	stationPtrSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.05}}
)

type deckCardSlot struct {
	fx, fw float32 // horizontal position and width as fractions of container width (excluding gaps)
	gx, gw float32 // gap offsets in DIPs: left = fx*W + gx, width = fw*W + gw
	y, h   float32 // vertical position and height in DIPs
}

// deckCardLayout returns the target geometry of card idx inside a fixed-height
// skiper23 Minimal Card Expand deck combining topSec (topN cards) and botSec
// (botN cards). At rest (expanded == -1), cards arrange in a 2-row bento grid
// (topN on row 1, botN on row 2); when expanded == k, card k morphs into a
// full-width top hero while the remaining cards form a horizontal bottom strip.
func deckCardLayout(idx, topN, botN, expanded int) deckCardSlot {
	const (
		deckH   = float32(332)
		gap     = float32(14)
		restH   = (deckH - gap) / 2 // 159
		heroH   = float32(204)
		miniH   = deckH - heroH - gap // 114
		miniTop = heroH + gap         // 218
	)
	total := topN + botN
	if expanded < 0 || expanded >= total {
		if idx < topN {
			n := float32(topN)
			i := float32(idx)
			// cardW = (W - (n-1)*gap)/n = (1/n)*W - ((n-1)/n)*gap
			// left  = i*(cardW + gap)  = (i/n)*W + (i/n)*gap
			return deckCardSlot{
				fx: i / n,
				gx: (i / n) * gap,
				fw: 1 / n,
				gw: -((n - 1) / n) * gap,
				y:  0,
				h:  restH,
			}
		}
		n := float32(botN)
		i := float32(idx - topN)
		return deckCardSlot{
			fx: i / n,
			gx: (i / n) * gap,
			fw: 1 / n,
			gw: -((n - 1) / n) * gap,
			y:  restH + gap,
			h:  restH,
		}
	}

	if idx == expanded {
		return deckCardSlot{fx: 0, gx: 0, fw: 1, gw: 0, y: 0, h: heroH}
	}
	rank := idx
	if idx > expanded {
		rank--
	}
	n := float32(total - 1)
	i := float32(rank)
	return deckCardSlot{
		fx: i / n,
		gx: (i / n) * gap,
		fw: 1 / n,
		gw: -((n - 1) / n) * gap,
		y:  miniTop,
		h:  miniH,
	}
}

func deckIconForLink(l music.Link, inTop bool, idx int) *ui.SVG {
	if inTop {
		if idx == 0 {
			return iconClock
		}
		return iconCharts
	}
	switch idx % 3 {
	case 0:
		return iconCalendar
	case 1:
		return iconCompass
	default:
		return iconPlaylist
	}
}

// homeLinkExpandDeck merges two consecutive Home link sections (e.g. "我的音乐"
// and "为你推荐") into a single skiper23-inspired Minimal Card Expand bento deck.
// At rest cards form a crisp 2-row bento grid; clicking a card's "..." button
// smoothly morphs it into a full-width hero while the remaining cards glide into
// a compact bottom strip for one-click swapping.
func (a *app) homeLinkExpandDeck(topSec, botSec *music.Section) {
	c := ui.Current()
	sz := c.Size()
	p := a.pal

	type deckEntry struct {
		link    music.Link
		section string
		inTop   bool
		secIdx  int
	}
	topN := len(topSec.Links)
	botN := len(botSec.Links)
	entries := make([]deckEntry, 0, topN+botN)
	for i, l := range topSec.Links {
		entries = append(entries, deckEntry{link: l, section: topSec.Title, inTop: true, secIdx: i})
	}
	for i, l := range botSec.Links {
		entries = append(entries, deckEntry{link: l, section: botSec.Title, inTop: false, secIdx: i})
	}
	if len(entries) == 0 {
		return
	}

	expanded := ui.NewSignal(-1)

	// Esc collapses an expanded card back to the resting bento grid.
	ui.Show(func() bool { return expanded.Get() >= 0 && !a.hasOverlayOpen() }, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { expanded.Set(-1) })
	})

	ui.Column().Key("home-link-deck").Style(
		s.Width(s.Fill),
		s.Padding(0, 12, cardRowGap, 12),
		s.Gap(12),
	).Children(func() {
		// Compact unified header showing both paired section labels.
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			if topSec.Title != "" {
				ui.Text(topSec.Title).Style(s.FontSize(16), s.FontWeight(600), s.TextColor(p.text))
			}
			if topSec.Title != "" && botSec.Title != "" {
				ui.Text("·").Style(s.FontSize(15), s.FontWeight(600), s.TextColor(p.faint))
			}
			if botSec.Title != "" {
				ui.Text(botSec.Title).Style(s.FontSize(16), s.FontWeight(600), s.TextColor(p.text))
			}
		})

		// Fixed-height morphing stage (332pt in both resting and expanded states).
		stage := ui.Box().Key("deck-stage").Style(
			s.Width(s.Fill),
			s.Height(332),
		)

		widthFn := func() float32 {
			pw := paperContentWidth(sz.Get().Width)
			if pw > 0 {
				return pw
			}
			return 900
		}

		stage.Children(func() {
			for i := range entries {
				idx := i
				ent := entries[i]
				l := ent.link
				page := l.Page
				glyph := deckIconForLink(l, ent.inTop, ent.secIdx)

				isHero := ui.NewMemo(func() bool { return expanded.Get() == idx })
				isMini := ui.NewMemo(func() bool {
					e := expanded.Get()
					return e >= 0 && e != idx
				})
				hovered := ui.NewSignal(false)

				// Animate normalized horizontal fractions and vertical DIPs smoothly.
				slotOf := func() deckCardSlot {
					return deckCardLayout(idx, topN, botN, expanded.Get())
				}
				afx := ui.AnimateTo(func() float32 { return slotOf().fx }, deckMorphSpring)
				agx := ui.AnimateTo(func() float32 { return slotOf().gx }, deckMorphSpring)
				afw := ui.AnimateTo(func() float32 { return slotOf().fw }, deckMorphSpring)
				agw := ui.AnimateTo(func() float32 { return slotOf().gw }, deckMorphSpring)
				ay := ui.AnimateTo(func() float32 { return slotOf().y }, deckMorphSpring)
				ah := ui.AnimateTo(func() float32 { return slotOf().h }, deckMorphSpring)

				card := ui.Box().Key(page).Style(
					s.Position(s.Absolute),
					s.Left(func() s.Length {
						w := widthFn()
						if c.Preferences().ReduceMotion {
							sl := slotOf()
							return s.Length(sl.fx*w + sl.gx)
						}
						return s.Length(afx.Get()*w + agx.Get())
					}),
					s.Top(func() s.Length {
						if c.Preferences().ReduceMotion {
							return s.Length(slotOf().y)
						}
						return s.Length(ay.Get())
					}),
					s.Width(func() s.Length {
						w := widthFn()
						if c.Preferences().ReduceMotion {
							sl := slotOf()
							return s.Length(max(40, sl.fw*w+sl.gw))
						}
						return s.Length(max(40, afw.Get()*w+agw.Get()))
					}),
					s.Height(func() s.Length {
						if c.Preferences().ReduceMotion {
							return s.Length(slotOf().h)
						}
						return s.Length(max(40, ah.Get()))
					}),
					s.ZIndex(func() int {
						if isHero.Get() {
							return 20
						}
						if hovered.Get() {
							return 15
						}
						return 10
					}),
				)
				card.OnHover(func(in bool) { hovered.Set(in) })

				card.Children(func() {
					// Main clickable card surface.
					body := ui.ButtonBase().Key("body").Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Radius(22), s.Overflow(s.Clip),
						s.BorderWidth(1), s.BorderColor(coverBorderTint),
						s.Dynamic(func() s.Attr {
							if isHero.Get() {
								return s.Shadow(s.BoxShadow{X: 0, Y: 16, Blur: 36, Spread: -10, Color: p.cardShade})
							}
							if hovered.Get() {
								return s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 24, Spread: -8, Color: p.cardShade})
							}
							return s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 14, Spread: -6, Color: p.cardShade})
						}),
						s.Pressed(s.Scale(0.988)),
						cardLiftAnim,
					).FocusRing(false).Label(l.Title)

					body.OnClick(func() {
						if isMini.Peek() {
							// Clicking a bottom mini card smoothly swaps it into the top Hero slot.
							expanded.Set(idx)
							return
						}
						// Clicking a resting card or the active Hero card opens its destination page.
						a.open(route{page: pageBrowse, id: page})
					})

					body.Children(func() {
						// Full-bleed cover art (or rich diagonal fallback gradient).
						ui.Box().Style(
							s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
							s.Dynamic(func() s.Attr {
								if hovered.Get() {
									return s.Scale(1.035)
								}
								return s.Scale(1)
							}),
							cardLiftAnim,
						).PassThrough(true).Children(func() {
							a.coverFillFallback(l.ImageURL, l.Title, 600, 22)
						})

						// Soft dark editorial gradient scrim for crisp white typography.
						ui.Box().Style(
							s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
							ui.GradientFill(deckScrim),
						).PassThrough(true)

						// Top-left icon + section kicker pill (visible in Hero and resting states).
						ui.Row().Style(
							s.Position(s.Absolute), s.Top(14), s.Left(16),
							s.Align(s.Center), s.Gap(8),
						).PassThrough(true).Children(func() {
							ui.Box().Style(
								s.Dynamic(func() s.Attr {
									if isHero.Get() {
										return s.Of(s.Width(36), s.Height(36), s.Radius(12))
									}
									if isMini.Get() {
										return s.Of(s.Width(26), s.Height(26), s.Radius(8))
									}
									return s.Of(s.Width(30), s.Height(30), s.Radius(10))
								}),
								s.Align(s.Center), s.Justify(s.Center),
								s.Background(white.Alpha(0.18)),
								s.BorderWidth(1), s.BorderColor(white.Alpha(0.20)),
							).PassThrough(true).Children(func() {
								ui.Icon(glyph).Style(
									s.Dynamic(func() s.Attr {
										if isHero.Get() {
											return s.Of(s.Width(18), s.Height(18))
										}
										if isMini.Get() {
											return s.Of(s.Width(13), s.Height(13))
										}
										return s.Of(s.Width(15), s.Height(15))
									}),
									s.TextColor(white),
								)
							})
							ui.Show(func() bool { return !isMini.Get() && ent.section != "" }, func() {
								ui.Text(ent.section).Style(
									s.FontSize(11.5), s.FontWeight(600),
									s.TextColor(white.Alpha(0.84)), s.SingleLine(true),
								)
							})
						})

						// Bottom-left typography (scales up gracefully when Hero, tightens when Mini).
						ui.Row().Style(
							s.Position(s.Absolute), s.Left(16), s.Right(16), s.Bottom(14),
							s.Align(s.End), s.Gap(12),
						).PassThrough(true).Children(func() {
							ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(3)).PassThrough(true).Children(func() {
								ui.Text(l.Title).Style(
									s.FontSize(func() float32 {
										if isHero.Get() {
											return 22
										}
										if isMini.Get() {
											return 14
										}
										return 17
									}),
									s.FontWeight(700), s.LetterSpacing(-0.3),
									s.TextColor(white), s.SingleLine(true),
								)
								if l.Subtitle != "" {
									ui.Text(l.Subtitle).Style(
										s.FontSize(func() float32 {
											if isHero.Get() {
												return 13
											}
											if isMini.Get() {
												return 11.5
											}
											return 12
										}),
										s.TextColor(white.Alpha(0.82)),
										s.SingleLine(true),
									)
								}
							})

							// Bottom-right "Open" pill revealed only in Hero expanded state.
							ui.Show(isHero, func() {
								openPill := ui.Row().Style(
									s.Height(30), s.Padding(0, 12), s.Radius(15), s.NoShrink(true),
									s.Align(s.Center), s.Justify(s.Center), s.Gap(5),
									s.Background(white.Alpha(0.24)),
									s.BorderWidth(1), s.BorderColor(white.Alpha(0.28)),
								).PassThrough(true)
								openPill.Children(func() {
									ui.Text(T("Open")).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(white), s.SingleLine(true))
									ui.Icon(iconArrowUpRight).Style(s.Width(12), s.Height(12), s.TextColor(white))
								})
							})
						})
					})

					// Top-right circular trigger: "..." expands/swaps (skiper23), "×" collapses Hero.
					trigger := ui.ButtonBase().Key("expand").Style(
						s.Position(s.Absolute), s.Top(12), s.Right(12),
						s.Width(28), s.Height(28), s.Radius(14),
						s.Align(s.Center), s.Justify(s.Center),
						s.Background(white.Alpha(0.20)),
						s.BorderWidth(1), s.BorderColor(white.Alpha(0.22)),
						s.Hover(s.Background(white.Alpha(0.34))),
						iconButtonFeedback(headerBtnTransition, 0.92),
					).FocusRing(false).Label(func() string {
						if isHero.Get() {
							return T("Close") + " " + l.Title
						}
						return T("More") + " " + l.Title
					})
					trigger.Children(func() {
						ui.Show(isHero, func() {
							ui.Icon(iconX).Style(s.Width(13), s.Height(13), s.TextColor(white))
						})
						ui.Show(func() bool { return !isHero.Get() }, func() {
							ui.Icon(iconMore).Style(s.Width(14), s.Height(14), s.TextColor(white))
						})
					})
					trigger.OnClick(func() {
						if isHero.Peek() {
							expanded.Set(-1)
							return
						}
						expanded.Set(idx)
					})
				})
			}
		})
	})
}

// homeLinkAccordion renders a 2-4 item Home link section ("为你推荐") as a
// skiper52-inspired full-width horizontal hover-expand accordion of rounded
// editorial posters: resting equal-width across 100% of the paper column, and
// smoothly expanding the hovered card with spring physics to reveal its full
// description while gently contracting siblings.
func (a *app) homeLinkAccordion(links []music.Link) {
	c := ui.Current()
	sz := c.Size()
	p := a.pal
	hoveredIdx := ui.NewSignal(-1)

	rowH := func() s.Length {
		pw := paperContentWidth(sz.Get().Width)
		if pw <= 0 {
			return 224
		}
		return s.Length(min(float32(236), max(float32(188), pw*0.24)))
	}

	ui.Row().Key("home-link-accordion").Style(
		s.Width(s.Fill),
		s.Height(rowH),
		s.Gap(14),
		s.Padding(0, 12, cardRowGap, 12),
	).Children(func() {
		for i := range links {
			idx := i
			l := links[i]
			page := l.Page

			isHovered := ui.NewMemo(func() bool { return hoveredIdx.Get() == idx })
			weight := ui.AnimateTo(func() float32 {
				h := hoveredIdx.Get()
				if h < 0 || c.Preferences().ReduceMotion {
					return 1
				}
				if h == idx {
					return 1.85
				}
				return 0.85
			}, accordionSpring)

			card := ui.ButtonBase().Key(page).Style(
				s.Grow(weight.Get),
				s.Basis(0),
				s.MinWidth(0),
				s.Height(s.Fill),
				s.Radius(18),
				s.Overflow(s.Clip),
				s.BorderWidth(1), s.BorderColor(coverBorderTint),
				s.Dynamic(func() s.Attr {
					if isHovered.Get() {
						return s.Shadow(s.BoxShadow{X: 0, Y: 14, Blur: 32, Spread: -8, Color: p.cardShade})
					}
					return s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 18, Spread: -8, Color: p.cardShade})
				}),
				s.Pressed(s.Scale(0.99)),
				cardLiftAnim,
			).FocusRing(false).Label(l.Title)

			card.OnHover(func(in bool) {
				if in {
					hoveredIdx.Set(idx)
				} else if hoveredIdx.Peek() == idx {
					hoveredIdx.Set(-1)
				}
			})
			card.OnClick(func() {
				a.open(route{page: pageBrowse, id: page})
			})

			card.Children(func() {
				// Full-bleed cover image with gentle zoom on hover.
				ui.Box().Style(
					s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
					s.Dynamic(func() s.Attr {
						if isHovered.Get() {
							return s.Scale(1.045)
						}
						return s.Scale(1)
					}),
					cardLiftAnim,
				).PassThrough(true).Children(func() {
					a.coverFillFallback(l.ImageURL, l.Title, 600, 18)
				})

				// Bottom editorial scrim so light typography reads cleanly on any cover.
				ui.Box().Style(
					s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
					ui.GradientFill(accordionScrim),
				).PassThrough(true)

				// Bottom caption + open arrow badge.
				ui.Row().Style(
					s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0),
					s.Padding(16, 18, 16, 18), s.Align(s.End), s.Gap(12),
				).PassThrough(true).Children(func() {
					ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(4)).PassThrough(true).Children(func() {
						ui.Text(l.Title).Style(
							s.FontSize(18), s.FontWeight(700), s.LetterSpacing(-0.3),
							s.TextColor(white), s.SingleLine(true),
						)
						if l.Subtitle != "" {
							ui.Text(l.Subtitle).Style(
								s.FontSize(12.5), s.FontWeight(400),
								s.LineHeight(1.35), s.MaxLines(2),
								s.TextColor(func() s.Color {
									if isHovered.Get() {
										return white.Alpha(0.94)
									}
									return white.Alpha(0.78)
								}),
							)
						}
					})

					ui.Box().Style(
						s.Width(34), s.Height(34), s.Radius(17), s.NoShrink(true),
						s.Align(s.Center), s.Justify(s.Center),
						s.BorderWidth(1), s.BorderColor(white.Alpha(0.24)),
						s.Dynamic(func() s.Attr {
							if isHovered.Get() {
								return s.Of(s.Background(white.Alpha(0.30)), s.Scale(1.06))
							}
							return s.Of(s.Background(white.Alpha(0.16)), s.Scale(0.94))
						}),
						headerBtnTransition,
					).PassThrough(true).Children(func() {
						ui.Icon(iconArrowUpRight).Style(s.Width(14), s.Height(14), s.TextColor(white))
					})
				})
			})
		}
	})
}

// homeStationModes renders a 2-4 item Home station section ("私人漫游") as
// full-width horizontal radio mode cards combining a skiper90 cover-tinted
// pointer-following spotlight glow with a skiper25 live animated waveform
// play/pause toggle button.
func (a *app) homeStationModes(stations []music.Station) {
	lib := a.library
	ui.Box().Key("home-station-modes").Style(
		s.Columns(s.Repeat(len(stations), s.Fr(1))),
		s.GapX(14),
		s.Margin(0, 12, cardRowGap, 12),
	).Children(func() {
		for i := range stations {
			a.homeStationModeCard(lib, &stations[i])
		}
	})
}

func (a *app) homeStationModeCard(lib *library, st *music.Station) {
	c := ui.Current()
	p := a.pal
	stCopy := *st
	id := st.ID
	expectedRadio := radioName(lib.id, &stCopy)

	hovered := ui.NewSignal(false)
	ptrFrac := ui.NewSignal(ui.Point{X: 0.25, Y: 0.5})
	var lastW, lastH float32

	isActive := ui.NewMemo(func() bool {
		return a.ps.radio.Get() == expectedRadio
	})
	isPlaying := ui.NewMemo(func() bool {
		return isActive.Get() && a.ps.playing.Get()
	})
	isStarting := ui.NewMemo(func() bool {
		return a.radioStarting.Get() == expectedRadio
	})

	// Extract real cover accent color for the skiper90 radial spotlight.
	artKey := sized(st.ImageURL, 400)
	art := ui.NewMemo(func() *artwork {
		if artKey == "" {
			return nil
		}
		return a.art.watch(artKey, true)
	})
	glowOp := ui.AnimateTo(func() float32 {
		if hovered.Get() {
			return 1
		}
		if isActive.Get() {
			return 0.65
		}
		return 0
	}, stationHoverAnim)
	gx := ui.AnimateTo(func() float32 {
		if hovered.Get() {
			return ptrFrac.Get().X
		}
		return 0.18
	}, stationPtrSpring)
	gy := ui.AnimateTo(func() float32 {
		if hovered.Get() {
			return ptrFrac.Get().Y
		}
		return 0.5
	}, stationPtrSpring)

	var bars barState

	toggleStation := func() {
		if isActive.Peek() {
			a.pl.TogglePlay()
			return
		}
		a.playStation(lib, &stCopy)
	}

	card := ui.ButtonBase().Key(id).Style(
		s.Width(s.Fill),
		s.Height(98),
		s.Radius(16),
		s.Overflow(s.Clip),
		s.Background(p.sidebar),
		s.BorderWidth(1),
		s.Dynamic(func() s.Attr {
			if isActive.Get() {
				return s.Of(
					s.BorderColor(p.text.Alpha(0.22)),
					s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 22, Spread: -10, Color: p.cardShade}),
				)
			}
			if hovered.Get() {
				return s.Of(
					s.BorderColor(p.text.Alpha(0.14)),
					s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 18, Spread: -10, Color: p.cardShade}),
				)
			}
			return s.Of(
				s.BorderColor(p.barLine),
				s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Color: s.Transparent}),
			)
		}),
		s.Pressed(s.Scale(0.988)),
		cardLiftAnim,
	).FocusRing(false).Label(st.Name)

	card.OnHover(func(in bool) { hovered.Set(in) })
	card.OnPointerMove(func(x, y float32) {
		if lastW > 0 && lastH > 0 {
			ptrFrac.Set(ui.Point{
				X: max(0, min(1, x/lastW)),
				Y: max(0, min(1, y/lastH)),
			})
		}
	})
	card.OnClick(toggleStation)

	card.Children(func() {
		// skiper90 mouse-following cover-tinted radial spotlight layer.
		glowBox := ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
		).PassThrough(true).Draw(func(pr *ui.Painter, r ui.Rect) {
			lastW, lastH = r.W, r.H
			op := glowOp.Peek()
			if op <= 0.01 {
				return
			}
			_, rich, glow := dailyColors(art.Peek())
			tint := rich
			alpha := float32(0.16) * op
			if pr.Theme().Dark {
				tint = glow
				alpha = float32(0.22) * op
			}
			cx, cy := gx.Peek(), gy.Peek()
			if c.Preferences().ReduceMotion {
				cx, cy = 0.2, 0.5
			}
			pr.FillRadialGradient(r, ui.RadialGradient{
				Center: ui.Point{X: cx, Y: cy},
				Radius: max(r.W*0.62, 160),
				Stops: []ui.GradientStop{
					{Color: tint.Alpha(alpha), At: 0},
					{Color: tint.Alpha(alpha * 0.35), At: 0.52},
					{Color: s.Transparent, At: 1},
				},
			}, 16)
		})
		ui.Effect(func() {
			glowOp.Get()
			gx.Get()
			gy.Get()
			art.Get()
			glowBox.Repaint()
		})

		// Foreground horizontal content: cover + title/description + skiper25 waveform toggle.
		ui.Row().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Padding(14, 16), s.Align(s.Center), s.Gap(14),
		).PassThrough(true).Children(func() {
			// Square cover thumbnail with gentle lift on hover/active.
			ui.Box().Style(
				s.Width(68), s.Height(68), s.Radius(12), s.NoShrink(true),
				s.BorderWidth(1), s.BorderColor(coverBorderTint),
				s.Dynamic(func() s.Attr {
					if hovered.Get() || isActive.Get() {
						return s.Scale(1.04)
					}
					return s.Scale(1)
				}),
				cardLiftAnim,
			).PassThrough(true).Children(func() {
				a.coverFillFallback(st.ImageURL, st.Name, 200, 12)
			})

			// Title + full 2-line description.
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(4)).PassThrough(true).Children(func() {
				ui.Text(st.Name).Style(
					s.FontSize(15), s.FontWeight(600), s.TextColor(p.text), s.SingleLine(true),
				)
				if st.Description != "" {
					ui.Text(st.Description).Style(
						s.FontSize(12), s.TextColor(p.muted),
						s.MaxLines(2), s.LineHeight(1.38),
					)
				}
			})

			// skiper25-inspired music toggle badge: live spring waveform when playing,
			// morphing smoothly to pause on hover or crisp play icon when idle.
			ui.Box().Style(
				s.Width(38), s.Height(38), s.Radius(19), s.NoShrink(true),
				s.Align(s.Center), s.Justify(s.Center),
				s.Dynamic(func() s.Attr {
					if isActive.Get() || hovered.Get() || isStarting.Get() {
						return s.Of(s.Background(p.button), s.Scale(1.04))
					}
					return s.Of(s.Background(p.hover), s.Scale(1))
				}),
				headerBtnTransition,
			).PassThrough(true).Children(func() {
				ui.Show(func() bool { return isPlaying.Get() && !hovered.Get() }, func() {
					ui.Box().Style(s.Width(16), s.Height(14)).PassThrough(true).Draw(func(pr *ui.Painter, r ui.Rect) {
						col := pr.Theme().Resolve(p.onButton)
						if pr.ReduceMotion() {
							// Static balanced 4-bar waveform glyph when reduced motion is enabled.
							hs := [4]float32{0.45, 0.9, 0.65, 0.8}
							gap := float32(2)
							w := (r.W - gap*3) / 4
							for i, f := range hs {
								h := r.H * f
								pr.Fill(ui.Rect{X: r.X + float32(i)*(w+gap), Y: r.Y + (r.H-h)/2, W: w, H: h}, col, w/2)
							}
							return
						}
						spec, live := a.pl.Levels()
						// Gentle organic fallback wave when audio levels haven't ramped up yet.
						var peak float32
						for _, v := range spec {
							if v > peak {
								peak = v
							}
						}
						if !live || peak < 0.05 {
							t := float64(pr.Now().UnixMilli()) / 240.0
							for i := range spec {
								ph := t + float64(i)*0.55
								spec[i] = float32(0.45 + 0.35*math.Sin(ph))
							}
						}
						bars.step(pr.Now(), spec, true)
						drawBars(pr, r, &bars, 4, col, 3)
						pr.AnimationFrameRate(24)
					})
				})
				ui.Show(func() bool { return isPlaying.Get() && hovered.Get() }, func() {
					ui.Icon(iconPause).Style(s.Width(14), s.Height(14), s.TextColor(p.onButton))
				})
				ui.Show(func() bool { return !isPlaying.Get() }, func() {
					ui.Icon(iconPlay).Style(
						s.Width(13), s.Height(13), s.Margin(0, 0, 0, 1),
						s.TextColor(func() s.Color {
							if isActive.Get() || hovered.Get() || isStarting.Get() {
								return p.onButton
							}
							return p.text
						}),
					)
				})
			})
		})
	})
}

var (
	skiper52Tween   = ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.EaseInOut}
	skiper52Overlay = ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.EaseOut}
	skiper52Scrim   = ui.LinearGradient{
		Angle: 180,
		Stops: []ui.GradientStop{
			{Color: s.Transparent, At: 0.42},
			{Color: s.RGBA(10, 10, 14, 0.32), At: 0.72},
			{Color: s.RGBA(10, 10, 14, 0.74), At: 1},
		},
	}
)

// homePlaylistExpand renders a Home playlist section ("推荐歌单") in the
// skiper52 ExpandOnHover style: one active playlist is expanded as a 1:1
// square while siblings stand beside it as tall narrow rounded vertical strips
// (4-6pt gap, 24pt radius). Hovering any strip smoothly morphs it into the
// square over 300ms EaseInOut while collapsing the previous square into a strip,
// persisting the active selection after the pointer leaves.
func (a *app) homePlaylistExpand(playlists []music.Playlist) {
	if len(playlists) == 0 {
		return
	}
	const maxPanels = 10
	if len(playlists) > maxPanels {
		playlists = playlists[:maxPanels]
	}
	n := len(playlists)
	c := ui.Current()
	sz := c.Size()
	lib := a.library
	p := a.pal

	// Match skiper52's iconic default: 2nd panel expanded when 3+ items exist so
	// a narrow vertical strip frames the left edge as well as the right.
	initActive := 0
	if n >= 3 {
		initActive = 1
	}
	active := ui.NewSignal(initActive)

	const gap = float32(6)
	dims := func() (squareH, stripW float32) {
		pw := paperContentWidth(sz.Get().Width)
		if pw <= 0 {
			pw = 900
		}
		avail := pw - gap*float32(n-1)
		h := min(float32(320), max(float32(236), pw*0.34))
		// Guarantee every narrow strip keeps at least 46pt of visible cover slice.
		if maxSquare := avail - float32(n-1)*46; maxSquare > 180 && h > maxSquare {
			h = maxSquare
		}
		sw := float32(0)
		if n > 1 {
			sw = max(float32(36), (avail-h)/float32(n-1))
		}
		return h, sw
	}

	ui.Row().Key("home-playlist-expand").Style(
		s.Width(s.Fill),
		s.Height(func() s.Length {
			h, _ := dims()
			return s.Length(h + cardRowGap)
		}),
		s.Gap(gap),
		s.Padding(0, 12, cardRowGap, 12),
		s.Align(s.Stretch),
	).Children(func() {
		for i := range playlists {
			idx := i
			pl := playlists[i]
			plID := pl.ID
			sub := playlistLine(&pl)

			isActive := ui.NewMemo(func() bool { return active.Get() == idx })
			t := ui.AnimateTo(func() float32 {
				if isActive.Get() {
					return 1
				}
				return 0
			}, skiper52Tween)
			overlayOp := ui.AnimateTo(func() float32 {
				if isActive.Get() {
					return 1
				}
				return 0
			}, skiper52Overlay)
			showOverlay := ui.NewMemo(func() bool {
				return overlayOp.Get() > 0.02
			})

			actions := a.playlistActions(lib, plID, nil)

			panel := ui.Box().Key(plID).Style(
				s.Width(func() s.Length {
					h, sw := dims()
					f := t.Get()
					if c.Preferences().ReduceMotion {
						if isActive.Get() {
							f = 1
						} else {
							f = 0
						}
					}
					return s.Length(sw + f*(h-sw))
				}),
				s.Height(s.Fill),
				s.NoShrink(true),
			)
			panel.OnHover(func(in bool) {
				if in {
					active.Set(idx)
				}
			})

			panel.Children(func() {
				btn := ui.ButtonBase().Key("cover").Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Radius(24), s.Overflow(s.Clip),
					s.BorderWidth(1), s.BorderColor(coverBorderTint),
					s.Dynamic(func() s.Attr {
						if isActive.Get() {
							return s.Shadow(s.BoxShadow{X: 0, Y: 14, Blur: 32, Spread: -10, Color: p.cardShade})
						}
						return s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: -8, Color: p.cardShade})
					}),
					s.Pressed(s.Scale(0.99)),
					cardLiftAnim,
				).FocusRing(false).Label(pl.Name).ContextMenu(actions.menu)

				btn.OnClick(func() {
					if !isActive.Peek() {
						active.Set(idx)
						return
					}
					actions.open()
				})

				btn.Children(func() {
					// Full-bleed cover image cropped cleanly in both vertical strip and 1:1 square states.
					a.coverFillFallback(pl.ImageURL, pl.Name, 600, 24)

					// Gradient scrim + title/subtitle fade in only on the expanded square panel.
					ui.Show(showOverlay, func() {
						ui.Box().Style(
							s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
							ui.GradientFill(skiper52Scrim),
							ui.LiveOpacity(overlayOp),
						).PassThrough(true)

						ui.Column().Style(
							s.Position(s.Absolute), s.Left(16), s.Right(68), s.Bottom(16),
							s.Gap(3),
							ui.LiveOpacity(overlayOp),
						).PassThrough(true).Children(func() {
							ui.Text(pl.Name).Style(
								s.FontSize(16.5), s.FontWeight(700), s.LetterSpacing(-0.2),
								s.TextColor(white), s.MaxLines(2), s.LineHeight(1.25),
							)
							if sub != "" {
								ui.Text(sub).Style(
									s.FontSize(12), s.TextColor(white.Alpha(0.78)),
									s.FontFeatures("tnum"), s.SingleLine(true),
								)
							}
						})
					})
				})

				// Frosted play button in the bottom-right of the expanded square.
				ui.Show(showOverlay, func() {
					playBtn := ui.ButtonBase().Key("play").Style(
						s.Position(s.Absolute), s.Right(14), s.Bottom(14),
						s.Width(40), s.Height(40), s.Radius(20),
						s.Align(s.Center), s.Justify(s.Center),
						s.Background(white.Alpha(0.24)),
						s.BorderWidth(1), s.BorderColor(white.Alpha(0.30)),
						s.Hover(s.Background(white.Alpha(0.38))),
						ui.LiveOpacity(overlayOp),
						iconButtonFeedback(headerBtnTransition, 0.92),
					).FocusRing(false).Label(T("Play") + " " + pl.Name).Tooltip(T("Play"))
					playBtn.Children(func() {
						buttonGlyph(playBtn, iconPlay, 14, s.TextColor(white), s.Margin(0, 0, 0, 2))
					})
					playBtn.OnClick(actions.play)
				})
			})
		}
	})
}

const (
	// radioDeckStep is the horizontal drag/swipe distance (DIPs) to flip one card.
	radioDeckStep = 150
	radioCardW    = 206
	radioCardH    = 242
)

// skiper48CardPose computes Swiper EffectCards (skiper48) fan-out transforms
// for a card at signed ring distance d from the front card (0 = active front,
// ±1 = first stacked layer behind, ±2 = second stacked layer behind).
// When the front card is dragged (0 < |d| < 1), it swings outward with lively
// tilt while the card directly behind scales up and straightens into place.
func skiper48CardPose(d float32) (tx, ty, scale, rotate, shadowAlpha, opacity float32, z int) {
	absD := float32(math.Abs(float64(d)))
	sign := float32(1)
	if d < 0 {
		sign = -1
	}

	if absD <= 1 {
		// Smooth transition between front (0) and first stacked back layer (±1):
		// during a drag across 0..0.5 the outgoing front card swings out sideways
		// before tucking behind at ±1, creating skiper48's authentic flip-to-back arc.
		swing := float32(math.Sin(float64(absD) * math.Pi))
		tx = sign * (24*absD + 72*swing)
		ty = 4*absD - 6*swing
		rotate = sign * (4.5*absD + 9*swing)
		scale = 1 - 0.08*absD
		shadowAlpha = 0.24 * absD
		opacity = 1
	} else if absD <= 2.2 {
		t := min(float32(1), absD-1)
		tx = sign * (24 + 18*t)
		ty = 4 + 4*t
		rotate = sign * (4.5 + 4*t)
		scale = 0.92 - 0.08*t
		shadowAlpha = 0.24 + 0.16*t
		opacity = 1
		if absD > 1.85 {
			opacity = max(0, 1-(absD-1.85)/0.35)
		}
	} else {
		tx = sign * 42
		ty = 8
		rotate = sign * 8.5
		scale = 0.84
		shadowAlpha = 0.40
		opacity = 0
	}

	// Front card always layers above back cards; during the first half of a drag
	// (absD < 0.5) the outgoing card stays on top, then slips behind as it wraps.
	z = int(math.Round(float64(60 - absD*20)))
	return tx, ty, scale, rotate, shadowAlpha, opacity, z
}

// homeRadioSwipeHero renders the Personal Roaming / Radio section as the lead
// hero at the top of Home: an atmospheric full-width showcase pairing active
// station controls on the left with a skiper48-inspired swipeable stacked card
// deck on the right. Dragging, trackpad horizontal swiping, or clicking a mode
// chip flips smoothly through the stations with spring physics and infinite looping.
func (a *app) homeRadioSwipeHero(title string, stations []music.Station) {
	n := len(stations)
	if n == 0 {
		return
	}
	lib := a.library
	activeIdx := a.homeRadioAt

	motion := newCarouselMotion(activeIdx, n, radioDeckStep, 1)

	// Follow whichever station is currently playing if the user starts one elsewhere.
	ui.Watch(a.ps.radio.Get, func(radio, _ string) {
		src, playingID, _ := radioParts(radio)
		if src != lib.id {
			return
		}
		for i := range stations {
			if stations[i].ID == playingID {
				motion.focus(i)
				break
			}
		}
	})

	// Current front station and live playing track (if that station is live).
	frontIdx := ui.NewMemo(func() int { return modIdx(activeIdx.Get(), n) })
	frontStation := func() *music.Station { return &stations[frontIdx.Get()] }
	frontRadioName := ui.NewMemo(func() string { return radioName(lib.id, frontStation()) })
	frontActive := ui.NewMemo(func() bool { return a.ps.radio.Get() == frontRadioName.Get() })
	frontPlaying := ui.NewMemo(func() bool { return frontActive.Get() && a.ps.playing.Get() })
	frontStarting := ui.NewMemo(func() bool { return a.radioStarting.Get() == frontRadioName.Get() })
	frontTrack := ui.NewMemoFunc(func() *music.Track {
		if !frontActive.Get() {
			return nil
		}
		return a.ps.track.Get()
	}, func(x, y *music.Track) bool {
		return (x == nil && y == nil) || sameTrack(x, y)
	})

	// Dynamic cover-derived atmosphere matching the front station (or live song).
	heroArt := ui.NewMemo(func() *artwork {
		cover := frontStation().ImageURL
		if tr := frontTrack.Get(); tr != nil && tr.Album.ImageURL != "" {
			cover = tr.Album.ImageURL
		}
		if cover == "" {
			return nil
		}
		return a.art.watch(sized(cover, 600), true)
	})
	heroColors := func() (deep, rich s.Color) {
		if art := heroArt.Get(); art != nil && !art.failed && art.bmp != nil {
			d, r, _ := dailyColors(art)
			return d, r
		}
		grad := coverGradientFor(frontStation().Name)
		th, ts, _ := hsv(float64(grad.To.R)/255, float64(grad.To.G)/255, float64(grad.To.B)/255)
		sat := min(max(ts*0.85, 0.30), 0.65)
		return hsvColor(th, sat, 0.20), hsvColor(math.Mod(th+12, 360), sat*0.9, 0.38)
	}
	fade := ui.Animation{Duration: 480 * time.Millisecond}
	deepCol := ui.AnimateColorTo(func() s.Color {
		d, _ := heroColors()
		return d
	}, fade)
	richCol := ui.AnimateColorTo(func() s.Color {
		_, r := heroColors()
		return r
	}, fade)

	var bars barState

	toggleFront := func() {
		stCopy := stations[modIdx(activeIdx.Peek(), n)]
		if frontActive.Peek() {
			a.pl.TogglePlay()
			return
		}
		a.playStation(lib, &stCopy)
	}

	ui.Box().Key("home-radio-hero").Style(
		s.Width(s.Fill),
		s.Padding(0, 12, cardRowGap, 12),
	).Children(func() {
		hero := ui.Box().Style(
			s.Width(s.Fill),
			s.Height(292),
			s.Radius(24),
			s.Overflow(s.Clip),
			s.Background(deepCol.Get),
			s.TextColor(white),
			s.Shadow(s.BoxShadow{X: 0, Y: 16, Blur: 38, Spread: -14, Color: a.pal.cardShade}),
		)
		hero.Children(func() {
			// Soft diagonal atmospheric gradient derived from the front cover.
			heroBg := ui.Box().Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
			).PassThrough(true).Draw(func(pr *ui.Painter, r ui.Rect) {
				d := pr.Theme().Resolve(deepCol.Peek())
				rc := pr.Theme().Resolve(richCol.Peek())
				pr.FillGradient(r, ui.LinearGradient{
					Angle: 125,
					Stops: []ui.GradientStop{
						{Color: d, At: 0},
						{Color: rc, At: 0.72},
						{Color: d, At: 1},
					},
				}, 24)
				pr.FillRadialGradient(r, ui.RadialGradient{
					Center: ui.Point{X: 0.76, Y: 0.45},
					Radius: max(r.W*0.42, 240),
					Stops: []ui.GradientStop{
						{Color: white.Alpha(0.14), At: 0},
						{Color: s.Transparent, At: 1},
					},
				}, 24)
			})
			ui.Effect(func() {
				deepCol.Get()
				richCol.Get()
				heroBg.Repaint()
			})

			// Split interior: Left = active station info + mode switcher + playback controls;
			// Right = skiper48 swipeable stacked card deck.
			ui.Row().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Padding(26, 36, 26, 36),
				s.Align(s.Center), s.Gap(28),
			).Children(func() {
				// Left column: Kicker + mode selector pills + active title/desc + actions.
				ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(10)).Children(func() {
					// Top radio emblem + clickable station mode chips.
					ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
						ui.Box().Style(
							s.Width(24), s.Height(24), s.Radius(12),
							s.Align(s.Center), s.Justify(s.Center),
							s.Background(white.Alpha(0.14)),
						).Children(func() {
							ui.Icon(iconRadio).Style(s.Width(12), s.Height(12), s.TextColor(white.Alpha(0.90)))
						})
						if title != "" && title != stations[0].Name {
							ui.Text(title).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(white.Alpha(0.75)), s.SingleLine(true))
						}
						ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
							for i := range stations {
								idx := i
								st := stations[i]
								sel := ui.NewMemo(func() bool { return frontIdx.Get() == idx })
								chip := ui.ButtonBase().Key("mode-"+st.ID).Style(
									s.Height(24), s.Padding(0, 10), s.Radius(12),
									s.Align(s.Center), s.Justify(s.Center),
									s.Dynamic(func() s.Attr {
										if sel.Get() {
											return s.Of(s.Background(white), s.TextColor(s.Hex("#18181b")))
										}
										return s.Of(s.Background(white.Alpha(0.14)), s.TextColor(white.Alpha(0.86)), s.Hover(s.Background(white.Alpha(0.24))))
									}),
									headerBtnTransition,
								).FocusRing(false).Label(st.Name)
								chip.Children(func() {
									ui.Text(st.Name).Style(s.FontSize(11.5), s.FontWeight(600), s.SingleLine(true))
								})
								chip.OnClick(func() { motion.focus(idx) })
							}
						})
					})

					// Title & description (or live track title & artists while playing).
					ui.Dynamic(func() {
						st := frontStation()
						tr := frontTrack.Get()
						if tr == nil {
							ui.Text(st.Name).Style(
								s.FontSize(28), s.FontWeight(800), s.LetterSpacing(-0.5),
								s.TextColor(white), s.SingleLine(true),
							)
							desc := st.Description
							if desc == "" {
								desc = T("Hear something new")
							}
							ui.Text(desc).Style(
								s.FontSize(13.5), s.TextColor(white.Alpha(0.78)),
								s.MaxLines(2), s.LineHeight(1.42),
							)
							return
						}
						ui.Text(tr.Name).Style(
							s.FontSize(26), s.FontWeight(800), s.LetterSpacing(-0.5),
							s.TextColor(white), s.MaxLines(2), s.LineHeight(1.2),
						)
						switch {
						case a.ps.loading.Get():
							ui.Text(T("Buffering…")).Style(s.FontSize(13.5), s.TextColor(white.Alpha(0.72)), s.SingleLine(true))
						case a.ps.err.Get() != "":
							ui.Text(a.ps.err.Get()).Style(s.FontSize(13.5), s.TextColor(white), s.SingleLine(true))
						default:
							a.artistLinks(tr, white.Alpha(0.76), white, true).Style(s.FontSize(13.5), s.SingleLine(true))
						}
					})

					// Primary playback action pill + live controls.
					ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Margin(8, 0, 0, 0)).Children(func() {
						playPill := ui.ButtonBase().Key("home-radio-play").Style(
							s.Height(38), s.Padding(0, 18), s.Radius(19),
							s.Align(s.Center), s.Justify(s.Center), s.Gap(8),
							s.Background(white), s.TextColor(s.Hex("#18181b")),
							s.Hover(s.Background(white.Alpha(0.90))),
							iconButtonFeedback(pillBtnTransition, 0.96),
						).FocusRing(false).Label(T("Start Listening"))
						playPill.Children(func() {
							ui.Show(frontPlaying, func() {
								ui.Box().Style(s.Width(15), s.Height(13)).PassThrough(true).Draw(func(pr *ui.Painter, r ui.Rect) {
									col := pr.Theme().Resolve(s.Hex("#18181b"))
									if pr.ReduceMotion() {
										hs := [4]float32{0.45, 0.9, 0.65, 0.8}
										gap := float32(2)
										w := (r.W - gap*3) / 4
										for i, f := range hs {
											h := r.H * f
											pr.Fill(ui.Rect{X: r.X + float32(i)*(w+gap), Y: r.Y + (r.H-h)/2, W: w, H: h}, col, w/2)
										}
										return
									}
									spec, live := a.pl.Levels()
									var peak float32
									for _, v := range spec {
										if v > peak {
											peak = v
										}
									}
									if !live || peak < 0.05 {
										t := float64(pr.Now().UnixMilli()) / 240.0
										for i := range spec {
											spec[i] = float32(0.45 + 0.35*math.Sin(t+float64(i)*0.55))
										}
									}
									bars.step(pr.Now(), spec, true)
									drawBars(pr, r, &bars, 4, col, 3)
									pr.AnimationFrameRate(24)
								})
							})
							ui.Show(func() bool { return !frontPlaying.Get() }, func() {
								ui.Icon(iconPlay).Style(s.Width(13), s.Height(13), s.TextColor(s.Hex("#18181b")))
							})
							ui.Text(func() string {
								if frontStarting.Get() {
									return T("Tuning in…")
								}
								if frontPlaying.Get() {
									return T("Pause")
								}
								return T("Start Listening")
							}).Style(s.FontSize(13), s.FontWeight(600), s.TextColor(s.Hex("#18181b")), s.SingleLine(true))
						})
						playPill.OnClick(toggleFront)

						ui.Show(frontActive, func() {
							ui.Dynamic(func() {
								if tr := frontTrack.Get(); tr != nil {
									a.likeButton(tr, 18, white.Alpha(0.85)).Key("home-radio-like")
								}
							})
							nextBtn := ui.ButtonBase().Key("home-radio-next").Style(
								s.Width(36), s.Height(36), s.Radius(18),
								s.Align(s.Center), s.Justify(s.Center),
								s.Background(white.Alpha(0.16)),
								s.Hover(s.Background(white.Alpha(0.28))),
								iconButtonFeedback(headerBtnTransition, 0.92),
							).FocusRing(false).Label(T("Next")).Tooltip(T("Next"))
							nextBtn.Children(func() {
								ui.Icon(iconNext).Style(s.Width(15), s.Height(15), s.TextColor(white))
							})
							nextBtn.OnClick(func() { a.pl.Next() })
						})
					})
				})

				// Right column: skiper48 swipeable stacked card deck.
				deckStage := ui.Box().Key("radio-swipe-deck").Style(
					s.Width(316), s.Height(254), s.NoShrink(true),
					s.Cursor(s.CursorGrab),
				)
				deckStage.OnPointer(motion.pointer)
				deckStage.OnScroll(motion.scroll)

				deckStage.Children(func() {
					const cardLeft = (316 - radioCardW) / 2
					const cardTop = (254 - radioCardH) / 2
					for i := range stations {
						idx := i
						st := stations[i]
						isFront := ui.NewMemo(func() bool { return frontIdx.Get() == idx })

						visible := ui.NewMemo(func() bool {
							return math.Abs(float64(wrapDelta(idx, motion.position.Get(), n))) <= 2.25
						})
						ui.Show(visible, func() {
							card := ui.Box().Key(st.ID).Style(
								s.Position(s.Absolute),
								s.Left(cardLeft), s.Top(cardTop),
								s.Width(radioCardW), s.Height(radioCardH),
								s.ZIndex(func() int {
									_, _, _, _, _, _, z := skiper48CardPose(wrapDelta(idx, motion.position.Get(), n))
									return z
								}),
								ui.LivePose(func() s.Transform {
									tx, ty, sc, rot, _, _, _ := skiper48CardPose(wrapDelta(idx, motion.position.Get(), n))
									return s.Transform{X: tx, Y: ty, Scale: sc, Rotate: rot}
								}),
								ui.LiveOpacity(func() float32 {
									_, _, _, _, _, op, _ := skiper48CardPose(wrapDelta(idx, motion.position.Get(), n))
									return op
								}),
							)
							card.Children(func() {
								face := ui.ButtonBase().Key("card-face").Style(
									s.Width(s.Fill), s.Height(s.Fill),
									s.Radius(22), s.Overflow(s.Clip),
									s.BorderWidth(1), s.BorderColor(white.Alpha(0.24)),
									s.Shadow(s.BoxShadow{X: 0, Y: 14, Blur: 32, Spread: -8, Color: s.RGBA(0, 0, 0, 0.45)}),
								).FocusRing(false).Label(fmt.Sprintf("%s #%d", st.Name, idx+1))
								face.OnPointer(motion.pointer)
								face.OnClick(func() {
									if motion.consumeDragClick() {
										return
									}
									if !isFront.Peek() {
										motion.focus(idx)
										return
									}
									toggleFront()
								})
								face.Children(func() {
									// Show live track artwork on the active front card when playing, else station cover.
									ui.Dynamic(func() {
										cover := st.ImageURL
										if isFront.Get() {
											if tr := frontTrack.Get(); tr != nil && tr.Album.ImageURL != "" {
												cover = tr.Album.ImageURL
											}
										}
										a.coverFillFallback(cover, st.Name, 600, 22)
									})

									// Bottom scrim + station name label on the stacked card.
									ui.Box().Style(
										s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
										ui.GradientFill(skiper52Scrim),
									).PassThrough(true)
									ui.Row().Style(
										s.Position(s.Absolute), s.Left(14), s.Right(14), s.Bottom(12),
										s.Align(s.Center), s.Gap(6),
									).PassThrough(true).Children(func() {
										ui.Text(st.Name).Style(
											s.FontSize(13.5), s.FontWeight(700), s.TextColor(white),
											s.SingleLine(true), s.Grow(1), s.MinWidth(0),
										)
										ui.Text(fmt.Sprintf("%02d", idx+1)).Style(
											s.FontSize(11), s.FontWeight(600), s.FontFeatures("tnum"),
											s.TextColor(white.Alpha(0.65)),
										)
									})

									// skiper48 depth shadow veil darkening cards stacked behind the active front card.
									ui.Box().Style(
										s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
										s.Background(s.RGB(0, 0, 0)),
										ui.LiveOpacity(func() float32 {
											_, _, _, _, sa, _, _ := skiper48CardPose(wrapDelta(idx, motion.position.Get(), n))
											return sa
										}),
									).PassThrough(true)
								})
							})
						})
					}
				})
			})
		})
	})
}
