package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/i18n"
	"yoho-music/internal/local"
	"yoho-music/internal/music"
	"yoho-music/internal/player"
)

const (
	pagePad         = 40
	libraryGridCols = 5
	cardColGap      = 20
	cardRowGap      = 24
	cardCoverRadius = 15
	heroCoverSize   = 186
)

// paperContentWidth returns the width of the centered 78% paper column.
func paperContentWidth(winWidth float32) float32 {
	return winWidth * paperWidthPercent / 100
}

// columns returns the fixed 5-column fluid library grid count.
func (a *app) columns(min float32) int {
	return libraryGridCols
}

// columnsPeek returns the fixed 5-column fluid library grid count.
func (a *app) columnsPeek(min float32) int {
	return libraryGridCols
}

func (a *app) heading(title, sub string) {
	ui.Column().Style(style.Gap(4), style.Margin(0, 0, 18, 0)).Children(func() {
		if sub != "" {
			ui.Text(sub).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(a.pal.muted), style.LetterSpacing(0.4))
		}
		ui.Text(title).Style(style.FontSize(30), style.FontWeight(700), style.LetterSpacing(-0.6))
	})
}

func (a *app) section(title string) ui.Element {
	return ui.Text(title).Style(style.FontSize(19), style.FontWeight(700), style.LetterSpacing(-0.3), style.Margin(34, 0, 14, 0))
}

// homeHello is the heading of Home: a greeting, to whoever is signed in, and
// the day.
func (a *app) homeHello(now time.Time) {
	ui.Column().Style(style.Gap(4), style.Margin(0, 0, 18, 0)).Children(func() {
		ui.Text(i18n.Today(now)).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(a.pal.muted), style.LetterSpacing(0.4))
		ui.Text(func() string {
			lib := a.libSig.Get()
			if lib != nil {
				lib.accountRev.Get()
			}
			hello := greeting(now)
			if lib != nil && lib.account != nil && lib.account.Name != "" {
				hello = Tf("%s, %s", hello, lib.account.Name)
			}
			return hello
		}).Style(style.FontSize(30), style.FontWeight(700), style.LetterSpacing(-0.6))
	})
}

// homePage is what the source makes up itself, if it does; else what it played
// lately and its playlists; else, with nothing yet, a way to get started.
func (a *app) homePage() {
	c := ui.Current()
	now := c.Now()
	lib := a.library
	ui.Dynamic(func() {
		lib.homeRev.Get()
		lib.mineRev.Get()
		lib.accountRev.Get()
		a.localRev.Get()
		if lib.home != nil && len(lib.home.Sections) > 0 {
			a.browseRows(lib.home, "", func() { a.homeHello(now) })
			return
		}
		loading := lib.homeLoading || !lib.started || lib.accountUnknown()
		// A source that makes up its own Home shows none of this one until it said
		// it has none: its playlists, loaded first, would show here, then make way.
		nothing := len(lib.recent) == 0 && len(lib.mine) == 0 && len(lib.saved) == 0 || lib.can("home") && loading
		if nothing && !loading {
			if lib.homeErr != "" {
				a.centered(lib.homeErr, func() { a.loadHome(lib) })
				return
			}
			a.emptyHome()
			return
		}
		top, bottom := a.insets()
		ui.ScrollView().Key(a.route.Peek()).TrackScroll(a.pageScroll).Style(
			style.Grow(1),
			style.Padding(top+pageGap, 0, bottom+48, 0),
		).ScrollbarInsets(style.Pad(top, 0, bottom, 0)).Children(func() {
			paperWrap(func() {
				a.homeHello(now)
				if nothing {
					a.homeSkeleton(a.pageShimmer(), lib.can("home"))
					return
				}
				if len(lib.recent) > 0 {
					a.section(T("Recently Played")).Style(style.Margin(0, 0, 8, 0))
					recent := lib.recent[:min(len(lib.recent), 8)]
					ui.Column().Style(style.Margin(0, -12, 0, -12)).Children(func() {
						for i := range recent {
							a.trackRow(recent, i, true, "")
						}
					})
				}
				lists := append(append([]music.Playlist(nil), lib.mine...), lib.saved...)
				if len(lists) > 0 {
					if len(lib.recent) > 0 {
						dashedDivider(a.pal.line).Style(style.Margin(22, 0, 10, 0))
					}
					a.section(T("Playlists")).Style(style.Margin(8, 0, 14, 0))
					ui.Box().Style(
						style.Columns(style.Repeat(libraryGridCols, style.Fr(1))),
						style.GapX(cardColGap), style.GapY(cardRowGap),
					).Children(func() {
						for i := range lists {
							a.playlistCard(&lists[i])
						}
					})
				}
			})
		})
	})
}

// pickFolders asks the listener for folders with a native dialog, on a
// goroutine, for it blocks; tests replace it.
var pickFolders = func(a *app, got func([]string)) {
	go func() {
		paths, err := mygoOpenFolders(a)
		if err == nil && len(paths) > 0 {
			a.post(func() { got(paths) })
		}
	}()
}

// addMusicFolder asks for folders of music and starts looking through them.
func (a *app) addMusicFolder() {
	pickFolders(a, func(paths []string) {
		if a.local != nil {
			a.local.AddFolders(paths...)
			bump(a.localRev)
		}
	})
}

// emptyHome invites the listener to do what gets the source going.
func (a *app) emptyHome() {
	p := a.pal
	lib := a.library
	top, bottom := a.insets()
	ui.Column().Key("empty-home").Style(style.Grow(1), style.Padding(top, 40, bottom, 40), style.Align(style.Center), style.Justify(style.Center), style.Gap(8)).Children(func() {
		switch {
		case lib.id == local.ID && a.local != nil && a.local.Scanning():
			ui.Box().Style(style.Width(72), style.Height(72), style.Radius(20), style.Align(style.Center), style.Justify(style.Center), style.Background(p.hover), style.Margin(0, 0, 8, 0)).Children(func() {
				ui.Icon(iconFolder).Style(style.Width(32), style.Height(32), style.TextColor(p.muted))
			})
			ui.Text(T("Looking for music…")).Style(style.FontSize(22), style.FontWeight(700), style.LetterSpacing(-0.3))
			ui.Text(T("Songs will show here as they're found.")).Style(style.FontSize(13.5), style.TextColor(p.muted), style.TextAlign(style.Center))
		case lib.id == local.ID:
			// [untitled]-style pink-magenta album sleeve with a peeking disc on the right.
			ui.Box().Style(style.Width(108), style.Height(108), style.Margin(0, 0, 8, 0)).Children(func() {
				ui.Box().Style(
					style.Position(style.Absolute), style.Right(-16), style.Top(10),
					style.Width(88), style.Height(88), style.Radius(44),
					ui.GradientFill(ui.LinearGradient{Angle: 135, From: style.Hex("#f3d4fa"), To: style.Hex("#9a55d8")}),
					style.BorderWidth(1), style.BorderColor(style.RGBA(255, 255, 255, 0.35)),
				)
				ui.Box().Style(
					style.Width(108), style.Height(108), style.Radius(14),
					ui.GradientFill(ui.LinearGradient{Angle: 135, From: style.Hex("#ffa3ee"), To: style.Hex("#e544d8")}),
					style.Shadow(style.BoxShadow{X: 0, Y: 10, Blur: 24, Color: style.RGBA(229, 68, 216, 0.22)}),
				)
			})
			title, sub := T("Add a music folder"), T("Add the folders where your music lives")
			if a.local != nil && len(a.local.Folders()) > 0 {
				title, sub = T("No music found"), T("There are no music files in the folders you chose. Try another.")
			}
			ui.Text(title).Style(style.FontSize(17), style.FontWeight(600), style.LetterSpacing(-0.2), style.TextColor(p.text))
			ui.Text(sub).Style(style.FontSize(13), style.TextColor(p.muted), style.TextAlign(style.Center), style.MaxWidth(420), style.LineHeight(1.45))
			addBtn := ui.ButtonBase().Key("add-folder").Style(
				style.Height(38), style.Padding(0, 22), style.Radius(19),
				style.Background(p.button), style.TextColor(p.onButton),
				style.Align(style.Center), style.Justify(style.Center),
				style.Margin(6, 0, 0, 0),
				style.Hover(style.Background(pillButtonHover)),
				style.Pressed(style.Scale(0.96)),
				pillBtnTransition,
			).FocusRing(false).Label(T("Add a Music Folder"))
			addBtn.Children(func() {
				ui.Text(T("Add a Music Folder")).Style(style.FontSize(13), style.FontWeight(600), style.SingleLine(true))
			})
			addBtn.OnClick(a.addMusicFolder)

			// Secondary soft-gray discovery card pointing to Plugins.
			ui.Column().Style(
				style.Width(360), style.MaxWidth(style.Percent(90)), style.Radius(18),
				style.Background(p.sidebar), style.Padding(22, 24),
				style.Align(style.Center), style.Gap(6), style.Margin(24, 0, 0, 0),
			).Children(func() {
				ui.Text(T("Plugins")).Style(style.FontSize(14), style.FontWeight(600), style.TextColor(p.text))
				ui.Text(T("Browse plugins or connect more music sources.")).Style(style.FontSize(12), style.TextColor(p.muted), style.TextAlign(style.Center))
				marketBtn := ui.ButtonBase().Key("empty-plugins").Style(
					style.Height(34), style.Padding(0, 18), style.Radius(17),
					style.Background(p.hover), style.TextColor(p.text),
					style.Align(style.Center), style.Justify(style.Center),
					style.Margin(4, 0, 0, 0),
					style.Hover(style.Background(p.press)),
					style.Pressed(style.Scale(0.96)),
					pillBtnTransition,
				).FocusRing(false).Label(T("Open Plugins"))
				marketBtn.Children(func() {
					ui.Text(T("Open Plugins")).Style(style.FontSize(12), style.FontWeight(600), style.SingleLine(true))
				})
				marketBtn.OnClick(func() { a.open(route{page: pagePlugins}) })
			})
		case lib.signedOut():
			ui.Box().Style(style.Width(72), style.Height(72), style.Radius(20), style.Align(style.Center), style.Justify(style.Center), style.Background(p.hover), style.Margin(0, 0, 8, 0)).Children(func() {
				ui.Icon(iconNote).Style(style.Width(32), style.Height(32), style.TextColor(p.muted))
			})
			ui.Text(Tf("Sign in to %s", lib.name())).Style(style.FontSize(22), style.FontWeight(700), style.LetterSpacing(-0.3))
			pillButton(iconUser, T("Sign In"), p.button, p.onButton).Key("sign-in").Style(style.Margin(10, 0, 0, 0)).OnClick(func() {
				a.promptSignIn(lib)
			})
		default:
			ui.Box().Style(style.Width(72), style.Height(72), style.Radius(20), style.Align(style.Center), style.Justify(style.Center), style.Background(p.hover), style.Margin(0, 0, 8, 0)).Children(func() {
				ui.Icon(iconNote).Style(style.Width(32), style.Height(32), style.TextColor(p.muted))
			})
			ui.Text(T("Nothing here yet")).Style(style.FontSize(22), style.FontWeight(700), style.LetterSpacing(-0.3))
			if a.can("search") {
				ui.Text(T("Search for something to play.")).Style(style.FontSize(13.5), style.TextColor(p.muted))
			}
		}
	})
}

// playlistCard is an [untitled]-style 5-column cover card for a playlist.
func (a *app) playlistCard(pl *music.Playlist) ui.Element {
	lib := a.library
	id := pl.ID
	return a.coverCardFull(pl.Name, pl.ImageURL, playlistLine(pl), func() { a.loadPlaylist(lib, id, true) }, func() {
		a.shufflePlaylist(lib, id)
	}, func() {
		a.open(route{page: pagePlaylist, id: id})
	}, nil).Key(id)
}

// shufflePlaylist loads a playlist if needed and starts playing it shuffled.
func (a *app) shufflePlaylist(lib *library, id string) {
	if pl := lib.playlists[id]; pl != nil {
		a.pl.PlayShuffled(pl.Tracks)
		return
	}
	go func() {
		pl, err := answered(lib.src.Playlist(id))
		a.post(func() {
			if err != nil {
				a.problem(lib, err, T("Couldn't load this playlist"))
				return
			}
			lib.playlists[id], lib.plAt[id] = pl, time.Now()
			bump(lib.plRev)
			a.pl.PlayShuffled(pl.Tracks)
		})
	}()
}

// playlistLine is what a playlist's card says under its name: how many songs
// it has and who made it, as strangers' playlists are told apart by their
// makers.
func playlistLine(pl *music.Playlist) string {
	var meta []string
	if pl.TrackCount > 0 {
		meta = append(meta, i18n.Songs(pl.TrackCount))
	}
	if pl.Owner != "" {
		meta = append(meta, pl.Owner)
	}
	return strings.Join(meta, " · ")
}

// coverCard is a playlist's card, or a show's or a station's: its cover over
// its name and a line under that. The button on the cover, if there's something
// for it to call, calls play; clicking the card calls open.
func (a *app) coverCard(name, cover, sub string, play, open func()) ui.Element {
	return a.coverCardFull(name, cover, sub, play, nil, open, nil)
}

var (
	cardSmoothEase = ui.CubicBezier(0.22, 1, 0.36, 1)
	cardLiftAnim   = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 240 * time.Millisecond, Ease: cardSmoothEase}, Pose: true, Shadow: true})
	coverPlayAnim  = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 220 * time.Millisecond, Ease: cardSmoothEase}, Pose: true, Opacity: true})
	hoverOpacity15 = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}, Opacity: true})
)

// coverCardWith renders an [untitled]-style library card with 15pt rounded cover,
// diagonal fallback gradient, hover scale 1.02 + overhanging 42×42 ink play badge,
// single-line title, single-line subtitle, and trailing ••• menu button.
func (a *app) coverCardWith(name, cover string, icon *ui.SVG, sub string, play, open func()) ui.Element {
	return a.coverCardFull(name, cover, sub, play, nil, open, nil)
}

func (a *app) coverCardFull(name, cover, sub string, play, shuffle, open func(), extraMenu func(*ui.Menu)) ui.Element {
	p := a.pal
	hovered := ui.NewSignal(false)
	btnHovered := ui.NewSignal(false)
	activeHover := ui.NewMemo(func() bool { return hovered.Get() || btnHovered.Get() })

	menuFn := func(m *ui.Menu) {
		if play != nil {
			m.Item(T("Play")).OnClick(play)
		}
		if shuffle != nil {
			m.Item(T("Shuffle")).OnClick(shuffle)
		}
		if open != nil {
			m.Item(T("Open")).OnClick(open)
		}
		if extraMenu != nil {
			if play != nil || shuffle != nil || open != nil {
				m.Separator()
			}
			extraMenu(m)
		}
	}

	card := ui.Column().Style(
		style.Width(style.Fill), style.Gap(10), style.Align(style.Stretch),
	)
	if extraMenu != nil {
		card.ContextMenu(extraMenu)
	}
	card.Children(func() {
		// Square 1:1 cover container; do NOT set Overflow(Clip) on scaled parent so GPU draws smoothly.
		coverBox := ui.Box().Style(style.Width(style.Fill), style.AspectRatio(1))
		coverBox.OnHover(func(in bool) { hovered.Set(in) })
		coverBox.Children(func() {
			art := ui.ButtonBase().Key("cover").Style(
				style.Width(style.Fill), style.Height(style.Fill), style.Radius(cardCoverRadius),
				style.Dynamic(func() style.Attr {
					if activeHover.Get() {
						return style.Of(
							style.Scale(1.02),
							style.Shadow(style.BoxShadow{X: 0, Y: 6, Blur: 16, Spread: 0, Color: p.cardShade}),
						)
					}
					return style.Of(
						style.Scale(1),
						style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Color: style.Transparent}),
					)
				}),
				style.Pressed(style.Scale(0.985)),
				cardLiftAnim,
			).FocusRing(false).Label(name)
			art.Children(func() {
				a.coverFillFallback(cover, name, 400, cardCoverRadius)
			})
			if open != nil {
				art.OnClick(open)
			}
			if play != nil {
				a.coverPlayButton(activeHover, btnHovered, name, play)
			}
		})

		ui.Column().Style(style.Gap(3)).Children(func() {
			titleBtn := ui.ButtonBase().Key("title").Style(
				style.Width(style.Fill), style.Justify(style.Start), style.Align(style.Center),
				style.Hover(style.Opacity(0.72)),
				hoverOpacity15,
			).FocusRing(false)
			titleBtn.Children(func() {
				ui.Text(name).Style(style.FontSize(13), style.FontWeight(600), style.TextColor(cardTitleColor), style.SingleLine(true))
			})
			if open != nil {
				titleBtn.OnClick(open)
			}

			ui.Row().Style(style.Align(style.Center), style.Gap(4)).Children(func() {
				if sub != "" {
					ui.Text(sub).Style(style.FontSize(12), style.FontWeight(400), style.TextColor(cardSubColor), style.SingleLine(true), style.Grow(1), style.Shrink(1), style.MinWidth(0))
				} else {
					ui.Box().Style(style.Grow(1))
				}
				more := ui.ButtonBase().Key("more").Style(
					style.Width(22), style.Height(22), style.Radius(5),
					style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true),
					style.Hover(style.Background(p.hover)),
					style.Pressed(style.Scale(0.92)),
					headerBtnTransition,
				).FocusRing(false).Label(T("More"))
				more.Children(func() {
					ui.Icon(iconMore).Style(style.Width(14), style.Height(14), style.TextColor(cardSubColor))
				})
				more.Menu(menuFn)
			})
		})
	})
	return card
}

// coverFill fills its parent with a cover, its corners rounded by radius.
// The cover rounds itself rather than its parent clipping it: a clip moved
// by a transform, as a card scaling under the pointer, is drawn on the CPU.
func (a *app) coverFill(url string, px int, radius float32) {
	a.coverFillFallback(url, "", px, radius)
}

// coverFillFallback fills its parent with a cover rounded by radius, or a 135°
// diagonal gradient derived from fallbackKey when url is empty or unavailable.
func (a *app) coverFillFallback(url, fallbackKey string, px int, radius float32) {
	box := ui.Box().Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0), style.Radius(radius))
	fallbackAttr := func() style.Attr {
		if fallbackKey != "" {
			return ui.GradientFill(coverGradientFor(fallbackKey))
		}
		return style.Background(a.pal.hover)
	}
	key := sized(url, px)
	if url == "" {
		box.Style(fallbackAttr())
		return
	}
	if art := a.art.get(key, false); art != nil {
		if art.bmp != nil {
			box.Children(func() { artImage(art.bmp, radius) })
			return
		}
		box.Style(fallbackAttr())
		return
	}
	bmp := ui.NewMemo(func() *ui.Bitmap { return bitmap(a.art.watch(key, false)) })
	in := ui.AnimateTo(func() float32 {
		if bmp.Get() != nil {
			return 1
		}
		return 0
	}, artFade)
	box.Children(func() {
		ui.Show(func() bool { return in.Get() < 1 }, func() {
			ui.Box().Style(
				style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0),
				style.Radius(radius),
				fallbackAttr(),
			)
		})
		ui.Show(func() bool { return bmp.Get() != nil }, func() {
			ui.Image(func() ui.ImageSource { return bmp.Get() }).Fit(ui.Cover).Style(
				style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0),
				style.Radius(radius),
				ui.LiveOpacity(in),
			)
		})
	})
}

// coverPlayButton is the [untitled]-style overhanging ink play badge (42×42pt, r=13pt,
// Right: -6, Bottom: -3) that fades and springs in when its card is hovered.
func (a *app) coverPlayButton(cardHovered *ui.Memo[bool], btnHovered *ui.Signal[bool], name string, play func()) {
	b := ui.ButtonBase().Key("play").Style(
		style.Position(style.Absolute), style.Bottom(-3), style.Right(-6),
		style.Width(42), style.Height(42), style.Radius(13),
		style.Align(style.Center), style.Justify(style.Center),
		style.Background(playBadgeBg), style.TextColor(playBadgeInk),
		style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: style.RGBA(0, 0, 0, 0.24)}),
		style.Dynamic(func() style.Attr {
			if cardHovered.Get() {
				sc := float32(1)
				if btnHovered.Get() {
					sc = 1.07
				}
				return style.Of(style.Opacity(1), style.Scale(sc), style.Y(0))
			}
			return style.Of(style.Opacity(0), style.Scale(0.82), style.Y(5))
		}),
		style.Pressed(style.Scale(0.93)),
		coverPlayAnim,
	).PassThrough(func() bool { return !cardHovered.Get() }).Label(T("Play") + " " + name).FocusRing(false)
	b.OnHover(func(in bool) { btnHovered.Set(in) })
	b.Children(func() { ui.Icon(iconPlay).Style(style.Width(14), style.Height(14), style.Margin(0, 0, 0, 1)) })
	b.OnClick(func() {
		play()
	})
}

func (a *app) playlistPage() {
	id := a.route.Peek().id
	lib := a.library
	ui.Dynamic(func() {
		lib.plRev.Get()
		pl := lib.playlists[id]
		if pl == nil {
			if !lib.loadingPl[id] {
				a.centered(lib.plErr[id], func() { a.loadPlaylist(lib, id, false) })
				return
			}
			s := a.pageShimmer()
			a.trackSkeleton(s, true, func() { a.playlistHeaderSkeleton(s) })
			return
		}
		coverURL := pl.ImageURL
		if coverURL == "" && len(pl.Tracks) > 0 {
			coverURL = pl.Tracks[0].Album.ImageURL
		}
		a.collectionTrackRows(pl.Tracks, true, pl.Name, coverURL, func() { a.playlistHeader(pl) })
	})
}

func (a *app) playlistHeader(pl *music.Playlist) {
	p := a.pal
	lib := a.library
	coverURL := pl.ImageURL
	if coverURL == "" && len(pl.Tracks) > 0 {
		coverURL = pl.Tracks[0].Album.ImageURL
	}
	ui.Row().Style(style.Gap(28), style.Align(style.End), style.Padding(0, 0, 26, 0)).Children(func() {
		ui.Box().Style(
			style.Width(heroCoverSize), style.Height(heroCoverSize), style.Radius(14), style.NoShrink(true),
			style.BorderWidth(1), style.BorderColor(coverBorderTint),
			style.Shadow(style.BoxShadow{X: 0, Y: 10, Blur: 24, Color: p.cardShade}),
		).Children(func() {
			a.coverFillFallback(coverURL, pl.Name, 600, 14)
		})
		ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Gap(6)).Children(func() {
			ui.Text(T("Playlist")).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(p.muted))
			ui.Text(pl.Name).Style(style.FontSize(28), style.FontWeight(700), style.LetterSpacing(-0.5), style.MaxLines(2), style.LineHeight(1.2))
			var meta []string
			if pl.Owner != "" {
				meta = append(meta, pl.Owner)
			}
			meta = append(meta, i18n.Songs(len(pl.Tracks)))
			if total := totalDuration(pl.Tracks); total > 0 {
				meta = append(meta, clock(total))
			}
			ui.Text(strings.Join(meta, " · ")).Style(style.FontSize(13), style.FontFeatures("tnum"), style.TextColor(p.muted), style.SingleLine(true))
			if d := strings.TrimSpace(pl.Description); d != "" {
				ui.Text(strings.ReplaceAll(d, "\n", " ")).Style(style.FontSize(12), style.TextColor(p.muted), style.MaxLines(2), style.LineHeight(1.45), style.Margin(2, 0, 0, 0))
			}
			ui.Row().Style(style.Gap(10), style.Margin(10, 0, 0, 0)).Children(func() {
				a.collectionPlayButtons(pl.Tracks)
				ui.Dynamic(func() {
					lib.mineRev.Get()
					lib.plRev.Get()
					if a.savable(pl) {
						icon, label := iconPlus, TC("Save", "library")
						if a.isSaved(pl) {
							icon, label = iconCheck, T("Saved")
						}
						pillButton(icon, label, collectionSubtleBtnBg, p.text).Key("save-playlist").OnClick(func() {
							a.toggleSaved(*pl)
						})
					}
					if mine := a.editable(pl.ID); mine != nil && (a.can("renamePlaylist") || a.can("deletePlaylist")) {
						more := iconButton(iconMore, 18, p.muted, T("More")).Key("playlist-more")
						more.Menu(func(m *ui.Menu) { a.playlistMenu(m, mine) })
					}
				})
			})
		})
	})
}

func totalDuration(tracks []music.Track) time.Duration {
	var total time.Duration
	for i := range tracks {
		total += tracks[i].Length()
	}
	return total
}

// playButtons are the buttons of a page that play what it lists, in order or
// shuffled.
func (a *app) playButtons(tracks []music.Track) {
	a.playButtonsWith(tracks, a.pal.subtle)
}

// collectionPlayButtons uses a translucent secondary pill over the blurred collection backdrop.
func (a *app) collectionPlayButtons(tracks []music.Track) {
	a.playButtonsWith(tracks, collectionSubtleBtnBg)
}

func (a *app) playButtonsWith(tracks []music.Track, secondaryBg style.Color) {
	p := a.pal
	pillButton(iconPlay, T("Play"), p.button, p.onButton).Key("play").Style(style.Padding(0, 24)).OnClick(func() {
		if a.pl.Shuffle() {
			a.pl.ToggleShuffle()
		}
		a.pl.PlayQueue(tracks, firstPlayable(tracks))
	})
	pillButton(iconShuffle, T("Shuffle"), secondaryBg, p.text).Key("shuffle").Style(style.Padding(0, 20)).OnClick(func() {
		a.pl.PlayShuffled(tracks)
	})
}

// likedPage lists the songs the listener likes, loaded a page at a time.
func (a *app) likedPage() {
	lib := a.library
	header := func() {
		p := a.pal
		ui.Row().Style(style.Gap(28), style.Align(style.End), style.Padding(0, 0, 26, 0)).Children(func() {
			ui.Box().Style(
				style.Width(heroCoverSize), style.Height(heroCoverSize), style.Radius(14), style.NoShrink(true),
				style.Align(style.Center), style.Justify(style.Center),
				style.BorderWidth(1), style.BorderColor(coverBorderTint),
				style.Shadow(style.BoxShadow{X: 0, Y: 10, Blur: 24, Color: p.cardShade}),
				style.TextColor(white),
				ui.GradientFill(ui.LinearGradient{Angle: 135, From: style.Hex("#fa2cd1"), To: style.Hex("#802be4")}),
			).Children(func() { ui.Icon(iconHeartFill).Style(style.Width(72), style.Height(72)) })
			ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Gap(6)).Children(func() {
				ui.Text(T("Playlist")).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(p.muted))
				ui.Text(a.builtinTitle("liked")).Style(style.FontSize(28), style.FontWeight(700), style.LetterSpacing(-0.5))
				if lib.likedPaged.loaded {
					ui.Text(i18n.Songs(len(lib.likedList))).Style(style.FontSize(13), style.FontFeatures("tnum"), style.TextColor(p.muted))
				}
				if len(lib.likedList) > 0 {
					ui.Row().Style(style.Gap(10), style.Margin(10, 0, 0, 0)).Children(func() { a.collectionPlayButtons(lib.likedList) })
				}
			})
		})
	}
	ui.Dynamic(func() {
		lib.likedRev.Get()
		if !lib.likedPaged.loaded {
			if lib.likedPaged.err != "" {
				a.centered(lib.likedPaged.err, func() { a.loadLikedPage(lib) })
				return
			}
			a.trackSkeleton(a.pageShimmer(), true, header)
			return
		}
		coverURL := ""
		if len(lib.likedList) > 0 {
			coverURL = lib.likedList[0].Album.ImageURL
		}
		a.collectionTrackRows(lib.likedList, true, a.builtinTitle("liked"), coverURL, header, func() {
			a.pageFoot(func() paged { lib.likedRev.Get(); return lib.likedPaged }, func() { a.loadLikedPage(lib) })
			if len(lib.likedList) == 0 {
				a.empty(T("Songs you like will show here"))
			}
		})
	})
}

// loadLikedPage loads the next page of the songs the listener likes.
func (a *app) loadLikedPage(lib *library) {
	if lib.likedPaged.loading {
		return
	}
	lib.likedPaged.loading, lib.likedPaged.err = true, ""
	bump(lib.likedRev)
	offset := len(lib.likedList)
	if offset == 0 {
		lib.likedAt = time.Now()
	}
	go func() {
		page, err := answered(lib.src.Liked(offset))
		a.post(func() {
			lib.likedPaged.loading = false
			if err != nil {
				lib.likedPaged.err = a.problem(lib, err, T("Couldn't load your liked songs"))
				bump(lib.likedRev)
				return
			}
			lib.likedList = append(lib.likedList, page.Tracks...)
			lib.likedPaged.loaded, lib.likedPaged.more = true, page.More && len(page.Tracks) > 0
			if lib.liked == nil {
				lib.liked = map[string]bool{}
			}
			for i := range page.Tracks {
				lib.liked[page.Tracks[i].ID] = true
			}
			bump(lib.likedRev)
		})
	}()
}

// freshenLiked asks for the first page of the liked songs anew, a while after
// it was: it takes the place of what's listed, which shows until it comes.
// Songs listed before and not now are asked about again as their hearts show.
func (a *app) freshenLiked(lib *library) {
	if lib.likedFresh || lib.likedPaged.loading || time.Since(lib.likedAt) <= listsFresh {
		return
	}
	lib.likedFresh, lib.likedAt = true, time.Now()
	was := lib.likedList
	who := lib.listener()
	go func() {
		page, err := answered(lib.src.Liked(0))
		a.post(func() {
			lib.likedFresh = false
			// Liked or not in the app meanwhile, or more of it loaded, or
			// forgotten: what's there is newer than what was asked for.
			if err != nil || !sameList(lib.likedList, was) || lib.likedPaged.loading || lib.listener() != who {
				return
			}
			lib.likedList = page.Tracks
			lib.likedPaged.more = page.More && len(page.Tracks) > 0
			if lib.liked == nil {
				lib.liked = map[string]bool{}
			}
			now := make(map[string]bool, len(page.Tracks))
			for i := range page.Tracks {
				now[page.Tracks[i].ID] = true
				lib.liked[page.Tracks[i].ID] = true
			}
			for i := range was {
				if !now[was[i].ID] {
					delete(lib.liked, was[i].ID)
				}
			}
			bump(lib.likedRev)
		})
	}()
}

type trackListItem struct {
	kind int // 0 header, 1 track, 2 footer
	idx  int
	id   string
}

// trackRows lists tracks under a header in the 78% paper column.
func (a *app) trackRows(tracks []music.Track, covers bool, header func(), footer ...func()) {
	a.trackRowsIn(tracks, covers, false, header, footer...)
}

// collectionTrackRows renders a collection detail page (album, playlist, liked) with a
// full-bleed blurred cover backdrop and an 84% (max 920pt) centered column.
func (a *app) collectionTrackRows(tracks []music.Track, covers bool, coverTitle, coverURL string, header func(), footer ...func()) {
	ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		a.collectionBackdrop(coverTitle, coverURL)
		a.trackRowsIn(tracks, covers, true, header, footer...)
	})
}

func (a *app) trackRowsIn(tracks []music.Track, covers, collection bool, header func(), footer ...func()) {
	// A song's menu can take it out of the playlist it is listed in.
	var pid string
	if r := a.route.Peek(); r.page == pagePlaylist {
		pid = r.id
	}
	top, bottom := a.insets()
	items := make([]trackListItem, 0, len(tracks)+1+len(footer))
	items = append(items, trackListItem{kind: 0})
	for i := range tracks {
		items = append(items, trackListItem{kind: 1, idx: i, id: tracks[i].ID})
	}
	for i := range footer {
		items = append(items, trackListItem{kind: 2, idx: i})
	}
	sz := ui.Current().Size()
	l := ui.List(items, func(it trackListItem) trackListItem { return it }, func(it trackListItem, _ ui.ListRow) {
		switch it.kind {
		case 0:
			ui.Column().Style(style.Padding(0, 12, 0, 12)).Children(header)
		case 1:
			a.trackRowStyled(tracks, it.idx, covers, pid, collection)
		case 2:
			footer[it.idx]()
		}
	}).Style(
		style.Grow(1),
		style.Dynamic(func() style.Attr {
			margin := paperMarginX(sz.Get().Width)
			if collection {
				margin = collectionMarginX(sz.Get().Width)
			}
			pad := max(float32(12), margin-12)
			return style.Padding(top+pageGap, pad, bottom+32, pad)
		}),
	)
	l.Key(a.route.Peek()).TrackScroll(a.pageScroll).ScrollbarInsets(style.Pad(top, 0, bottom, 0))
}

// sameTrack reports whether two tracks are one: IDs are their source's.
func sameTrack(x, y *music.Track) bool {
	return x != nil && y != nil && x.ID == y.ID && x.Source == y.Source
}

// trackRow is a row of the list tracks, its track i, which plays the list from
// there as it's clicked.
func (a *app) trackRow(tracks []music.Track, i int, covers bool, pid string) {
	a.trackRowStyled(tracks, i, covers, pid, false)
}

func (a *app) trackRowStyled(tracks []music.Track, i int, covers bool, pid string, collection bool) {
	sz := ui.Current().Size()
	p := a.pal
	tr := &tracks[i]
	lib := a.trackLib(tr)
	hovered := ui.NewSignal(false)
	playing := ui.NewMemo(func() bool {
		return sameTrack(a.ps.track.Get(), tr)
	})
	liked := ui.NewMemo(func() bool {
		lib.likedRev.Get()
		return a.isLiked(tr)
	})
	// An album's page has no column of the album its songs are on.
	isAlbumPage := a.route.Peek().page == pageAlbum
	wide := ui.NewMemo(func() bool {
		w := paperContentWidth(sz.Get().Width)
		if collection {
			w = collectionContentWidth(sz.Get().Width)
		}
		return !isAlbumPage && w > 700
	})
	activeBg := p.chip
	if collection {
		activeBg = collectionActiveRowBg
	}

	row := ui.ButtonBase().Key(tr.ID).Style(
		style.Height(54), style.Padding(0, 12, 0, 12), style.Gap(14), style.Radius(10), style.Align(style.Center),
		style.Background(func() style.Color {
			if playing.Get() {
				return activeBg
			}
			return style.Transparent
		}),
		style.Hover(style.Background(p.hover)),
		hoverColor100,
	).FocusRing(false).Label(tr.Name).ContextMenu(a.songItems(tr, pid))
	row.OnHover(func(in bool) { hovered.Set(in) })
	if tr.Unavailable {
		row.Style(style.Opacity(0.42))
	}
	a.wantLike(tr)
	a.queueLikes(ui.Current())
	row.Children(func() {
		ui.Box().Style(style.Width(26), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			ui.Dynamic(func() {
				switch {
				case playing.Get():
					a.nowPlayingBars()
				case hovered.Get() && !tr.Unavailable:
					ui.Icon(iconPlay).Style(style.Width(13), style.Height(13), style.TextColor(p.text))
				default:
					ui.Textf("%d", i+1).Style(style.FontSize(13), style.FontFeatures("tnum"), style.TextColor(p.faint))
				}
			})
		})
		if covers {
			a.cover(tr.Album.ImageURL, 96, 38, 6)
		}
		ui.Column().Style(style.Grow(3), style.Basis(0), style.MinWidth(0), style.Gap(3)).Children(func() {
			ui.Text(tr.Name).Style(
				style.FontSize(14),
				style.FontWeight(func() style.Weight {
					if playing.Get() {
						return 600
					}
					return 500
				}),
				style.SingleLine(true),
				style.TextColor(p.text),
			)
			a.artistLinksPeek(tr, p.muted, p.text).Style(style.FontSize(12.5), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
		})
		ui.Show(wide, func() {
			ui.RichText(func() {
				if tr.Album.ID == "" || !lib.can("album") {
					ui.Text(tr.Album.Name)
				} else {
					al := tr.Album
					srcID := lib.id
					a.linkAction(al.Name, p.muted, p.text, func() {
						a.openPeek(srcID, "album", al.ID, al.Name, al.ImageURL)
					})
				}
			}).Style(style.Grow(2), style.Basis(0), style.MinWidth(0), style.FontSize(12.5), style.TextColor(p.muted), style.SingleLine(true))
		})
		// A liked song's heart shows; the others' as the pointer is on them.
		ui.Box().Style(style.Width(32), style.Height(32), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			ui.Show(func() bool { return liked.Get() || hovered.Get() }, func() {
				a.likeButton(tr, 15, p.muted).Key("like")
			})
		})
		ui.Text(clock(tr.Length())).Style(style.FontSize(12.5), style.FontFeatures("tnum"), style.TextColor(p.faint), style.Width(44), style.TextAlign(style.End))
	})
	row.OnClick(func() {
		if !tr.Unavailable {
			a.pl.PlayTrack(tracks, i)
		}
	})
}

// nowPlayingBars dance in the row of the track playing in achromatic ink/white.
func (a *app) nowPlayingBars() {
	color := a.pal.text
	el := ui.Box().Style(style.Width(16), style.Height(14)).Draw(func(p *ui.Painter, r ui.Rect) {
		lv, live := a.pl.Levels()
		a.rowBars.step(p.Now(), lv, live)
		drawBars(p, r, &a.rowBars, 4, p.Theme().Resolve(color), 2.5)
		if live || a.rowBars.group(0, player.Bands) > 0.01 {
			p.AnimationFrameRate(24)
		}
	})
	ui.Effect(func() {
		a.ps.playing.Get()
		el.Repaint()
	})
}

// sized names a cover by the size it shows at: the cache keeps it no bigger.
func sized(url string, px int) string {
	if url == "" {
		return ""
	}
	return fmt.Sprintf("%s#%d", url, px)
}
