package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/local"
	"yoho-music/internal/music"
)

// suggestDelay is how long typing pauses before suggestions are asked for.
const suggestDelay = 220 * time.Millisecond

// suggestState is what a search may be after, as its query is typed.
type suggestState struct {
	rev     *ui.Signal[int]
	query   string   // what they are for
	items   []string // what the source says it may be after
	loading bool
	failed  bool
	timer   *time.Timer // waiting for typing to pause
}

// quickSearchState holds debounced live search results for the Spotlight modal.
type quickSearchState struct {
	rev       *ui.Signal[int]
	gen       int
	sourceID  string
	query     string
	loading   bool
	tracks    []music.Track
	albums    []music.Album
	playlists []music.Playlist
	timer     *time.Timer
}

// suggest asks the source for suggestions for q, once typing pauses, if it has
// any to give.
func (a *app) suggest(q string) {
	s := &a.suggestions
	if q == s.query {
		return
	}
	a.dismissSuggestions()
	s.query = q
	lib := a.library
	if lib == nil || !lib.can("suggest") {
		return
	}
	s.loading = true
	bump(s.rev)
	s.timer = time.AfterFunc(suggestDelay, func() {
		items, err := lib.src.Suggest(q)
		a.post(func() {
			// Typed on, or searched since.
			if q != s.query {
				return
			}
			s.timer, s.loading, s.failed = nil, false, err != nil
			s.items = items[:min(len(items), 10)]
			bump(s.rev)
		})
	})
}

func (a *app) dismissSuggestions() {
	s := &a.suggestions
	if s.timer != nil {
		s.timer.Stop()
	}
	rev := s.rev
	*s = suggestState{rev: rev}
	bump(rev)
}

func (a *app) cancelQuickSearch() {
	qs := &a.quick
	if qs.timer != nil {
		qs.timer.Stop()
		qs.timer = nil
	}
	qs.gen++
	qs.query = ""
	qs.sourceID = ""
	qs.loading = false
	qs.tracks = nil
	qs.albums = nil
	qs.playlists = nil
	bump(qs.rev)
}

func (a *app) runQuickSearch(raw string) {
	qs := &a.quick
	q := strings.TrimSpace(raw)
	if qs.timer != nil {
		qs.timer.Stop()
		qs.timer = nil
	}
	qs.gen++
	gen := qs.gen
	if q == "" {
		qs.query, qs.sourceID, qs.loading = "", "", false
		qs.tracks, qs.albums, qs.playlists = nil, nil, nil
		bump(qs.rev)
		return
	}
	lib := a.library
	if lib == nil || !lib.can("search") {
		qs.query, qs.loading = q, false
		qs.tracks, qs.albums, qs.playlists = nil, nil, nil
		bump(qs.rev)
		return
	}
	sourceID := lib.id
	qs.query = q
	qs.sourceID = sourceID
	qs.loading = true
	bump(qs.rev)

	delay := 180 * time.Millisecond
	if sourceID == local.ID {
		delay = 40 * time.Millisecond
	}
	canAlbum := lib.can("album")
	canPlaylist := lib.can("playlist")
	src := lib.src
	qs.timer = time.AfterFunc(delay, func() {
		var tracks []music.Track
		var albums []music.Album
		var playlists []music.Playlist
		if res, err := src.Search(q, music.SearchTracks, 0); err == nil && res != nil {
			n := min(len(res.Tracks), 4)
			tracks = make([]music.Track, n)
			copy(tracks, res.Tracks[:n])
			for i := range tracks {
				if tracks[i].Source == "" {
					tracks[i].Source = sourceID
				}
			}
		}
		if canAlbum {
			if res, err := src.Search(q, music.SearchAlbums, 0); err == nil && res != nil {
				n := min(len(res.Albums), 2)
				albums = append(albums, res.Albums[:n]...)
			}
		}
		if canPlaylist {
			if res, err := src.Search(q, music.SearchPlaylists, 0); err == nil && res != nil {
				n := min(len(res.Playlists), 2)
				playlists = append(playlists, res.Playlists[:n]...)
			}
		}
		a.post(func() {
			if gen != a.quick.gen {
				return
			}
			a.quick.timer = nil
			a.quick.loading = false
			a.quick.tracks = tracks
			a.quick.albums = albums
			a.quick.playlists = playlists
			bump(a.quick.rev)
		})
	})
}

var (
	spotlightBg     = style.LightDark(lightPalette.bg, darkPalette.sidebar)
	spotlightSubBg  = style.LightDark(lightPalette.sidebar, darkPalette.chip)
	spotlightSh     = style.LightDark(style.RGBA(0, 0, 0, 0.14), style.RGBA(0, 0, 0, 0.48))
)

// spotlightDialog shows the centered 470pt Spotlight search modal triggered by /,
// Cmd+K, Cmd+F, or the top-bar search button: source capsule, debounced live top
// tracks/albums/playlists, keyword suggestions, and recent search history.
func (a *app) spotlightDialog() {
	p := a.pal
	ui.DialogBase(a.searchOpen, func(backdrop, panel ui.Element) {
		closeModal := func() {
			a.searchOpen.Set(false)
		}
		submitQuery := func(q string) {
			q = strings.TrimSpace(q)
			if q == "" {
				return
			}
			a.query.Set(q)
			closeModal()
			a.search(q)
		}

		backdrop.Style(
			style.Align(style.Center),
			style.Justify(style.Start),
			style.Padding(84, 16, 24, 16),
			style.Background(style.RGBA(0, 0, 0, 0.24)),
		)
		panel.Key("spotlight-search").Style(
			style.Width(470),
			style.MaxWidth(style.Percent(90)),
			style.Radius(14),
			style.Overflow(style.Clip),
			style.Background(spotlightBg),
			style.BorderWidth(1),
			style.BorderColor(p.barLine),
			style.Shadow(style.BoxShadow{X: 0, Y: 16, Blur: 36, Spread: 0, Color: spotlightSh}),
			dialogAnim,
			style.Enter(style.Opacity(0), style.Scale(0.96)),
			style.Exit(style.Opacity(0), style.Scale(0.98)),
		).Label(T("Search"))

		ui.OnCleanup(func() {
			a.cancelQuickSearch()
			a.dismissSuggestions()
		})

		// Drive live debounced quick search and keyword suggestions while open.
		ui.Watch(func() string {
			a.libSig.Get()
			return strings.TrimSpace(a.query.Get())
		}, func(q, _ string) {
			if q == "" {
				a.cancelQuickSearch()
				a.dismissSuggestions()
				return
			}
			a.runQuickSearch(q)
			a.suggest(q)
		})

		// Top search input bar with current source capsule.
		ui.Row().Style(
			style.Width(style.Fill),
			style.Height(48),
			style.Padding(0, 16, 0, 16),
			style.Gap(10),
			style.Align(style.Center),
		).Children(func() {
			ui.Icon(iconSearch).Style(style.Width(15), style.Height(15), style.TextColor(p.muted), style.NoShrink(true))

			input := ui.TextInputBase(a.query).
				Placeholder(T("Search")).
				OnSubmit(func() {
					submitQuery(a.query.Peek())
				})
			input.Key("search-input").
				Label(T("Search")).
				AutoFocus().
				FocusRing(false).
				Style(
					style.Grow(1), style.Shrink(1), style.MinWidth(0),
					style.Height(30),
					style.Padding(0),
					style.Background(style.Transparent),
					style.FontSize(14),
					style.TextColor(p.text),
				)

			ui.Show(func() bool { return a.query.Get() != "" }, func() {
				x := ui.ButtonBase().Key("clear-search").Style(
					style.Width(20), style.Height(20), style.Radius(10),
					style.Align(style.Center), style.Justify(style.Center),
					style.NoShrink(true),
					style.Hover(style.Background(p.hover)),
				).KeepFocus().FocusRing(false).Label(T("Clear Search"))
				x.Children(func() {
					ui.Box().Style(
						style.Width(14), style.Height(14), style.Radius(7),
						style.Align(style.Center), style.Justify(style.Center),
						style.Background(p.faint),
					).Children(func() {
						ui.Icon(iconX).Style(style.Width(8), style.Height(8), style.TextColor(p.bg))
					})
				})
				x.OnClick(func() {
					a.clearSearch()
				})
			})

			// Current active source capsule.
			ui.Row().Key("source-badge").Style(
				style.Height(22), style.Padding(0, 9, 0, 9), style.Radius(11),
				style.Background(spotlightSubBg), style.Align(style.Center), style.Justify(style.Center),
				style.NoShrink(true),
			).Children(func() {
				ui.Text(func() string {
					return sourceMenuName(a.libSig.Get())
				}).Style(style.FontSize(11), style.FontWeight(500), style.TextColor(p.muted), style.SingleLine(true))
			})
		})

		// Body: recent searches when empty, or live results + suggestions when non-empty.
		ui.Dynamic(func() {
			q := strings.TrimSpace(a.query.Get())
			a.quick.rev.Get()
			a.suggestions.rev.Get()
			a.settingsRev.Get()

			if q == "" {
				if len(a.settings.SearchHistory) == 0 {
					return
				}
				ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(p.barLine))
				ui.Column().Style(style.Width(style.Fill), style.Padding(8), style.Gap(2)).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Padding(2, 10, 4, 10)).Children(func() {
						ui.Text(T("Recent Searches")).Style(style.FontSize(11), style.FontWeight(500), style.TextColor(p.muted), style.Grow(1))
						clearBtn := ui.ButtonBase().Key("clear-history").Style(
							style.Padding(2, 6), style.Radius(6),
							style.Hover(style.Background(p.hover)),
						).FocusRing(false).Label(T("Clear Recent Searches"))
						clearBtn.Children(func() {
							ui.Text(T("Clear Recent Searches")).Style(style.FontSize(11), style.TextColor(p.muted))
						})
						clearBtn.OnClick(func() {
							a.clearSearchHistory()
						})
					})
					limit := min(len(a.settings.SearchHistory), 6)
					for i := range limit {
						h := a.settings.SearchHistory[i]
						row := ui.ButtonBase().Key("hist-" + h).Style(
							style.Width(style.Fill), style.Height(34), style.Padding(0, 10, 0, 10),
							style.Gap(8), style.Radius(8), style.Align(style.Center), style.Justify(style.Start),
							style.Hover(style.Background(p.hover)),
						).FocusRing(false).Label(h)
						row.Children(func() {
							ui.Icon(iconClock).Style(style.Width(13), style.Height(13), style.TextColor(p.faint), style.NoShrink(true))
							ui.Text(h).Style(style.FontSize(13), style.TextColor(p.text), style.SingleLine(true), style.Grow(1), style.Shrink(1), style.MinWidth(0))
						})
						row.OnClick(func() {
							submitQuery(h)
						})
					}
				})
				return
			}

			ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(p.barLine))
			ui.Column().Style(style.Width(style.Fill), style.Padding(8), style.Gap(2)).Children(func() {
				// Optional keyword suggestions from the active source.
				if a.suggestions.query == q && len(a.suggestions.items) > 0 {
					ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(6), style.Padding(2, 10, 6, 10)).Children(func() {
						limit := min(len(a.suggestions.items), 5)
						for i := range limit {
							item := a.suggestions.items[i]
							chip := ui.ButtonBase().Key("sug-" + item).Style(
								style.Height(24), style.Padding(0, 10, 0, 10), style.Radius(12),
								style.Background(spotlightSubBg), style.Align(style.Center),
								style.Hover(style.Background(p.hover)),
							).FocusRing(false).Label(item)
							chip.Children(func() {
								ui.Text(item).Style(style.FontSize(12), style.TextColor(p.text), style.SingleLine(true))
							})
							chip.OnClick(func() {
								submitQuery(item)
							})
						}
					})
				}

				st := &a.quick
				hasResults := len(st.tracks)+len(st.albums)+len(st.playlists) > 0
				switch {
				case st.loading && !hasResults:
					ui.Text(T("Loading…")).Style(style.FontSize(12), style.TextColor(p.muted), style.Padding(10, 10))
				case !hasResults:
					ui.Text(T("Nothing found")).Style(style.FontSize(12), style.TextColor(p.muted), style.Padding(10, 10))
				default:
					if len(st.tracks) > 0 {
						ui.Text(T("Songs")).Style(style.FontSize(11), style.TextColor(p.muted), style.Padding(2, 10, 4, 10))
						tracksCopy := append([]music.Track(nil), st.tracks...)
						for i := range tracksCopy {
							idx := i
							tr := tracksCopy[i]
							row := ui.ButtonBase().Key("qtr-" + tr.ID).Style(
								style.Width(style.Fill), style.Height(38), style.Padding(0, 10, 0, 10),
								style.Gap(10), style.Radius(8), style.Align(style.Center), style.Justify(style.Start),
								style.Background(func() style.Color {
									if idx == 0 {
										return p.hover
									}
									return style.Transparent
								}),
								style.Hover(style.Background(p.hover)),
							).FocusRing(false).Label(tr.Name)
							row.Children(func() {
								a.cover(tr.Album.ImageURL, 56, 28, 6).Style(style.NoShrink(true))
								ui.Text(tr.Name).Style(style.FontSize(13), style.FontWeight(500), style.TextColor(p.text), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
								ui.Text(tr.ArtistNames()).Style(style.FontSize(12), style.TextColor(p.muted), style.SingleLine(true), style.Grow(1), style.Shrink(2), style.MinWidth(0))
								ui.Text(clock(tr.Length())).Style(style.FontSize(11), style.FontFeatures("tnum"), style.TextColor(p.muted), style.NoShrink(true))
							})
							row.OnClick(func() {
								closeModal()
								a.pl.PlayTrack(tracksCopy, idx)
							})
						}
					}
					if len(st.albums)+len(st.playlists) > 0 {
						if len(st.tracks) > 0 {
							ui.Box().Style(style.Width(style.Fill), style.Height(1), style.Background(p.barLine), style.Margin(6, 8))
						}
						ui.Text(T("Albums")+" / "+T("Playlists")).Style(style.FontSize(11), style.TextColor(p.muted), style.Padding(2, 10, 4, 10))
						srcID := st.sourceID
						for _, al := range st.albums {
							album := al
							sub := artistNames(album.Artists)
							if len(album.Released) >= 4 {
								if sub != "" {
									sub += " · " + album.Released[:4]
								} else {
									sub = album.Released[:4]
								}
							}
							row := ui.ButtonBase().Key("qal-" + album.ID).Style(
								style.Width(style.Fill), style.Height(38), style.Padding(0, 10, 0, 10),
								style.Gap(10), style.Radius(8), style.Align(style.Center), style.Justify(style.Start),
								style.Hover(style.Background(p.hover)),
							).FocusRing(false).Label(album.Name)
							row.Children(func() {
								a.cover(album.ImageURL, 56, 28, 6).Style(style.NoShrink(true))
								ui.Text(album.Name).Style(style.FontSize(13), style.FontWeight(500), style.TextColor(p.text), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
								ui.Text(sub).Style(style.FontSize(12), style.TextColor(p.muted), style.SingleLine(true), style.Grow(1), style.Shrink(2), style.MinWidth(0))
								ui.Text(T("Album")).Style(style.FontSize(11), style.TextColor(p.muted), style.NoShrink(true))
							})
							row.OnClick(func() {
								closeModal()
								a.open(route{page: pageAlbum, src: srcID, id: album.ID})
							})
						}
						for _, pl := range st.playlists {
							list := pl
							row := ui.ButtonBase().Key("qpl-" + list.ID).Style(
								style.Width(style.Fill), style.Height(38), style.Padding(0, 10, 0, 10),
								style.Gap(10), style.Radius(8), style.Align(style.Center), style.Justify(style.Start),
								style.Hover(style.Background(p.hover)),
							).FocusRing(false).Label(list.Name)
							row.Children(func() {
								a.cover(list.ImageURL, 56, 28, 6).Style(style.NoShrink(true))
								ui.Text(list.Name).Style(style.FontSize(13), style.FontWeight(500), style.TextColor(p.text), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
								ui.Text(list.Owner).Style(style.FontSize(12), style.TextColor(p.muted), style.SingleLine(true), style.Grow(1), style.Shrink(2), style.MinWidth(0))
								ui.Text(T("Playlist")).Style(style.FontSize(11), style.TextColor(p.muted), style.NoShrink(true))
							})
							row.OnClick(func() {
								closeModal()
								a.open(route{page: pagePlaylist, src: srcID, id: list.ID})
							})
						}
					}
				}
			})

			// Footer bar: Show All + ESC hint.
			ui.Row().Style(
				style.Width(style.Fill), style.Height(34), style.Padding(0, 14, 0, 14),
				style.Background(spotlightSubBg), style.Align(style.Center),
				style.BorderWidth(1, 0, 0, 0), style.BorderColor(p.barLine),
			).Children(func() {
				showAll := ui.ButtonBase().Key("show-all").Style(
					style.Padding(2, 6), style.Radius(6),
					style.Hover(style.Background(p.hover)),
				).FocusRing(false).Label(T("Show All"))
				showAll.Children(func() {
					ui.Text("↵ " + T("Show All")).Style(style.FontSize(11), style.TextColor(p.muted))
				})
				showAll.OnClick(func() {
					submitQuery(q)
				})
				ui.Box().Style(style.Grow(1))
				ui.Text("ESC").Style(style.FontSize(11), style.TextColor(p.muted))
			})
		})
	})
}
