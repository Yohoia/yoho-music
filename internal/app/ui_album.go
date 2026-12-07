package app

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/i18n"
	"yoho-music/internal/music"
)

// albumData is what the app has of an album.
type albumData struct {
	album   *music.AlbumPage
	loading bool
	saving  bool
	err     string
}

func (a *app) loadAlbum(lib *library, id string) {
	d := lib.albums[id]
	if d == nil {
		d = &albumData{}
		lib.albums[id] = d
		trimCache(lib.albums, 24, id)
	}
	if d.album != nil || d.loading {
		return
	}
	d.loading, d.err = true, ""
	bump(lib.pageRev)
	go func() {
		al, err := answered(lib.src.Album(id))
		a.post(func() {
			d.loading = false
			if err != nil {
				d.err = a.problem(lib, err, T("Couldn't load this album"))
				bump(lib.pageRev)
				return
			}
			d.album = al
			bump(lib.pageRev)
		})
	}()
}

func (a *app) albumPage() {
	id := a.route.Peek().id
	lib := a.library
	if lib.albums[id] == nil {
		a.loadAlbum(lib, id)
	}
	ui.Dynamic(func() {
		lib.pageRev.Get()
		d := lib.albums[id]
		if d == nil || d.album == nil {
			if d != nil && !d.loading {
				a.centered(d.err, func() { a.loadAlbum(lib, id) })
				return
			}
			s := a.pageShimmer()
			a.trackSkeleton(s, false, func() { a.playlistHeaderSkeleton(s) })
			return
		}
		coverURL := d.album.Album.ImageURL
		if coverURL == "" && len(d.album.Tracks) > 0 {
			coverURL = d.album.Tracks[0].Album.ImageURL
		}
		a.collectionTrackRows(d.album.Tracks, false, d.album.Album.Name, coverURL, func() { a.albumHeader(d) })
	})
}

func (a *app) albumHeader(d *albumData) {
	p := a.pal
	lib := a.library
	al := &d.album.Album
	tracks := d.album.Tracks
	coverURL := al.ImageURL
	if coverURL == "" && len(tracks) > 0 {
		coverURL = tracks[0].Album.ImageURL
	}
	ui.Row().Style(style.Gap(28), style.Align(style.End), style.Padding(0, 0, 26, 0)).Children(func() {
		ui.Box().Style(
			style.Width(heroCoverSize), style.Height(heroCoverSize), style.Radius(14), style.NoShrink(true),
			style.BorderWidth(1), style.BorderColor(coverBorderTint),
			style.Shadow(style.BoxShadow{X: 0, Y: 10, Blur: 24, Color: p.cardShade}),
		).Children(func() {
			a.coverFillFallback(coverURL, al.Name, 600, 14)
		})
		ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Gap(6)).Children(func() {
			ui.Text(T("Album")).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(p.muted))
			ui.Text(al.Name).Style(style.FontSize(28), style.FontWeight(700), style.LetterSpacing(-0.5), style.MaxLines(2), style.LineHeight(1.2))
			ui.RichText(func() {
				for i, ar := range al.Artists {
					if i > 0 {
						ui.Text(", ")
					}
					if ar.ID != "" && a.can("artist") {
						a.link(ar.Name, p.muted, p.text, route{page: pageArtist, id: ar.ID})
					} else {
						ui.Text(ar.Name)
					}
				}
				meta := []string{i18n.Songs(len(tracks))}
				if al.Released != "" {
					meta = append([]string{al.Released}, meta...)
				}
				if total := totalDuration(tracks); total > 0 {
					meta = append(meta, clock(total))
				}
				sep := ""
				if len(al.Artists) > 0 {
					sep = " · "
				}
				ui.Text(sep + strings.Join(meta, " · "))
			}).Style(style.FontSize(13), style.FontFeatures("tnum"), style.TextColor(p.muted))
			ui.Row().Style(style.Gap(10), style.Margin(10, 0, 0, 0)).Children(func() {
				a.collectionPlayButtons(tracks)
				if a.can("saveAlbum") {
					pillButtonDyn(
						func() *ui.SVG {
							lib.pageRev.Get()
							if al.Saved {
								return iconCheck
							}
							return iconPlus
						},
						func() string {
							lib.pageRev.Get()
							if al.Saved {
								return T("Saved")
							}
							return TC("Save", "library")
						},
						collectionSubtleBtnBg, p.text,
					).Key("save-album").OnClick(func() {
						a.toggleAlbumSaved(lib, d)
					})
				}
			})
		})
	})
}

// toggleAlbumSaved saves an album or lets it go, at once in the app and then
// with its source, going back if it refuses.
func (a *app) toggleAlbumSaved(lib *library, d *albumData) {
	if lib.signedOut() {
		a.promptSignIn(lib)
		return
	}
	if d.saving {
		return
	}
	al := &d.album.Album
	save := !al.Saved
	al.Saved, d.saving = save, true
	bump(lib.pageRev)
	id := al.ID
	go func() {
		err := lib.src.SaveAlbum(id, save)
		a.post(func() {
			d.saving = false
			if err != nil {
				al.Saved = !save
				bump(lib.pageRev)
				a.actionFailed(lib, err, T("That didn't work. Try again later."))
				return
			}
			// Their page lists it, or doesn't, once it loads anew.
			lib.savedAlbums, lib.savedAlbumsPaged = nil, paged{}
			bump(lib.pageRev)
			if r := a.route.Peek(); r.page == pageSavedAlbums && r.src == lib.id {
				a.loadSavedAlbums(lib)
			}
		})
	}()
}

// loadSavedAlbums loads the next page of the albums the listener saved.
func (a *app) loadSavedAlbums(lib *library) {
	if lib.savedAlbumsPaged.loading {
		return
	}
	lib.savedAlbumsPaged.loading, lib.savedAlbumsPaged.err = true, ""
	bump(lib.pageRev)
	offset := len(lib.savedAlbums)
	go func() {
		page, err := answered(lib.src.SavedAlbums(offset))
		a.post(func() {
			lib.savedAlbumsPaged.loading = false
			if err != nil {
				lib.savedAlbumsPaged.err = a.problem(lib, err, T("Couldn't load your albums"))
				bump(lib.pageRev)
				return
			}
			lib.savedAlbums = append(lib.savedAlbums, page.Albums...)
			lib.savedAlbumsPaged.loaded, lib.savedAlbumsPaged.more = true, page.More && len(page.Albums) > 0
			bump(lib.pageRev)
		})
	}()
}

// savedAlbumsPage lists the albums the listener saved.
func (a *app) savedAlbumsPage() {
	lib := a.library
	a.scrollPage(func() {
		a.heading(a.builtinTitle("savedAlbums"), "")
		ui.Dynamic(func() {
			lib.pageRev.Get()
			a.albumGrid(lib.savedAlbums)
			if lib.savedAlbumsPaged.loaded && len(lib.savedAlbums) == 0 {
				a.empty(T("Albums you save will show here"))
			}
		})
		a.pageFoot(func() paged { lib.pageRev.Get(); return lib.savedAlbumsPaged }, func() { a.loadSavedAlbums(lib) })
	})
}

// albumGrid shows albums as 5-column [untitled]-style cards, each opening its page.
func (a *app) albumGrid(albums []music.Album) {
	ui.Box().Style(
		style.Columns(style.Repeat(libraryGridCols, style.Fr(1))),
		style.GapX(cardColGap), style.GapY(cardRowGap),
	).Children(func() {
		for i := range albums {
			a.albumCard(&albums[i])
		}
	})
}

// artistNames joins the names of an album's artists.
func artistNames(artists []music.Artist) string {
	names := make([]string, len(artists))
	for i, ar := range artists {
		names[i] = ar.Name
	}
	return strings.Join(names, ", ")
}

// playAlbum loads an album if needed and plays it from the start (or shuffled).
func (a *app) playAlbum(lib *library, id string, shuffle bool) {
	if d := lib.albums[id]; d != nil && d.album != nil {
		if shuffle {
			a.pl.PlayShuffled(d.album.Tracks)
		} else {
			a.pl.PlayQueue(d.album.Tracks, firstPlayable(d.album.Tracks))
		}
		return
	}
	go func() {
		al, err := answered(lib.src.Album(id))
		a.post(func() {
			if err != nil {
				a.problem(lib, err, T("Couldn't load this album"))
				return
			}
			d := lib.albums[id]
			if d == nil {
				d = &albumData{}
				lib.albums[id] = d
				trimCache(lib.albums, 24, id)
			}
			d.album = al
			bump(lib.pageRev)
			if shuffle {
				a.pl.PlayShuffled(al.Tracks)
			} else {
				a.pl.PlayQueue(al.Tracks, firstPlayable(al.Tracks))
			}
		})
	}()
}

// albumCard is an [untitled]-style 5-column album card with hover scale 1.02,
// overhanging play badge, single-line title/subtitle, and ••• menu.
func (a *app) albumCard(al *music.Album) {
	lib := a.library
	id := al.ID
	var meta []string
	if a.route.Peek().page != pageArtist && len(al.Artists) > 0 {
		meta = append(meta, artistNames(al.Artists))
	}
	if len(al.Released) >= 4 {
		meta = append(meta, al.Released[:4])
	}
	var play, shuffle, open func()
	if a.can("album") {
		play = func() { a.playAlbum(lib, id, false) }
		shuffle = func() { a.playAlbum(lib, id, true) }
		open = func() { a.open(route{page: pageAlbum, id: id}) }
	}
	a.coverCardFull(al.Name, al.ImageURL, strings.Join(meta, " · "), play, shuffle, open, nil).Key(id)
}
