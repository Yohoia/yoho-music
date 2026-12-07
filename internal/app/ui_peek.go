package app

import (
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/i18n"
	"yoho-music/internal/music"
)

// peekTarget identifies an artist or album shown inside the right-side Peek drawer.
type peekTarget struct {
	sourceID string
	kind     string // "artist" or "album"
	id       string
	title    string
	image    string
}

// peekState holds the Peek drawer's visibility, active target, and drill-down stack.
type peekState struct {
	open    bool
	current peekTarget
	history []peekTarget
}

func peekEqual(a, b peekState) bool {
	return a.open == b.open && a.current == b.current && slices.Equal(a.history, b.history)
}

type peekBodyKey struct {
	sourceID string
	kind     string
	id       string
	depth    int
}

var (
	peekEase        = ui.CubicBezier(0.22, 1, 0.36, 1)
	peekStageAnim   = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 280 * time.Millisecond, Ease: ui.EaseOut}, Pose: true, Opacity: true, Radius: true})
	peekSheetAnim   = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 280 * time.Millisecond, Ease: peekEase}, Pose: true, Opacity: true})
	peekVeilAnim    = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 220 * time.Millisecond, Ease: peekEase}, Opacity: true})
	peekVeilColor   = s.LightDark(s.RGBA(0, 0, 0, 0.14), s.RGBA(0, 0, 0, 0.44))
	peekShadowColor = s.LightDark(s.RGBA(0, 0, 0, 0.18), s.RGBA(0, 0, 0, 0.58))
)

// openPeek opens the right-side Peek preview drawer for an artist or album and kicks off loading.
func (a *app) openPeek(sourceID, kind, id, title, image string) {
	if id == "" || (kind != "artist" && kind != "album") {
		return
	}
	lib := a.libOf(sourceID)
	if lib == nil {
		lib = a.library
	}
	if lib == nil || !lib.can(kind) {
		return
	}
	a.accountOpen.Set(false)
	a.searchOpen.Set(false)
	a.peek.Set(peekState{
		open:    true,
		current: peekTarget{sourceID: lib.id, kind: kind, id: id, title: title, image: image},
	})
	a.loadPeekTarget(lib, kind, id)
}

// drillPeek pushes the current Peek target onto history and opens target inside the drawer.
func (a *app) drillPeek(target peekTarget) {
	if target.id == "" || (target.kind != "artist" && target.kind != "album") {
		return
	}
	lib := a.libOf(target.sourceID)
	if lib == nil {
		lib = a.library
	}
	if lib == nil || !lib.can(target.kind) {
		return
	}
	st := a.peek.Peek()
	hist := append(slices.Clone(st.history), st.current)
	target.sourceID = lib.id
	a.peek.Set(peekState{open: true, current: target, history: hist})
	a.loadPeekTarget(lib, target.kind, target.id)
}

// popPeek returns to the previous target in the Peek drill-down stack, or closes the drawer.
func (a *app) popPeek() {
	st := a.peek.Peek()
	if !st.open {
		return
	}
	if len(st.history) == 0 {
		a.closePeek()
		return
	}
	last := st.history[len(st.history)-1]
	a.peek.Set(peekState{open: true, current: last, history: slices.Clone(st.history[:len(st.history)-1])})
	if lib := a.libOf(last.sourceID); lib != nil {
		a.loadPeekTarget(lib, last.kind, last.id)
	}
}

// closePeek dismisses the Peek drawer smoothly.
func (a *app) closePeek() {
	st := a.peek.Peek()
	if !st.open {
		return
	}
	st.open = false
	a.peek.Set(st)
}

func (a *app) loadPeekTarget(lib *library, kind, id string) {
	if lib == nil || id == "" {
		return
	}
	if kind == "artist" {
		a.loadArtist(lib, id)
	} else {
		a.loadAlbum(lib, id)
	}
}

// peekOverlay renders the dim backdrop veil and floating right-side preview drawer.
func (a *app) peekOverlay() {
	p := a.pal
	peekOpen := ui.NewMemo(func() bool { return a.peek.Get().open })
	bodyKey := ui.NewMemo(func() peekBodyKey {
		st := a.peek.Get()
		return peekBodyKey{
			sourceID: st.current.sourceID,
			kind:     st.current.kind,
			id:       st.current.id,
			depth:    len(st.history),
		}
	})

	ui.Show(peekOpen, func() {
		ui.Box().Key("peek-overlay").Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
		).Children(func() {
			veil := ui.ButtonBase().Key("peek-veil").Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
				s.Background(peekVeilColor),
				s.Enter(s.Opacity(0)),
				s.Exit(s.Opacity(0)),
				peekVeilAnim,
			).FocusRing(false).Label(T("Dismiss"))
			veil.OnClick(a.closePeek)

			sheet := ui.Column().Key("peek-drawer").Style(
				s.Position(s.Absolute), s.Top(14), s.Right(14), s.Bottom(14),
				s.Width(s.Percent(52)), s.MinWidth(420), s.MaxWidth(560),
				s.Radius(20), s.Overflow(s.Clip),
				s.Background(p.bg),
				s.BorderWidth(1), s.BorderColor(p.line),
				s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 36, Color: peekShadowColor}),
				s.Enter(s.X(460), s.Opacity(0)),
				s.Exit(s.X(460), s.Opacity(0)),
				peekSheetAnim,
			)
			sheet.Children(func() {
				ui.DynamicOn(bodyKey.Get, func(k peekBodyKey) {
					a.peekBody(k)
				})
			})
		})
	})
}

func (a *app) peekBody(k peekBodyKey) {
	p := a.pal
	lib := a.libOf(k.sourceID)
	if lib == nil {
		lib = a.library
	}
	tab := ui.NewSignal("tracks")

	kicker := "ALBUM"
	if k.kind == "artist" {
		kicker = "ARTIST"
	}

	// Top bar: optional drill-down back button + kicker, spacer, expand ↗ + close ×.
	ui.Row().Key("peek-topbar").Style(
		s.Width(s.Fill), s.Align(s.Center), s.NoShrink(true),
		s.Padding(14, 16, 8, 20),
	).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			if k.depth > 0 {
				back := ui.ButtonBase().Key("peek-back").Style(
					s.Width(28), s.Height(28), s.Radius(14),
					s.Align(s.Center), s.Justify(s.Center),
					s.Hover(s.Background(p.hover)),
					s.Pressed(s.Scale(0.92)),
					headerBtnTransition,
				).FocusRing(false).Label(T("Back")).Tooltip(T("Back"))
				back.Children(func() {
					ui.Icon(iconBack).Style(s.Width(15), s.Height(15), s.TextColor(p.text))
				})
				back.OnClick(a.popPeek)
			}
			ui.Text(kicker).Style(s.FontSize(11), s.FontWeight(500), s.LetterSpacing(0.8), s.TextColor(p.muted))
		})

		ui.Box().Style(s.Grow(1))

		ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
			expand := ui.ButtonBase().Key("peek-expand").Style(
				s.Width(28), s.Height(28), s.Radius(14),
				s.Align(s.Center), s.Justify(s.Center),
				s.Hover(s.Background(p.hover)),
				s.Pressed(s.Scale(0.92)),
				headerBtnTransition,
			).FocusRing(false).Label(T("Open")).Tooltip(T("Open"))
			expand.Children(func() {
				ui.Icon(iconArrowUpRight).Style(s.Width(14), s.Height(14), s.TextColor(p.muted))
			})
			expand.OnClick(func() {
				a.closePeek()
				page := pageAlbum
				if k.kind == "artist" {
					page = pageArtist
				}
				a.openPage(route{page: page, src: k.sourceID, id: k.id})
			})

			closeBtn := ui.ButtonBase().Key("peek-close").Style(
				s.Width(28), s.Height(28), s.Radius(14),
				s.Align(s.Center), s.Justify(s.Center),
				s.Hover(s.Background(p.hover)),
				s.Pressed(s.Scale(0.92)),
				headerBtnTransition,
			).FocusRing(false).Label(T("Close")).Tooltip(T("Close"))
			closeBtn.Children(func() {
				ui.Icon(iconX).Style(s.Width(15), s.Height(15), s.TextColor(p.muted))
			})
			closeBtn.OnClick(a.closePeek)
		})
	})

	ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinHeight(0)).Children(func() {
		ui.Dynamic(func() {
			if lib == nil {
				a.empty(T("Nothing here yet"))
				return
			}
			lib.pageRev.Get()
			if k.kind == "artist" {
				d := lib.artists[k.id]
				if d == nil || d.page == nil {
					if d != nil && !d.loading {
						a.peekError(d.err, func() { a.loadArtist(lib, k.id) })
						return
					}
					a.peekSkeleton(a.pageShimmer(), true)
					return
				}
				a.peekArtistContent(lib, d, tab)
				return
			}
			d := lib.albums[k.id]
			if d == nil || d.album == nil {
				if d != nil && !d.loading {
					a.peekError(d.err, func() { a.loadAlbum(lib, k.id) })
					return
				}
				a.peekSkeleton(a.pageShimmer(), false)
				return
			}
			a.peekAlbumContent(lib, d)
		})
	})
}

func (a *app) peekError(msg string, retry func()) {
	ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(24)).Children(func() {
		if msg == "" {
			msg = T("Nothing here yet")
		}
		ui.Text(msg).Style(s.FontSize(13), s.TextColor(a.pal.muted), s.TextAlign(s.Center))
		if retry != nil {
			ui.Button(T("Retry")).Key("peek-retry").OnClick(retry)
		}
	})
}

func (a *app) peekSkeleton(sh shimmer, isArtist bool) {
	radius := float32(14)
	if isArtist {
		radius = 40
	}
	ui.Column().Key("peek-skeleton").Style(s.Grow(1), s.Padding(6, 20, 20, 20), s.Gap(6)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Padding(0, 0, 14, 0)).Children(func() {
			sh.bone(radius).Style(s.Width(80), s.Height(80))
			ui.Column().Style(s.Grow(1), s.Gap(8)).Children(func() {
				sh.bone(6).Style(s.Width(148), s.Height(20))
				sh.bone(5).Style(s.Width(112), s.Height(12))
				ui.Row().Style(s.Gap(8), s.Padding(4, 0, 0, 0)).Children(func() {
					sh.bone(15).Style(s.Width(76), s.Height(30))
					sh.bone(15).Style(s.Width(68), s.Height(30))
				})
			})
		})
		dashedDivider(a.pal.line)
		for i := range 6 {
			ui.Row().Key(i).Style(s.Height(50), s.Align(s.Center), s.Gap(10), s.NoShrink(true)).Children(func() {
				sh.bone(4).Style(s.Width(18), s.Height(12))
				sh.bone(7).Style(s.Width(36), s.Height(36))
				ui.Column().Style(s.Grow(1), s.Gap(5)).Children(func() {
					sh.text(13, 1.3).Style(s.Width(s.Percent(boneWidth(i) * 0.85)))
					sh.text(11, 1.3).Style(s.Width(s.Percent(boneWidth(i+4) * 0.55)))
				})
				sh.bone(4).Style(s.Width(32), s.Height(11))
			})
		}
	})
}

func (a *app) peekActionCapsules(tracks []music.Track, extra func()) {
	p := a.pal
	ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(8), s.Padding(8, 0, 0, 0)).Children(func() {
		if len(tracks) > 0 {
			play := ui.ButtonBase().Key("peek-play-all").Style(
				s.Height(30), s.Padding(0, 14), s.Radius(15), s.Gap(5),
				s.Align(s.Center), s.Justify(s.Center),
				s.Background(p.button), s.TextColor(p.onButton),
				s.Hover(s.Background(pillButtonHover)),
				s.Pressed(s.Scale(0.95)),
				pillBtnTransition,
			).FocusRing(false).Label(T("Play"))
			play.Children(func() {
				ui.Icon(iconPlay).Style(s.Width(11), s.Height(11))
				ui.Text(T("Play")).Style(s.FontSize(12), s.FontWeight(600), s.SingleLine(true))
			})
			play.OnClick(func() {
				if a.pl.Shuffle() {
					a.pl.ToggleShuffle()
				}
				a.pl.PlayQueue(tracks, firstPlayable(tracks))
			})

			shuffle := ui.ButtonBase().Key("peek-shuffle-all").Style(
				s.Height(30), s.Padding(0, 12), s.Radius(15), s.Gap(5),
				s.Align(s.Center), s.Justify(s.Center),
				s.Background(s.Transparent), s.TextColor(p.text),
				s.BorderWidth(1), s.BorderColor(p.line),
				s.Hover(s.Background(p.hover)),
				s.Pressed(s.Scale(0.95)),
				pillBtnTransition,
			).FocusRing(false).Label(T("Shuffle"))
			shuffle.Children(func() {
				ui.Icon(iconShuffle).Style(s.Width(12), s.Height(12))
				ui.Text(T("Shuffle")).Style(s.FontSize(12), s.FontWeight(500), s.SingleLine(true))
			})
			shuffle.OnClick(func() {
				a.pl.PlayShuffled(tracks)
			})
		}
		if extra != nil {
			extra()
		}
	})
}

func (a *app) peekArtistContent(lib *library, d *artistData, tab *ui.Signal[string]) {
	p := a.pal
	page := d.page
	ar := &page.Artist
	tracks := page.Tracks

	// Hero row.
	ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Padding(6, 20, 16, 20), s.NoShrink(true)).Children(func() {
		ui.Box().Style(s.Width(80), s.Height(80), s.Radius(40), s.NoShrink(true), s.Background(p.sidebar)).Children(func() {
			a.coverFillFallback(ar.ImageURL, ar.Name, 160, 40)
		})
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(ar.Name).Style(s.FontSize(20), s.FontWeight(700), s.TextColor(p.text), s.SingleLine(true))
			var stats []string
			if len(tracks) > 0 {
				stats = append(stats, i18n.Songs(len(tracks)))
			}
			if n := len(page.Albums); n == 1 {
				stats = append(stats, T("1 album"))
			} else if n > 1 {
				stats = append(stats, Tf("%d albums", n))
			}
			if len(stats) > 0 {
				ui.Text(strings.Join(stats, " · ")).Style(s.FontSize(12), s.TextColor(p.muted), s.SingleLine(true))
			}
			a.peekActionCapsules(tracks, func() {
				if lib.can("followArtist") {
					follow := ui.ButtonBase().Key("peek-follow-artist").Style(
						s.Height(30), s.Padding(0, 12), s.Radius(15), s.Gap(5),
						s.Align(s.Center), s.Justify(s.Center),
						s.Background(s.Transparent), s.TextColor(p.text),
						s.BorderWidth(1), s.BorderColor(p.line),
						s.Hover(s.Background(p.hover)),
						s.Pressed(s.Scale(0.95)),
						pillBtnTransition,
					).FocusRing(false).Label(func() string {
						lib.pageRev.Get()
						if ar.Following {
							return T("Following")
						}
						return T("Follow")
					})
					follow.Children(func() {
						ui.Icon(func() *ui.SVG {
							lib.pageRev.Get()
							if ar.Following {
								return iconCheck
							}
							return iconPlus
						}).Style(s.Width(12), s.Height(12))
						ui.Text(func() string {
							lib.pageRev.Get()
							if ar.Following {
								return T("Following")
							}
							return T("Follow")
						}).Style(s.FontSize(12), s.FontWeight(500), s.SingleLine(true))
					})
					follow.OnClick(func() { a.toggleFollow(lib, d) })
				}
			})
		})
	})

	// Section header with dashed divider and capsule tab switcher.
	tabBtn := func(key, label string) {
		selected := ui.NewMemo(func() bool { return tab.Get() == key })
		b := ui.ButtonBase().Key("peek-tab-" + key).Style(
			s.Height(26), s.Padding(0, 12), s.Radius(13),
			s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				if selected.Get() {
					return s.Of(s.Background(p.button), s.Hover(s.Background(p.button)))
				}
				return s.Of(s.Background(s.Transparent), s.Hover(s.Background(p.hover)))
			}),
			headerBtnTransition,
		).FocusRing(false).Label(label)
		b.Children(func() {
			ui.Text(label).Style(
				s.FontSize(11), s.FontWeight(500), s.SingleLine(true),
				s.TextColor(func() s.Color {
					if selected.Get() {
						return p.onButton
					}
					return p.muted
				}),
			)
		})
		b.OnClick(func() { tab.Set(key) })
	}

	ui.Column().Style(s.Padding(0, 20, 10, 20), s.Gap(12), s.NoShrink(true)).Children(func() {
		dashedDivider(p.line)
		ui.Row().Style(s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				if tab.Get() == "albums" {
					return T("Albums")
				}
				return T("Songs")
			}).Style(s.FontSize(13), s.FontWeight(600), s.TextColor(p.text))
			ui.Box().Style(s.Grow(1))
			ui.Row().Style(
				s.Padding(2), s.Radius(15), s.Gap(2),
				s.Background(p.sidebar), s.BorderWidth(1), s.BorderColor(p.line),
			).Children(func() {
				tabBtn("tracks", T("Songs"))
				tabBtn("albums", T("Albums"))
			})
		})
	})

	// Tab body.
	ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinHeight(0)).Children(func() {
		ui.DynamicOn(tab.Get, func(active string) {
			if active == "albums" {
				if len(page.Albums) == 0 {
					a.empty(T("No albums"))
					return
				}
				ui.ScrollView().Key("peek-albums").Style(s.Grow(1)).Children(func() {
					ui.Box().Style(
						s.Columns(s.Repeat(2, s.Fr(1))),
						s.GapX(10), s.GapY(10),
						s.Padding(0, 14, 24, 14),
					).Children(func() {
						for i := range page.Albums {
							al := page.Albums[i]
							card := ui.ButtonBase().Key("peek-album-" + al.ID).Style(
								s.Direction(s.Vertical), s.Align(s.Stretch),
								s.Padding(6), s.Radius(14), s.Gap(6),
								s.Hover(s.Background(p.hover)),
								headerBtnTransition,
							).FocusRing(false).Label(al.Name)
							card.Children(func() {
								ui.Box().Style(s.Width(s.Fill), s.AspectRatio(1), s.Radius(12)).Children(func() {
									a.coverFillFallback(al.ImageURL, al.Name, 240, 12)
								})
								ui.Text(al.Name).Style(s.FontSize(12), s.FontWeight(500), s.TextColor(p.text), s.SingleLine(true))
								sub := al.Released
								if len(sub) >= 4 {
									sub = sub[:4]
								}
								if sub == "" {
									sub = artistNames(al.Artists)
								}
								if sub != "" {
									ui.Text(sub).Style(s.FontSize(11), s.TextColor(p.muted), s.SingleLine(true))
								}
							})
							card.OnClick(func() {
								a.drillPeek(peekTarget{
									sourceID: lib.id,
									kind:     "album",
									id:       al.ID,
									title:    al.Name,
									image:    al.ImageURL,
								})
							})
						}
					})
				})
				return
			}
			if len(tracks) == 0 {
				a.empty(T("Nothing here yet"))
				return
			}
			a.peekTrackList(tracks, true)
		})
	})
}

func (a *app) peekAlbumContent(lib *library, d *albumData) {
	p := a.pal
	page := d.album
	al := &page.Album
	tracks := page.Tracks

	// Hero row.
	ui.Row().Style(s.Align(s.Center), s.Gap(16), s.Padding(6, 20, 16, 20), s.NoShrink(true)).Children(func() {
		ui.Box().Style(
			s.Width(84), s.Height(84), s.Radius(14), s.NoShrink(true),
			s.BorderWidth(1), s.BorderColor(coverBorderTint),
		).Children(func() {
			a.coverFillFallback(al.ImageURL, al.Name, 160, 14)
		})
		ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(al.Name).Style(s.FontSize(20), s.FontWeight(700), s.TextColor(p.text), s.SingleLine(true))
			var parts []string
			if names := artistNames(al.Artists); names != "" {
				parts = append(parts, names)
			}
			if len(al.Released) >= 4 {
				parts = append(parts, al.Released[:4])
			}
			if len(tracks) > 0 {
				parts = append(parts, i18n.Songs(len(tracks)))
			}
			if len(parts) > 0 {
				ui.Text(strings.Join(parts, " · ")).Style(s.FontSize(12), s.TextColor(p.muted), s.SingleLine(true))
			}
			a.peekActionCapsules(tracks, func() {
				if lib.can("saveAlbum") {
					save := ui.ButtonBase().Key("peek-save-album").Style(
						s.Height(30), s.Padding(0, 12), s.Radius(15), s.Gap(5),
						s.Align(s.Center), s.Justify(s.Center),
						s.Background(s.Transparent), s.TextColor(p.text),
						s.BorderWidth(1), s.BorderColor(p.line),
						s.Hover(s.Background(p.hover)),
						s.Pressed(s.Scale(0.95)),
						pillBtnTransition,
					).FocusRing(false).Label(func() string {
						lib.pageRev.Get()
						if al.Saved {
							return T("Saved")
						}
						return TC("Save", "library")
					})
					save.Children(func() {
						ui.Icon(func() *ui.SVG {
							lib.pageRev.Get()
							if al.Saved {
								return iconCheck
							}
							return iconPlus
						}).Style(s.Width(12), s.Height(12))
						ui.Text(func() string {
							lib.pageRev.Get()
							if al.Saved {
								return T("Saved")
							}
							return TC("Save", "library")
						}).Style(s.FontSize(12), s.FontWeight(500), s.SingleLine(true))
					})
					save.OnClick(func() { a.toggleAlbumSaved(lib, d) })
				}
			})
		})
	})

	ui.Box().Style(s.Padding(0, 20, 8, 20), s.NoShrink(true)).Children(func() {
		dashedDivider(p.line)
	})

	ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinHeight(0)).Children(func() {
		if len(tracks) == 0 {
			a.empty(T("Nothing here yet"))
			return
		}
		a.peekTrackList(tracks, false)
	})
}

type peekTrackItem struct {
	idx int
	id  string
}

func (a *app) peekTrackList(tracks []music.Track, showAlbumSub bool) {
	p := a.pal
	items := make([]peekTrackItem, len(tracks))
	for i := range tracks {
		items[i] = peekTrackItem{idx: i, id: tracks[i].ID}
	}
	l := ui.List(items, func(it peekTrackItem) peekTrackItem { return it }, func(it peekTrackItem, _ ui.ListRow) {
		i := it.idx
		tr := &tracks[i]
		playing := ui.NewMemo(func() bool {
			return sameTrack(a.ps.track.Get(), tr)
		})
		btn := ui.ButtonBase().Key(tr.ID).Style(
			s.Height(50), s.Padding(0, 10), s.Gap(10), s.Radius(10), s.Align(s.Center),
			s.Background(func() s.Color {
				if playing.Get() {
					return p.press
				}
				return s.Transparent
			}),
			s.Hover(s.Background(p.hover)),
			hoverColor100,
		).FocusRing(false).Label(tr.Name).ContextMenu(a.songItems(tr, ""))
		if tr.Unavailable {
			btn.Style(s.Opacity(0.42))
		}
		btn.Children(func() {
			ui.Box().Style(s.Width(22), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
				ui.Dynamic(func() {
					if playing.Get() {
						a.nowPlayingBars()
						return
					}
					ui.Textf("%d", i+1).Style(s.FontSize(11), s.FontFeatures("tnum"), s.TextColor(p.muted))
				})
			})
			ui.Box().Style(s.Width(36), s.Height(36), s.Radius(7), s.NoShrink(true)).Children(func() {
				a.coverFillFallback(tr.Album.ImageURL, tr.Name, 96, 7)
			})
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(tr.Name).Style(
					s.FontSize(13),
					s.FontWeight(func() s.Weight {
						if playing.Get() {
							return 600
						}
						return 500
					}),
					s.TextColor(p.text), s.SingleLine(true),
				)
				sub := tr.ArtistNames()
				if showAlbumSub && tr.Album.Name != "" {
					sub = tr.Album.Name
				}
				if sub != "" {
					ui.Text(sub).Style(s.FontSize(11), s.TextColor(p.muted), s.SingleLine(true))
				}
			})
			ui.Text(clock(tr.Length())).Style(s.FontSize(11), s.FontFeatures("tnum"), s.TextColor(p.muted), s.NoShrink(true))
		})
		btn.OnClick(func() {
			if !tr.Unavailable {
				a.pl.PlayTrack(tracks, i)
			}
		})
	}).Style(
		s.Grow(1),
		s.Padding(0, 10, 24, 10),
	)
	l.Key("peek-tracks")
}
