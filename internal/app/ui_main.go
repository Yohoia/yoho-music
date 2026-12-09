package app

import (
	"fmt"
	"runtime"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/i18n"
	"yoho-music/internal/local"
	"yoho-music/internal/music"
)

const (
	// mainTitleBarHeight is the height of the hidden title bar drag strip on the main window.
	mainTitleBarHeight = 36
	// categoryHeaderHeight is the height of the frosted navigation on Home.
	categoryHeaderHeight = 96
	// detailHeaderHeight reserves room for the window controls on detail pages.
	detailHeaderHeight = 52
	// detailHeaderBarHeight is the height of the detail window's drag strip.
	detailHeaderBarHeight = 48
	// detailCloseInset is the equal top and right inset of the top-right detail close button,
	// placing its center on the 45-degree diagonal of the top-right window corner.
	detailCloseInset = 12
	// collectionTopPad is the top padding of collection detail pages (album, playlist, liked, show)
	// so the hero cover sits tightly near the top while clearing traffic lights and the top-right close button.
	collectionTopPad = 32
	// detailCloseSize is the diameter of the circular detail close button.
	detailCloseSize = 30
	// playerBarHeight is the height of the player bar along the foot of the pages.
	playerBarHeight = 84
	// pageGap is the room between the floating header and page content.
	pageGap = 12
	// topBarHeight and topEdgePad are retained for Now Playing and the independent Settings window.
	topBarHeight  = 40
	topEdgePad    = 6
	buttonsHeight = topBarHeight + topEdgePad
)

var (
	headerBlurMask = &ui.LinearGradient{
		Angle: 180,
		From:  s.RGB(0, 0, 0),
		To:    s.Transparent,
		Start: 0.68,
		End:   1.0,
	}
	headerFadeGradient = ui.LinearGradient{
		Angle: 180,
		Stops: []ui.GradientStop{
			{Color: s.LightDark(s.RGBA(255, 255, 255, 0.88), s.RGBA(21, 21, 23, 0.88)), At: 0},
			{Color: s.LightDark(s.RGBA(255, 255, 255, 0.74), s.RGBA(21, 21, 23, 0.74)), At: 0.66},
			{Color: s.LightDark(s.RGBA(255, 255, 255, 0), s.RGBA(21, 21, 23, 0)), At: 1},
		},
	}
	headerBtnTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond}, Colors: true, Pose: true})
)

func wordmarkFont() string {
	if runtime.GOOS == "darwin" {
		return "Snell Roundhand"
	}
	return "Georgia"
}

func sourceMenuName(lib *library) string {
	if lib == nil {
		return "Yoho Music"
	}
	if lib.id == local.ID {
		return "Yoho Music"
	}
	return lib.name()
}

// englishSourceNamer is implemented by plugins that can report their
// untranslated English name regardless of the active UI locale.
type englishSourceNamer interface {
	EnglishName() string
}

var knownEnglishSources = map[string]string{
	"netease":             "NetEase Cloud Music",
	"yoho-netease":        "NetEase Cloud Music",
	"netease-cloud-music": "NetEase Cloud Music",
	"ncm":                 "NetEase Cloud Music",
	"qq":                  "QQ Music",
	"qqmusic":             "QQ Music",
	"qq-music":            "QQ Music",
	"yoho-qq":             "QQ Music",
	"kugou":               "KuGou Music",
	"yoho-kugou":          "KuGou Music",
	"kuwo":                "KuWo Music",
	"yoho-kuwo":           "KuWo Music",
	"bilibili":            "Bilibili",
	"bili":                "Bilibili",
	"yoho-bilibili":       "Bilibili",
	"migu":                "Migu Music",
	"yoho-migu":           "Migu Music",
	"apple":               "Apple Music",
	"apple-music":         "Apple Music",
	"yoho-apple":          "Apple Music",
	"spotify":             "Spotify",
	"yoho-spotify":        "Spotify",
	"youtube":             "YouTube Music",
	"youtube-music":       "YouTube Music",
	"ytmusic":             "YouTube Music",
	"yoho-youtube":        "YouTube Music",
	"tidal":               "TIDAL",
	"yoho-tidal":          "TIDAL",
	"qobuz":               "Qobuz",
	"yoho-qobuz":          "Qobuz",
	"soundcloud":          "SoundCloud",
	"yoho-soundcloud":     "SoundCloud",
	"navidrome":           "Navidrome",
	"yoho-navidrome":      "Navidrome",
	"subsonic":            "Subsonic",
	"yoho-subsonic":       "Subsonic",
	"jellyfin":            "Jellyfin",
	"yoho-jellyfin":       "Jellyfin",
	"plex":                "Plex",
	"yoho-plex":           "Plex",
	"douban":              "Douban FM",
	"xiami":               "Xiami Music",
}

func isLatinSourceName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if r > unicode.MaxASCII && !unicode.Is(unicode.Latin, r) && !unicode.IsPunct(r) && !unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

func humanizeSourceID(id string) string {
	s := strings.TrimSpace(id)
	s = strings.TrimPrefix(s, "yoho-")
	s = strings.TrimPrefix(s, "plugin-")
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '-' || r == '_' || r == '.' || unicode.IsSpace(r)
	})
	for i, part := range parts {
		if part == "" {
			continue
		}
		runes := []rune(part)
		runes[0] = unicode.ToUpper(runes[0])
		parts[i] = string(runes)
	}
	return strings.Join(parts, " ")
}

// headerSourceName returns an English source name for the top-left masthead
// subtitle so the brand header stays cleanly English in every UI locale.
func headerSourceName(lib *library) string {
	if lib == nil {
		return ""
	}
	if lib.id == local.ID {
		return "Local Music"
	}
	raw := ""
	if en, ok := lib.src.(englishSourceNamer); ok {
		raw = strings.TrimSpace(en.EnglishName())
	}
	if raw == "" {
		raw = strings.TrimSpace(lib.src.Info().Name)
	}
	if mapped, ok := knownEnglishSources[strings.ToLower(lib.id)]; ok {
		return mapped
	}
	if alias := i18n.EnglishSourceAlias(raw); alias != "" {
		return alias
	}
	if isLatinSourceName(raw) {
		return raw
	}
	if humanized := humanizeSourceID(lib.id); humanized != "" {
		return humanized
	}
	return raw
}

func (a *app) headerSourceSubtitle(lib *library) string {
	name := headerSourceName(lib)
	if name == "" {
		return ""
	}
	if lib != nil && lib.id == local.ID && a.local != nil {
		if count := a.local.TrackCount(); count > 0 {
			unit := "songs"
			if count == 1 {
				unit = "song"
			}
			return fmt.Sprintf("%s · %d %s", name, count, unit)
		}
	}
	return name
}

func (a *app) view() {
	c := ui.Current()
	c.SetThemes(appThemes())
	a.pal = appPalette
	p := a.pal

	a.shortcuts()
	a.watchPlaybackClock()

	// Back to the front, after the listener may have changed their
	// playlists elsewhere.
	active := c.WindowActive()
	ui.Watch(active.Get, func(on, _ bool) {
		if on && a.wasBehind {
			a.freshen()
		}
		a.wasBehind = !on
	})

	ui.Watch(func() bool {
		extra := float32(32)
		switch a.route.Get().page {
		case pageHome, pagePlaylists, pageShows, pageStations, pagePlugins:
			extra = 48
		}
		return a.pageScroll.MaxY()-a.pageScroll.Y() > extra+0.5
	}, func(under, _ bool) {
		a.underBottom.Set(under)
	})

	// Show toasts when they change.
	ui.Watch(a.toast.Get, func(msg, _ string) {
		if msg != "" {
			c.Toast(msg)
		}
	})

	// Keep the window buttons light over Now Playing's dark backdrop, and
	// wake the Playbar as Now Playing closes so its flying cover lands cleanly.
	npOpen := ui.NewMemo(func() bool {
		return a.nowPlaying.Get() && a.ps.track.Get() != nil
	})
	ui.Watch(npOpen.Get, func(open, was bool) {
		a.syncNPButtons(open)
		if was && !open && a.settings.GrowFromCover && a.ps.track.Peek() != nil {
			a.playbarSnap = true
			a.playbarVisible.Set(true)
		}
	})

	// Keep the notch and other windows in step with playback.
	ui.Watch(func() int { return a.ps.rev.Get() }, func(_, _ int) {
		a.syncWindows()
	})

	root := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(p.sidebar))
	// Space plays and pauses wherever the focus is, as in Music, except while
	// typing in Spotlight search.
	root.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods == 0 && ev.Key == ui.KeySpace && !a.searchOpen.Peek() {
			a.pl.TogglePlay()
			return true
		}
		return false
	})
	ui.Show(func() bool { return !a.searchOpen.Get() }, func() {
		ui.Shortcut(0, ui.KeySpace, a.pl.TogglePlay)
	})

	npCovered := ui.NewMemo(func() bool {
		return npOpen.Get() && a.npT.Get() >= 1 && a.npShift.Get() == 0 && !a.npHeld.Get()
	})
	peekOpen := ui.NewMemo(func() bool { return a.peek.Get().open })

	root.Children(func() {
		ui.Show(func() bool { return !npCovered.Get() }, func() {
			// Keyed so opening/closing popovers keeps page state and bottom edge transitions.
			// Pushes back with a 280ms EaseOut depth effect while the Peek drawer is open.
			ui.Box().Key("main").Style(
				s.Width(s.Fill), s.Height(s.Fill), s.Background(p.bg),
				s.Dynamic(func() s.Attr {
					if peekOpen.Get() {
						return s.Of(
							s.Radius(16),
							s.Opacity(0.72),
							s.Pose(s.Transform{Scale: 0.965, X: -18}),
							s.Overflow(s.Clip),
						)
					}
					return s.Of(
						s.Radius(0),
						s.Opacity(1),
						s.Pose(s.Transform{Scale: 1, X: 0}),
					)
				}),
				peekStageAnim,
			).AccessHidden(peekOpen).Children(func() {
				a.content()
				a.floatingHeader()
				a.playerBar(npCovered)
			})
		})
		a.peekOverlay()
		a.nowPlayingLayer(npOpen)
	})
	a.spotlightDialog()
	a.signInDialog(a.pal)
	a.pluginDetailDialog(a.pal)
	a.installDialog(a.pal)
	a.playlistNameDialog()
	a.deletePlaylistDialog()
	// Flush any likes queued during initial mount immediately.
	a.likesQueued = false
	a.askLikes()
}

// watchPlaybackClock ticks a.ps.pos at each second boundary while playing.
func (a *app) watchPlaybackClock() {
	c := ui.Current()
	ui.Watch(func() bool {
		return a.ps.playing.Get() && a.ps.ready.Get()
	}, func(live, _ bool) {
		if !live {
			return
		}
		var cancel func()
		var schedule func()
		schedule = func() {
			pos := a.pl.Position()
			a.ps.pos.Set(pos)
			if !a.pl.Playing() || !a.pl.Ready() {
				return
			}
			d := time.Second - pos%time.Second + 10*time.Millisecond
			cancel = c.After(d, schedule)
		}
		pos := a.pl.Position()
		cancel = c.After(time.Second-pos%time.Second+10*time.Millisecond, schedule)
		ui.OnCleanup(func() {
			if cancel != nil {
				cancel()
			}
		})
	})
}

func (a *app) openSpotlight() {
	if a.library == nil || !a.library.can("search") {
		return
	}
	a.nowPlaying.Set(false)
	a.closePeek()
	a.accountOpen.Set(false)
	a.searchOpen.Set(true)
	ui.Flush()
}

func (a *app) shortcuts() {
	// The side buttons of a mouse, keyboard back/forward, and Music shortcuts.
	ui.Shortcut(0, ui.KeyBack, a.back)
	ui.Shortcut(0, ui.KeyForward, a.goForward)
	ui.Shortcut(ui.Cmd, ui.KeyBracketLeft, a.back)
	ui.Shortcut(ui.Cmd, ui.KeyBracketRight, a.goForward)
	ui.Shortcut(ui.Alt, ui.KeyLeft, a.back)
	ui.Shortcut(ui.Alt, ui.KeyRight, a.goForward)
	ui.Shortcut(ui.Cmd, ui.KeyK, a.openSpotlight)
	ui.Shortcut(ui.Cmd, ui.KeyF, a.openSpotlight)
	ui.Show(func() bool { return !a.searchOpen.Get() }, func() {
		ui.Shortcut(0, ui.KeySlash, a.openSpotlight)
	})
	ui.Show(func() bool { return a.peek.Get().open }, func() {
		ui.Shortcut(0, ui.KeyEscape, a.closePeek)
	})
	ui.Show(func() bool {
		return a.route.Get().page != pageHome && !a.hasOverlayOpen()
	}, func() {
		ui.Shortcut(0, ui.KeyEscape, a.detailBack)
	})
	ui.Show(func() bool {
		return a.route.Get().page == pagePlaylists && !a.hasOverlayOpen()
	}, func() {
		ui.Shortcut(0, ui.KeyLeft, func() { a.stepPlaylistsCarousel(-1) })
		ui.Shortcut(0, ui.KeyRight, func() { a.stepPlaylistsCarousel(1) })
	})
	ui.Show(a.nowPlaying, func() {
		ui.Shortcut(0, ui.KeyEscape, func() { a.nowPlaying.Set(false) })
		// ⌘ and a number choose Now Playing's tab of that place.
		ui.Dynamic(func() {
			if a.ps.track.Get() == nil {
				return
			}
			a.settingsRev.Get()
			a.captions.rev.Get()
			for i, t := range a.npTabs() {
				pane := t.pane
				ui.Shortcut(ui.Cmd, ui.Key1+ui.Key(i), func() { a.choosePane(pane) })
			}
		})
	})
}

// open opens a page, remembering the one before for the back button, and
// closes Now Playing over it, though it is the page open. A page of another
// source makes that source the active one.
func (a *app) open(r route) {
	a.nowPlaying.Set(false)
	a.closePeek()
	cur := a.route.Peek()
	if r.src == "" {
		r.src = cur.src
	}
	if r == cur {
		return
	}
	a.history, a.forward = append(a.history, cur), nil
	a.show(r)
}

// show shows the page of r.
func (a *app) show(r route) {
	if r.src == "" {
		r.src = a.route.Peek().src
	}
	a.installer.marked = "" // a plugin just installed is marked until the listener leaves
	bump(a.installer.rev)
	lib := a.libOf(r.src)
	if lib == nil {
		// Its source went away since: the active one's Home instead.
		r = route{page: pageHome, src: a.library.id}
		lib = a.library
	}
	a.activate(lib)
	a.route.Set(r)
	if r.page == pageSearch {
		a.query.Set(r.query)
		a.searched = r
		bump(lib.pageRev)
	}
	a.load(r)
}

// load loads what the page of r shows, unless it has.
func (a *app) load(r route) {
	lib := a.libOf(r.src)
	if lib == nil {
		return
	}
	switch r.page {
	case pageHome:
		a.freshenHome()
	case pagePlaylists:
		if a.playlistsTab.Peek() == 0 && len(lib.mine) == 0 && len(lib.saved) > 0 {
			a.playlistsTab.Set(1)
		}
		if !lib.mineAt.IsZero() && time.Since(lib.mineAt) > listsFresh {
			a.loadMine(lib)
		}
	case pagePlaylist:
		a.loadPlaylist(lib, r.id, false)
	case pageSearch:
		a.loadSearch(r, false)
	case pageArtist:
		a.loadArtist(lib, r.id)
	case pageAlbum:
		a.loadAlbum(lib, r.id)
	case pageShow:
		a.loadShow(lib, r.id)
	case pageShows:
		a.loadSubscribed(lib)
	case pageStations:
		a.loadStations(lib)
	case pageLiked:
		if !lib.likedPaged.loaded {
			a.loadLikedPage(lib)
		} else {
			a.freshenLiked(lib)
		}
	case pageSavedAlbums:
		if !lib.savedAlbumsPaged.loaded {
			a.loadSavedAlbums(lib)
		}
	case pageBrowse:
		a.loadBrowse(lib, r.id, false)
	case pageSection:
		if r.id != "" {
			a.loadBrowse(lib, r.id, false)
		}
	case pagePlugins:
		if r.id == communityTab {
			a.loadCommunity()
		}
	}
}

// back goes to the page before, as the back button of a mouse does, or
// closes Now Playing, which covers the pages.
func (a *app) back() {
	if a.nowPlaying.Peek() {
		a.nowPlaying.Set(false)
		return
	}
	if a.peek.Peek().open {
		a.popPeek()
		return
	}
	if len(a.history) == 0 {
		return
	}
	a.forward = append(a.forward, a.route.Peek())
	r := a.history[len(a.history)-1]
	a.history = a.history[:len(a.history)-1]
	a.show(r)
}

// detailBack goes back in history, or returns to Home when a detail page was opened directly.
func (a *app) detailBack() {
	if len(a.history) > 0 {
		a.back()
		return
	}
	a.open(route{page: pageHome, src: a.library.id})
}

// hasOverlayOpen reports reactively whether any modal, popover, drawer, or Now Playing overlay is open.
func (a *app) hasOverlayOpen() bool {
	open := func(sig *ui.Signal[bool]) bool { return sig != nil && sig.Get() }
	return open(a.nowPlaying) ||
		a.peek.Get().open ||
		open(a.searchOpen) ||
		open(a.accountOpen) ||
		open(a.volumeOpen) ||
		open(a.signIn.open) ||
		open(a.pluginDetail.open) ||
		open(a.installer.open) ||
		open(a.naming.open) ||
		open(a.deleting.open)
}

// detailClose dismisses the current detail page (or nested detail stack) back
// to the most recent category page in history, or Home if opened directly.
func (a *app) detailClose() {
	if len(a.history) == 0 {
		a.open(route{page: pageHome, src: a.library.id})
		return
	}
	for i := len(a.history) - 1; i >= 0; i-- {
		r := a.history[i]
		lib := a.libOf(r.src)
		if lib == nil {
			lib = a.library
		}
		if a.isCategoryRoute(r, lib) {
			if i == len(a.history)-1 {
				a.back()
				return
			}
			a.forward = append(a.forward, a.route.Peek())
			a.history = a.history[:i]
			a.show(r)
			return
		}
	}
	a.open(route{page: pageHome, src: a.library.id})
}

// goForward goes to the page back left, as the forward button of a mouse
// does.
func (a *app) goForward() {
	if len(a.forward) == 0 {
		return
	}
	a.history = append(a.history, a.route.Peek())
	r := a.forward[len(a.forward)-1]
	a.forward = a.forward[:len(a.forward)-1]
	a.nowPlaying.Set(false)
	a.show(r)
}

// clearSearch empties the search query and returns Home if on search results.
func (a *app) clearSearch() {
	a.searched = route{}
	a.query.Set("")
	bump(a.library.pageRev)
	a.dismissSuggestions()
	a.cancelQuickSearch()
	if a.route.Peek().page == pageSearch && !a.nowPlaying.Peek() {
		a.open(route{page: pageHome})
	}
}

// isCategoryRoute reports whether r is one of the active source's top-bar category pages.
func (a *app) isCategoryRoute(r route, lib *library) bool {
	if r.page == pageHome {
		return true
	}
	if lib == nil {
		return false
	}
	for _, item := range a.navItemsOf(lib) {
		if item.route.page == r.page && (r.page != pageBrowse || item.route.id == r.id) {
			return true
		}
	}
	return false
}

// stepPlaylistsCarousel advances or rewinds the active Playlists tab's carousel.
func (a *app) stepPlaylistsCarousel(delta int) {
	lib := a.library
	if lib == nil {
		return
	}
	if a.playlistsTab.Peek() == 1 {
		if len(lib.saved) >= 3 {
			a.savedCarouselAt.Set(a.savedCarouselAt.Peek() + delta)
		}
		return
	}
	if len(lib.mine) >= 3 {
		a.mineCarouselAt.Set(a.mineCarouselAt.Peek() + delta)
	}
}

// insets returns the room the floating header and player bar take at a page's
// top and bottom: pages pad their content by it and scroll under the bars.
func (a *app) insets() (top, bottom float32) {
	if a.route.Peek().page == pageHome {
		return 88, playerBarHeight
	}
	return detailHeaderHeight, playerBarHeight
}

// topBar returns the height of the strip along the top of Now Playing and the
// independent Settings window.
func topBar() float32 {
	c := ui.Current()
	if runtime.GOOS != "darwin" {
		return buttonsHeight
	}
	return max(c.TitleBar().Peek().Height, topBarHeight)
}

// edgeShown returns an animated opacity for a scroll edge: fully while
// content is under its bar or the pointer is over it, and none at rest.
func edgeShown(under func() bool) *ui.Animated {
	return ui.AnimateTo(func() float32 {
		if under() {
			return 1
		}
		return 0
	}, ui.Animation{Duration: 180 * time.Millisecond})
}

// headerBackdrop fades Home's navigation into the scrolling content.
func headerBackdrop() {
	ui.Box().Key("header-backdrop").Style(
		s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0),
		s.Height(categoryHeaderHeight),
	).PassThrough(true).Children(func() {
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
		).PassThrough(true).Material(glass.Blur{
			Radius: 20,
			Mask:   headerBlurMask,
		})
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
			ui.GradientFill(headerFadeGradient),
		).PassThrough(true)
	})
}

func (a *app) floatingHeader() {
	ui.Box().Key("floating-header").Style(
		s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0),
	).PassThrough(true).Children(func() {
		ui.DynamicOn(func() bool { return a.route.Get().page == pageHome }, func(home bool) {
			if home {
				headerBackdrop()
				a.categoryHeader()
				return
			}
			a.detailWindowControls()
		})
	})
}

func (a *app) categoryHeader() {
	c := ui.Current()
	tb := c.TitleBar()
	// Top window-drag strip clearing traffic lights on macOS and caption buttons elsewhere.
	ui.Box().Key("title-drag").Style(
		s.Width(s.Fill),
		s.Height(func() float32 {
			if runtime.GOOS != "darwin" {
				return max(float32(32), tb.Get().Height)
			}
			return 32
		}),
	).DragWindow()
	a.subNavBar()
}

func (a *app) subNavBar() {
	p := a.pal
	paperWrap(func() {
		ui.Row().Key("sub-nav-bar").Style(
			s.Width(s.Fill),
			s.Align(s.Center),
			s.Gap(12),
			s.Padding(2, 0, 8, 0),
		).Children(func() {
			// Left: script Wordmark + English source subtitle.
			ui.Row().Style(s.Align(s.Baseline), s.Gap(10), s.Shrink(1), s.MinWidth(0)).Children(func() {
				ui.Text("Yoho Music").Style(
					s.Font(wordmarkFont()),
					s.FontSize(24),
					s.FontWeight(400),
					s.LetterSpacing(-0.3),
					s.TextColor(p.text),
					s.SingleLine(true),
				)
				ui.Dynamic(func() {
					a.localRev.Get()
					a.settingsRev.Get()
					lib := a.libSig.Get()
					sub := a.headerSourceSubtitle(lib)
					if sub == "" {
						return
					}
					ui.Text(sub).Style(s.FontSize(12), s.FontWeight(400), s.TextColor(p.muted), s.SingleLine(true))
				})
			})

			ui.Box().Style(s.Grow(1))

			// Right: circular 30pt icon tabs + divider + Search, Plugins, Settings, Avatar.
			ui.Row().Style(s.Align(s.Center), s.Gap(2), s.NoShrink(true)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
					ui.Dynamic(func() {
						a.libsRev.Get()
						a.settingsRev.Get()
						lib := a.libSig.Get()
						if lib == nil {
							return
						}
						lib.homeRev.Get()
						for _, item := range a.navItemsOf(lib) {
							a.subNavIconButton(item)
						}
					})
				})

				ui.Box().Style(s.Width(1), s.Height(14), s.Background(p.line), s.Margin(0, 6))

				ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
					ui.Show(func() bool {
						a.libsRev.Get()
						lib := a.libSig.Get()
						return lib != nil && lib.can("search")
					}, func() {
						a.headerActionButton(iconSearch, T("Search"), "search-trigger", a.searchOpen.Get, a.openSpotlight)
					})
					a.headerActionButton(iconStore, T("Plugins"), "nav-plugins", func() bool {
						return a.route.Get().page == pagePlugins
					}, func() {
						a.open(route{page: pagePlugins})
					})
					a.headerActionButton(iconSettings, T("Settings"), "settings-trigger", nil, a.openSettings)
					a.accountAvatarButton()
				})
			})
		})
	})
}

func (a *app) subNavIconButton(item navItem) {
	p := a.pal
	selected := ui.NewMemo(func() bool {
		cur := a.route.Get()
		return cur.page == item.route.page && !a.nowPlaying.Get() && (item.route.page != pageBrowse || cur.id == item.route.id)
	})
	b := ui.ButtonBase().Key(item.label).Style(
		s.Width(30), s.Height(30), s.Radius(15),
		s.Align(s.Center), s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			if selected.Get() {
				return s.Of(s.Background(p.button), s.Hover(s.Background(p.button)))
			}
			return s.Of(s.Background(s.Transparent), s.Hover(s.Background(p.hover)))
		}),
		iconButtonFeedback(headerBtnTransition, 0.94),
	).FocusRing(false).Label(item.label).Tooltip(item.label)
	b.Children(func() {
		buttonGlyph(b, item.icon, 14,
			s.TextColor(func() s.Color {
				if selected.Get() {
					return p.onButton
				}
				return p.muted
			}),
		)
	})
	b.OnClick(func() {
		a.open(item.route)
	})
}

func (a *app) headerActionButton(icon *ui.SVG, label, key string, active func() bool, action func()) ui.Element {
	p := a.pal
	isActive := func() bool {
		return active != nil && active()
	}
	b := ui.ButtonBase().Key(key).Style(
		s.Width(32), s.Height(32), s.Radius(16),
		s.Align(s.Center), s.Justify(s.Center),
		s.Background(func() s.Color {
			if isActive() {
				return p.press
			}
			return s.Transparent
		}),
		s.Hover(s.Background(p.hover)),
		iconButtonFeedback(headerBtnTransition, 0.94),
	).FocusRing(false).Label(label).Tooltip(label)
	b.Children(func() {
		buttonGlyph(b, icon, 15,
			s.TextColor(func() s.Color {
				if isActive() {
					return p.text
				}
				return p.muted
			}),
		)
	})
	b.OnClick(action)
	return b
}

func isCollectionRoute(p pageKind) bool {
	switch p {
	case pageAlbum, pagePlaylist, pageShow, pageLiked:
		return true
	}
	return false
}

func (a *app) detailCloseButton(isCollection func() bool) {
	p := a.pal
	b := ui.ButtonBase().Key("detail-close").Style(
		s.Width(detailCloseSize), s.Height(detailCloseSize), s.Radius(detailCloseSize/2),
		s.Align(s.Center), s.Justify(s.Center),
		s.BorderWidth(1),
		s.Dynamic(func() s.Attr {
			if isCollection() {
				return s.Of(
					s.Background(collectionBackBg),
					s.BorderColor(collectionBackBorder),
					s.Hover(s.Background(collectionBackHover)),
				)
			}
			return s.Of(
				s.Background(p.sidebar),
				s.BorderColor(p.barLine),
				s.Hover(s.Background(p.hover)),
			)
		}),
		iconButtonFeedback(headerBtnTransition, 0.94),
	).FocusRing(false).Label(T("Close")).Tooltip(T("Close"))
	b.Children(func() {
		buttonGlyph(b, iconX, 14, s.TextColor(func() s.Color {
			if isCollection() {
				return collectionBackInk
			}
			return p.muted
		}))
	})
	b.OnClick(a.detailClose)
}

func (a *app) detailWindowControls() {
	tb := ui.Current().TitleBar()
	ui.Row().Key("detail-window-controls").Style(
		s.Width(s.Fill), s.Align(s.Start),
		s.Height(func() float32 {
			if runtime.GOOS != "darwin" {
				return max(float32(detailHeaderBarHeight), tb.Get().Height)
			}
			return detailHeaderBarHeight
		}),
		s.Dynamic(func() s.Attr {
			rightPad := float32(detailCloseInset)
			if runtime.GOOS != "darwin" && tb.Get().Right > 0 {
				rightPad = max(rightPad, tb.Get().Right+12)
			}
			return s.Padding(detailCloseInset, rightPad, 0, detailCloseInset)
		}),
	).DragWindow().Children(func() {
		ui.Box().Style(s.Grow(1))
		a.detailCloseButton(func() bool { return isCollectionRoute(a.route.Get().page) })
	})
}

func (a *app) content() {
	ui.DynamicOn(a.route.Get, func(r route) {
		// A new page starts at its top.
		if a.scrolled != r {
			a.pageScroll.ScrollTo(0, 0)
			a.scrolled = r
		}
		switch r.page {
		case pageHome:
			a.homePage()
		case pagePlaylists:
			a.playlistsPage()
		case pagePlaylist:
			a.playlistPage()
		case pageSearch:
			a.searchPage()
		case pageStations:
			a.stationsPage()
		case pageArtist:
			a.artistPage()
		case pageAlbum:
			a.albumPage()
		case pageShow:
			a.showPage()
		case pageShows:
			a.showsPage()
		case pageLiked:
			a.likedPage()
		case pageSavedAlbums:
			a.savedAlbumsPage()
		case pageBrowse:
			a.browsePage()
		case pageSection:
			a.sectionPage()
		case pagePlugins:
			a.pluginsPage()
		}
	})
}

// playlistsPage displays the listener's created and saved playlists as a full-stage
// forward-perspective gallery, with a centered capsule tab bar ("Mine" / "Saved")
// positioned cleanly below the traffic-lights / close-button baseline.
func (a *app) playlistsPage() {
	p := a.pal
	lib := a.library
	type playlistsKey struct {
		lib          *library
		mineRev      int
		tab          int
		hasMineMenu  bool
		hasSavedMenu bool
	}
	pk := ui.NewMemo(func() playlistsKey {
		a.libsRev.Get()
		return playlistsKey{
			lib:          lib,
			mineRev:      lib.mineRev.Get(),
			tab:          a.playlistsTab.Get(),
			hasMineMenu:  lib.can("renamePlaylist") || lib.can("deletePlaylist"),
			hasSavedMenu: lib.can("savePlaylist"),
		}
	})
	canCreate := ui.NewMemo(func() bool {
		a.libsRev.Get()
		l := a.libSig.Get()
		return l != nil && l.can("createPlaylist")
	})

	ui.Column().Key("playlists-stage").Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(detailHeaderHeight, 0, playerBarHeight, 0),
		s.Align(s.Center),
		s.Overflow(s.Clip),
	).Children(func() {
		// Capsule tab bar ("Mine" | "Saved") sitting cleanly below the top-left
		// traffic lights and top-right Close button baseline (y = 42pt -> y = 52pt).
		ui.Row().Key("playlists-tabs").Style(
			s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.NoShrink(true),
		).Children(func() {
			ui.Show(canCreate, func() {
				// Mirror spacer on the left so the capsule stays dead-center in the window.
				ui.Box().Style(s.Width(32), s.Height(32))
			})
			segmented(a.playlistsTab, nil, T("Mine"), TC("Saved", "playlists"))
			ui.Show(canCreate, func() {
				addBtn := ui.ButtonBase().Key("new-playlist").Style(
					s.Width(32), s.Height(32), s.Radius(16),
					s.Align(s.Center), s.Justify(s.Center),
					s.Background(p.sidebar),
					s.Hover(s.Background(p.hover)),
					iconButtonFeedback(headerBtnTransition, 0.94),
				).FocusRing(false).Label(T("New Playlist")).Tooltip(T("New Playlist"))
				addBtn.Children(func() {
					buttonGlyph(addBtn, iconPlus, 14, s.TextColor(p.muted))
				})
				addBtn.OnClick(func() { a.newPlaylist(nil) })
			})
		})

		ui.Box().Style(
			s.Width(s.Fill), s.Grow(1), s.MinHeight(0),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			ui.DynamicOn(pk.Get, func(k playlistsKey) {
				var (
					sectionKey string
					list       []music.Playlist
					activeIdx  *ui.Signal[int]
					makeExtra  func(music.Playlist) func(*ui.Menu)
				)
				if k.tab == 1 {
					sectionKey = "saved"
					list = lib.saved
					activeIdx = a.savedCarouselAt
					makeExtra = func(pl music.Playlist) func(*ui.Menu) {
						if k.hasSavedMenu {
							plCopy := pl
							return func(m *ui.Menu) {
								m.Item(T("Remove from Saved")).OnClick(func() {
									a.toggleSaved(plCopy)
								})
							}
						}
						return nil
					}
				} else {
					sectionKey = "mine"
					list = lib.mine
					activeIdx = a.mineCarouselAt
					makeExtra = func(pl music.Playlist) func(*ui.Menu) {
						if !pl.Fixed && k.hasMineMenu {
							plCopy := pl
							return func(m *ui.Menu) { a.playlistMenu(m, &plCopy) }
						}
						return nil
					}
				}

				if len(list) == 0 {
					a.empty(T("Nothing here yet"))
					return
				}

				items := make([]playlistCarouselItem, len(list))
				for i := range list {
					pl := list[i]
					items[i] = playlistCarouselItem{
						pl:           pl,
						coverActions: a.playlistActions(lib, pl.ID, makeExtra(pl)),
					}
				}

				if len(items) >= 3 {
					a.playlistCarousel(sectionKey, items, activeIdx)
					return
				}
				a.playlistCompactGallery(sectionKey, items)
			})
		})
	})
}

// centered shows a message, with a retry button if retry is set: what a
// page shows in place of what failed to load. Where the source wants the
// listener to sign in or set it up, it offers that.
func (a *app) centered(err string, retry func()) {
	top, bottom := a.insets()
	ui.Column().Style(s.Grow(1), s.Padding(top, 0, bottom, 0), s.Align(s.Center), s.Justify(s.Center), s.Gap(12)).Children(func() {
		ui.Text(err).Style(s.TextColor(a.pal.muted), s.FontSize(13), s.TextAlign(s.Center), s.MaxWidth(520))
		ui.Row().Style(s.Gap(10)).Children(func() {
			a.remedy()
			if retry != nil {
				ui.Button(T("Retry")).Key("retry").OnClick(func() {
					retry()
				})
			}
		})
	})
}

// remedy is a button that takes the listener where the source's error can be
// fixed, if it said one.
func (a *app) remedy() {
	lib := a.library
	ui.Dynamic(func() {
		lib.accountRev.Get()
		switch {
		case lib.needsSignIn && lib.signedOut():
			ui.PrimaryButton(T("Sign In")).Key("sign-in").OnClick(func() {
				a.promptSignIn(lib)
			})
		case lib.needsSetup:
			ui.PrimaryButton(T("Open Plugins")).Key("setup").OnClick(func() {
				a.openPlugins()
				a.openPluginDetail(lib)
			})
		}
	})
}

// Loading what the pages show.

// homeFresh is how long what Home shows stays good. A plugin's picks may change
// by the hour; the app may stay open overnight.
const homeFresh = time.Hour

// loadHome loads what the Home of a source shows: its own page if it makes one
// up, else what it played lately.
func (a *app) loadHome(lib *library) {
	lib.homeLoading, lib.homeErr = true, ""
	bump(lib.homeRev)
	at := time.Now()
	go func() {
		var home *music.Browse
		var recent []music.Track
		var homeErr, recentErr error
		if lib.can("home") {
			home, homeErr = lib.src.Home()
		}
		if home == nil || len(home.Sections) == 0 {
			home = nil
			if lib.can("recent") {
				recent, recentErr = lib.src.Recent()
			}
		}
		a.post(func() {
			lib.homeLoading = false
			lib.home, lib.recent = home, recent
			lib.homeAt = at
			switch {
			case homeErr != nil:
				lib.homeErr = a.problem(lib, homeErr, T("Couldn't load this page"))
			case recentErr != nil:
				lib.homeErr = a.problem(lib, recentErr, T("Couldn't load this page"))
			}
			bump(lib.homeRev)
		})
	}()
}

// freshenHome loads the home page again a while after it last did.
func (a *app) freshenHome() {
	lib := a.library
	if !lib.homeLoading && !lib.homeAt.IsZero() && time.Since(lib.homeAt) > homeFresh {
		a.loadHome(lib)
	}
}

// listsFresh is how long the listener's playlists and liked songs, as last
// loaded, are taken to be what the source has.
const listsFresh = 30 * time.Second

// loadPlaylist loads a playlist's page, and plays it once it has, if thenPlay.
// Loaded a while ago, it shows as it was while it's asked for anew.
func (a *app) loadPlaylist(lib *library, id string, thenPlay bool) {
	if pl := lib.playlists[id]; pl != nil {
		if thenPlay {
			a.pl.PlayQueue(pl.Tracks, firstPlayable(pl.Tracks))
		}
		if !lib.freshPl[id] && time.Since(lib.plAt[id]) > listsFresh {
			a.freshenPlaylist(lib, id)
		}
		return
	}
	if lib.loadingPl[id] {
		return
	}
	lib.loadingPl[id] = true
	delete(lib.plErr, id)
	bump(lib.plRev)
	at := time.Now()
	go func() {
		pl, err := answered(lib.src.Playlist(id))
		a.post(func() {
			delete(lib.loadingPl, id)
			if err != nil {
				lib.plErr[id] = a.problem(lib, err, T("Couldn't load this playlist"))
				bump(lib.plRev)
				return
			}
			lib.cachePlaylist(id, pl, at)
			if thenPlay {
				a.pl.PlayQueue(pl.Tracks, firstPlayable(pl.Tracks))
			}
		})
	}()
}

// freshenPlaylist asks for a loaded playlist anew, which shows as it was until
// the answer takes its place. Failing, it stays as it was.
func (a *app) freshenPlaylist(lib *library, id string) {
	was := lib.playlists[id]
	before := *was
	lib.freshPl[id] = true
	at := time.Now()
	go func() {
		pl, err := answered(lib.src.Playlist(id))
		a.post(func() {
			delete(lib.freshPl, id)
			// Changed in the app meanwhile, its songs or name, or forgotten:
			// what's there is newer than what was asked for.
			if err != nil || lib.playlists[id] != was || !sameList(was.Tracks, before.Tracks) ||
				was.Name != before.Name || was.Saved != before.Saved {
				return
			}
			lib.cachePlaylist(id, pl, at)
		})
	}()
}

// cachePlaylist keeps the freshness timestamps in step with cached playlists.
func (lib *library) cachePlaylist(id string, pl *music.Playlist, at time.Time) {
	lib.playlists[id], lib.plAt[id] = pl, at
	trimCache(lib.playlists, 24, id)
	for k := range lib.plAt {
		if _, ok := lib.playlists[k]; !ok {
			delete(lib.plAt, k)
		}
	}
	bump(lib.plRev)
}

// sameList reports whether x and y are one list, not two alike: the app's
// changes to a playlist's songs make a new one.
func sameList(x, y []music.Track) bool {
	return len(x) == len(y) && (len(x) == 0 || &x[0] == &y[0])
}

// freshen asks anew for what the listener keeps of the active source, as
// the window comes back to the front: their playlists, and the page showing
// if it's one of them.
func (a *app) freshen() {
	lib := a.library
	if lib == nil || !lib.started {
		return
	}
	if time.Since(lib.mineAt) > listsFresh {
		a.loadMine(lib)
	}
	if r := a.route.Peek(); r.src == lib.id && (r.page == pagePlaylist || r.page == pageLiked) {
		a.load(r)
	}
}

func firstPlayable(tracks []music.Track) int {
	for i := range tracks {
		if !tracks[i].Unavailable {
			return i
		}
	}
	return 0
}

// navItem is an entry in the floating top navigation bar.
type navItem struct {
	icon  *ui.SVG
	label string
	route route
}

// builtinPages are the app's pages a source's top navigation can have, each with
// what it needs the source to do, and how it's called and looks by default.
var builtinPages = map[string]struct {
	page  pageKind
	needs string
	label string
	icon  func() *ui.SVG
}{
	"home":        {pageHome, "", "Home", func() *ui.SVG { return iconCompass }},
	"playlists":   {pagePlaylists, "playlists", "Playlists", func() *ui.SVG { return iconPlaylist }},
	"liked":       {pageLiked, "liked", "Liked Songs", func() *ui.SVG { return iconHeartFill }},
	"savedAlbums": {pageSavedAlbums, "savedAlbums", "Saved Albums", func() *ui.SVG { return iconBookmark }},
	"stations":    {pageStations, "stations", "Radio", func() *ui.SVG { return iconRadio }},
	"shows":       {pageShows, "shows", "Podcasts", func() *ui.SVG { return iconPodcast }},
}

// navItems returns the top-bar navigation entries for the active source.
func (a *app) navItems() []navItem {
	return a.navItemsOf(a.library)
}

func homeHasStations(home *music.Browse) bool {
	if home == nil {
		return false
	}
	for _, section := range home.Sections {
		if len(section.Stations) > 0 {
			return true
		}
	}
	return false
}

// navItemsOf returns the top-bar navigation entries for lib: its Navigation in
// order, or the default set of pages it supports, ensuring Playlists remains
// reachable whenever the source supports playlists.
func (a *app) navItemsOf(lib *library) []navItem {
	if lib == nil {
		return nil
	}
	var items []navItem
	nav := lib.src.Info().Navigation
	custom := len(nav) > 0
	if !custom {
		for _, name := range []string{"home", "playlists", "liked", "savedAlbums", "stations", "shows"} {
			nav = append(nav, music.NavItem{Builtin: name})
		}
	}
	hasPlaylists := false
	for _, n := range nav {
		if n.Builtin == "" {
			if lib.can("browse") {
				items = append(items, navItem{navIcon(n.Icon), n.Title, route{page: pageBrowse, id: n.Page}})
				if n.Page == "playlists-hub" || n.Page == "playlists" {
					hasPlaylists = true
				}
			}
			continue
		}
		b, ok := builtinPages[n.Builtin]
		if !ok || b.needs != "" && !lib.can(b.needs) {
			continue
		}
		if n.Builtin == "stations" && homeHasStations(lib.home) {
			continue
		}
		if n.Builtin == "playlists" {
			hasPlaylists = true
		}
		item := navItem{b.icon(), n.Title, route{page: b.page}}
		if item.label == "" {
			item.label = T(b.label)
		}
		if n.Icon != "" {
			item.icon = navIcon(n.Icon)
		}
		items = append(items, item)
	}
	if custom && !hasPlaylists && lib.can("playlists") {
		b := builtinPages["playlists"]
		items = append(items, navItem{b.icon(), T(b.label), route{page: b.page}})
	}
	return items
}

// builtinTitle is what the source calls one of the app's pages, or else what the
// app does.
func (a *app) builtinTitle(name string) string {
	for _, n := range a.src.Info().Navigation {
		if n.Builtin == name && n.Title != "" {
			return n.Title
		}
	}
	return T(builtinPages[name].label)
}
