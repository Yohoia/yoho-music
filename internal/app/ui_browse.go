package app

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/i18n"
	"yoho-music/internal/music"
)

// Pages a source makes up itself: what its Home shows, and any other, opened
// from a link, a section's "see all" or an entry it adds to the sidebar. A page
// goes in rows of a list, built only as they scroll into view: a library's
// albums can be thousands.

// browseData is what the app has of a page, kept as it loads anew.
type browseData struct {
	page    *music.Browse
	at      time.Time // when page came
	loading bool
	err     string
}

// loadBrowse loads a page, unless it has, or again. One loaded longer than
// listsFresh ago is asked for anew, as it may change as the app plays, such
// as songs played lately, and shows as it was while it is.
func (a *app) loadBrowse(lib *library, page string, again bool) {
	if lib == nil {
		return
	}
	d := lib.browses[page]
	if d == nil {
		d = &browseData{}
		lib.browses[page] = d
		trimCache(lib.browses, 24, page)
	}
	if d.loading || d.page != nil && !again && time.Since(d.at) <= listsFresh {
		return
	}
	d.loading, d.err = true, ""
	bump(lib.pageRev)
	go func() {
		b, err := answered(lib.src.Browse(page))
		a.post(func() {
			d.loading = false
			if err != nil {
				d.err = a.problem(lib, err, T("Couldn't load this page"))
				bump(lib.pageRev)
				return
			}
			d.page, d.at = b, time.Now()
			bump(lib.pageRev)
		})
	}()
}

func (a *app) browsePage() {
	lib := a.library
	id := a.route.Peek().id
	ui.Dynamic(func() {
		lib.pageRev.Get()
		d := lib.browses[id]
		if d == nil || d.page == nil {
			if d != nil && !d.loading {
				a.centered(d.err, func() { a.loadBrowse(lib, id, true) })
				return
			}
			a.trackSkeleton(a.pageShimmer(), true, func() {})
			return
		}
		a.browseRows(d.page, id, func() { a.browseHeader(d.page) })
	})
}

// browseHeader heads a page the source made up: its title, and what it says
// of it, a line to each line. With a picture, it's of someone, and headed as
// an artist's page is.
func (a *app) browseHeader(page *music.Browse) {
	p := a.pal
	var lines []string
	for line := range strings.SplitSeq(page.Description, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	about := func() {
		for i, line := range lines {
			t := ui.Text(line).Key(i).Style(style.FontSize(13), style.TextColor(p.muted), style.MaxLines(2), style.LineHeight(1.45))
			if i == 0 {
				t.Style(style.Margin(2, 0, 0, 0))
			}
		}
	}
	if page.ImageURL == "" {
		if len(lines) == 0 {
			if page.Title != "" {
				a.heading(page.Title, page.Subtitle)
			}
			return
		}
		ui.Column().Style(style.Gap(4), style.Margin(0, 0, 18, 0)).Children(func() {
			if page.Subtitle != "" {
				ui.Text(page.Subtitle).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(p.muted), style.LetterSpacing(0.4))
			}
			ui.Text(page.Title).Style(style.FontSize(30), style.FontWeight(700), style.LetterSpacing(-0.6))
			about()
		})
		return
	}
	// As far below as an artist's sections are, as its first title keeps
	// none of its own.
	ui.Row().Style(style.Gap(28), style.Align(style.End), style.Margin(0, 0, 34, 0)).Children(func() {
		ui.Box().Style(style.Width(artistPhotoSize), style.Height(artistPhotoSize), style.Radius(artistPhotoSize/2), style.Shadow(style.BoxShadow{X: 0, Y: 18, Blur: 40, Spread: -10, Color: p.cardShade})).Children(func() {
			a.coverFill(page.ImageURL, 600, artistPhotoSize/2)
		})
		ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Gap(8)).Children(func() {
			if page.Subtitle != "" {
				ui.Text(page.Subtitle).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(p.accent))
			}
			ui.Text(page.Title).Style(style.FontSize(30), style.FontWeight(800), style.LetterSpacing(-0.6), style.MaxLines(2), style.LineHeight(1.2))
			about()
		})
	})
}

// A browseRow is a row of a page: a section's title, or its tracks one to a
// row, or its cards so many to a row.
type browseRow struct {
	kind     rowKind
	section  int
	from, to int
}

type rowKind int

const (
	rowFeature rowKind = iota
	rowDivider
	rowTitle
	rowTrack
	rowPairedTracks
	rowHomeTracks
	rowAlbums
	rowArtists
	rowPlaylists
	rowHomePlaylists
	rowShows
	rowStations
	rowHomeRadioDeck
	rowHomeStations
	rowLinks
	rowHomeLinks
	rowHomePairedLinks
	rowEmpty
)

func isHomeTrackColumn(sec *music.Section) bool {
	return sec.Title != "" &&
		len(sec.Albums)+len(sec.Artists)+len(sec.Playlists)+len(sec.Shows)+len(sec.Stations)+len(sec.Links) == 0 &&
		(len(sec.Tracks) > 0 || sec.Empty != "")
}

func isHomeLinkSection(sec *music.Section) bool {
	return len(sec.Links) >= 2 && len(sec.Links) <= 4 &&
		len(sec.Tracks)+len(sec.Albums)+len(sec.Artists)+len(sec.Playlists)+len(sec.Shows)+len(sec.Stations) == 0
}

// browseLayout lays out page in rows. The first section of Home, if tracks, is
// the card that leads it; consecutive track sections on Home pair into two
// columns, and distinct sections are separated by dashed dividers.
func browseLayout(page *music.Browse, pageID string, cols int) []browseRow {
	var rows []browseRow
	home := pageID == ""
	emitted := false
	hoistedStation := -1
	if home {
		for s := range page.Sections {
			if len(page.Sections[s].Stations) >= 2 {
				hoistedStation = s
				rows = append(rows, browseRow{rowHomeRadioDeck, s, 0, len(page.Sections[s].Stations)})
				emitted = true
				break
			}
		}
	}
	cards := func(kind rowKind, s, n int) {
		for from := 0; from < n; from += cols {
			rows = append(rows, browseRow{kind, s, from, min(from+cols, n)})
		}
	}
	sectionCards := func(s int, sec *music.Section, stationsCount int) {
		cards(rowAlbums, s, len(sec.Albums))
		cards(rowArtists, s, len(sec.Artists))
		if home && len(sec.Playlists) >= 3 {
			rows = append(rows, browseRow{rowHomePlaylists, s, 0, len(sec.Playlists)})
		} else {
			cards(rowPlaylists, s, len(sec.Playlists))
		}
		cards(rowShows, s, len(sec.Shows))
		if home && stationsCount >= 2 && stationsCount <= 4 {
			rows = append(rows, browseRow{rowHomeStations, s, 0, stationsCount})
		} else {
			cards(rowStations, s, stationsCount)
		}
		if home && len(sec.Links) >= 2 && len(sec.Links) <= 4 {
			rows = append(rows, browseRow{rowHomeLinks, s, 0, len(sec.Links)})
		} else {
			cards(rowLinks, s, len(sec.Links))
		}
	}
	startSection := func(s int) {
		if emitted {
			rows = append(rows, browseRow{rowDivider, s, 0, 0})
		}
		emitted = true
	}
	for s := 0; s < len(page.Sections); s++ {
		sec := &page.Sections[s]
		stationsCount := len(sec.Stations)
		if s == hoistedStation {
			stationsCount = 0
			// If this section only held the hoisted stations, remove it completely from below.
			if len(sec.Tracks)+len(sec.Albums)+len(sec.Artists)+len(sec.Playlists)+len(sec.Shows)+len(sec.Links) == 0 && sec.Empty == "" {
				continue
			}
		}
		if s == 0 && home && len(sec.Tracks) > 0 {
			startSection(s)
			rows = append(rows, browseRow{rowFeature, s, 0, 0})
			sectionCards(s, sec, stationsCount)
			continue
		}
		if home && isHomeTrackColumn(sec) && s+1 < len(page.Sections) && isHomeTrackColumn(&page.Sections[s+1]) {
			startSection(s)
			rows = append(rows, browseRow{rowPairedTracks, s, s, s + 1})
			s++
			continue
		}
		if home && isHomeLinkSection(sec) && s+1 < len(page.Sections) && isHomeLinkSection(&page.Sections[s+1]) {
			startSection(s)
			rows = append(rows, browseRow{rowHomePairedLinks, s, s, s + 1})
			s++
			continue
		}
		hasContent := sec.Title != "" || sec.MorePage != "" || len(sec.Tracks)+len(sec.Albums)+len(sec.Artists)+len(sec.Playlists)+len(sec.Shows)+stationsCount+len(sec.Links) > 0 || sec.Empty != ""
		if !hasContent {
			continue
		}
		startSection(s)
		if sec.Title != "" || sec.MorePage != "" {
			rows = append(rows, browseRow{rowTitle, s, 0, 0})
		}
		if len(sec.Tracks) > 0 {
			if home {
				rows = append(rows, browseRow{rowHomeTracks, s, 0, min(len(sec.Tracks), 6)})
			} else {
				for i := range sec.Tracks {
					rows = append(rows, browseRow{rowTrack, s, i, i})
				}
			}
		}
		sectionCards(s, sec, stationsCount)
		if sec.Empty != "" && len(sec.Tracks)+len(sec.Albums)+len(sec.Artists)+len(sec.Playlists)+len(sec.Shows)+stationsCount+len(sec.Links) == 0 {
			rows = append(rows, browseRow{rowEmpty, s, 0, 0})
		}
	}
	return rows
}

type browseListItem struct {
	header      bool
	row         browseRow
	cols        int
	featureNext bool
}

// browseRows shows a page under a header, which scrolls with it.
func (a *app) browseRows(page *music.Browse, pageID string, header func()) {
	c := ui.Current()
	top, bottom := a.insets()
	now := c.Now()
	items := ui.NewMemoFunc(func() []browseListItem {
		cols := libraryGridCols
		layout := browseLayout(page, pageID, cols)
		out := make([]browseListItem, 0, len(layout)+1)
		out = append(out, browseListItem{header: true, cols: cols})
		for i, r := range layout {
			nextSame := i+1 < len(layout) && layout[i+1].section == r.section && layout[i+1].kind != rowDivider
			out = append(out, browseListItem{row: r, cols: cols, featureNext: nextSame})
		}
		return out
	}, nil)

	sz := c.Size()
	l := ui.List(items, func(it browseListItem) browseListItem { return it }, func(it browseListItem, _ ui.ListRow) {
		if it.header {
			ui.Column().Style(style.Padding(0, 12, 0, 12)).Children(header)
			return
		}
		r := it.row
		sec := &page.Sections[r.section]
		switch r.kind {
		case rowFeature:
			// What else its section has follows it untitled, as the card has
			// the title, so the card keeps it off as rows of cards keep apart.
			below := float32(0)
			if it.featureNext {
				below = cardRowGap
			}
			ui.Box().Style(style.Padding(0, 12, below, 12)).Children(func() { a.featureCard(sec, pageID, r.section, now) })
		case rowDivider:
			ui.Box().Style(style.Padding(12, 12, 8, 12)).Children(func() {
				dashedDivider(a.pal.line)
			})
		case rowTitle:
			a.browseTitle(sec, r.section == 0, pageID == "")
		case rowTrack:
			a.trackRow(sec.Tracks, r.from, true, "")
		case rowPairedTracks:
			a.homePairedTrackColumns(&page.Sections[r.from], &page.Sections[r.to])
		case rowHomeTracks:
			a.homeTrackGrid(sec.Tracks[:r.to])
		case rowHomeLinks:
			a.homeLinkAccordion(sec.Links[r.from:r.to])
		case rowHomePairedLinks:
			a.homeLinkExpandDeck(&page.Sections[r.from], &page.Sections[r.to])
		case rowHomePlaylists:
			a.homePlaylistExpand(sec.Playlists[r.from:r.to])
		case rowHomeRadioDeck:
			a.homeRadioSwipeHero(sec.Title, sec.Stations[r.from:r.to])
		case rowHomeStations:
			a.homeStationModes(sec.Stations[r.from:r.to])
		case rowEmpty:
			ui.Column().Style(style.Margin(0, 12, cardRowGap, 12)).Children(func() { a.empty(sec.Empty) })
		default:
			a.cardRow(sec, r, it.cols)
		}
	}).RowStyle(style.Width(style.Fill)).Style(
		style.Grow(1),
		style.Dynamic(func() style.Attr {
			pad := max(float32(12), paperMarginX(sz.Get().Width)-12)
			return style.Padding(top+pageGap, pad, bottom+32, pad)
		}),
	)
	l.Key(a.route.Peek()).TrackScroll(a.pageScroll).ScrollbarInsets(style.Pad(top, 0, bottom, 0))
}

// browseTitle is a section's title, with a way to all of it if there's more.
func (a *app) browseTitle(sec *music.Section, first, home bool) {
	margin := float32(8)
	if first {
		margin = 0
	}
	fontSize := float32(16)
	fontWeight := 600
	color := a.pal.text
	if !home && sec.MorePage == "" {
		fontSize = 14
		fontWeight = 500
		color = a.pal.muted
	}
	ui.Row().Style(style.Margin(margin, 12, 14, 12), style.Align(style.Center)).Children(func() {
		ui.Text(sec.Title).Style(style.FontSize(fontSize), style.FontWeight(fontWeight), style.TextColor(color), style.Grow(1), style.Shrink(1), style.MinWidth(0))
		if sec.MorePage != "" {
			more := ui.ButtonBase().Key("more").Style(
				style.Padding(2, 8), style.Radius(6), style.Gap(3), style.Align(style.Center),
				style.Hover(style.Background(a.pal.hover)),
			).FocusRing(false).Label(T("See All"))
			more.Children(func() {
				ui.Text(T("See All")).Style(style.FontSize(13), style.TextColor(a.pal.muted))
				buttonGlyph(more, iconForward, 13, style.TextColor(a.pal.muted))
			})
			more.OnClick(func() {
				a.open(route{page: pageBrowse, id: sec.MorePage})
			})
		}
	})
}

// homePairedTrackColumns renders two adjacent Home track sections side by side,
// each showing a section heading and up to 3 compact 56pt thumbnail track cards.
func (a *app) homePairedTrackColumns(left, right *music.Section) {
	p := a.pal
	buildCol := func(sec *music.Section, key string) {
		ui.Column().Key(key).Style(style.MinWidth(0), style.Gap(12)).Children(func() {
			ui.Row().Style(style.Align(style.Center)).Children(func() {
				ui.Text(sec.Title).Style(style.FontSize(16), style.FontWeight(600), style.TextColor(p.text), style.Grow(1), style.Shrink(1), style.MinWidth(0))
				if sec.MorePage != "" {
					morePage := sec.MorePage
					more := ui.ButtonBase().Key("more-"+morePage).Style(
						style.Padding(2, 6), style.Radius(6), style.Gap(2), style.Align(style.Center),
						style.Hover(style.Background(p.hover)),
					).FocusRing(false).Label(T("See All"))
					more.Children(func() {
						ui.Text(T("See All")).Style(style.FontSize(12), style.TextColor(p.muted))
						buttonGlyph(more, iconForward, 13, style.TextColor(p.muted))
					})
					more.OnClick(func() { a.open(route{page: pageBrowse, id: morePage}) })
				}
			})
			if len(sec.Tracks) > 0 {
				limit := min(len(sec.Tracks), 3)
				ui.Column().Style(style.Gap(10)).Children(func() {
					for i := range limit {
						a.homeTrackCard(sec.Tracks, i)
					}
				})
			} else if sec.Empty != "" {
				ui.Text(sec.Empty).Style(style.FontSize(13), style.TextColor(p.muted), style.Padding(6, 0, 0, 0))
			}
		})
	}
	ui.Box().Style(
		style.Columns(style.Repeat(2, style.Fr(1))),
		style.GapX(28), style.Align(style.Start),
		style.Margin(4, 12, 12, 12),
	).Children(func() {
		buildCol(left, "left")
		buildCol(right, "right")
	})
}

// homeTrackGrid renders a single Home track section in a 2-column grid of 56pt cards.
func (a *app) homeTrackGrid(tracks []music.Track) {
	ui.Box().Style(
		style.Columns(style.Repeat(2, style.Fr(1))),
		style.GapX(28), style.GapY(14),
		style.Margin(0, 12, 12, 12),
	).Children(func() {
		for i := range tracks {
			a.homeTrackCard(tracks, i)
		}
	})
}

// homeTrackCard is a compact Home track card with a 56×56pt cover, single-line title,
// and clickable Peek artist link.
func (a *app) homeTrackCard(tracks []music.Track, i int) {
	p := a.pal
	tr := &tracks[i]
	playing := ui.NewMemo(func() bool {
		return sameTrack(a.ps.track.Get(), tr)
	})
	card := ui.ButtonBase().Key(tr.ID).Style(
		style.Align(style.Center), style.Gap(12), style.Padding(6), style.Radius(10),
		style.Background(func() style.Color {
			if playing.Get() {
				return p.chip
			}
			return style.Transparent
		}),
		style.Hover(style.Background(p.hover)),
		hoverColor120,
	).FocusRing(false).Label(tr.Name).ContextMenu(a.songItems(tr, ""))
	card.Children(func() {
		ui.Box().Style(style.Width(56), style.Height(56), style.Radius(8), style.NoShrink(true)).Children(func() {
			a.coverFillFallback(tr.Album.ImageURL, tr.Name, 96, 8)
		})
		ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Gap(4)).Children(func() {
			ui.Text(tr.Name).Style(
				style.FontSize(15),
				style.FontWeight(func() style.Weight {
					if playing.Get() {
						return 600
					}
					return 500
				}),
				style.TextColor(p.text), style.SingleLine(true),
			)
			if len(tr.Artists) > 0 {
				a.artistLinksPeek(tr, p.muted, p.text).Style(style.FontSize(12), style.SingleLine(true), style.Shrink(1), style.MinWidth(0))
			}
		})
	})
	card.OnClick(func() {
		if !tr.Unavailable {
			a.pl.PlayTrack(tracks, i)
		}
	})
}

// cardRow is a row of a section's cards, which keep their 5 columns whatever
// the number in the last row.
func (a *app) cardRow(sec *music.Section, r browseRow, cols int) {
	ui.Box().Style(style.Columns(style.Repeat(cols, style.Fr(1))), style.GapX(cardColGap), style.Margin(0, 12, cardRowGap, 12)).Children(func() {
		for i := r.from; i < r.to; i++ {
			switch r.kind {
			case rowAlbums:
				a.albumCard(&sec.Albums[i])
			case rowArtists:
				a.artistCard(&sec.Artists[i])
			case rowPlaylists:
				a.playlistCard(&sec.Playlists[i])
			case rowShows:
				a.showCard(&sec.Shows[i])
			case rowStations:
				a.stationCard(&sec.Stations[i])
			case rowLinks:
				l := &sec.Links[i]
				page := l.Page
				a.coverCard(l.Title, l.ImageURL, l.Subtitle, nil, func() {
					a.open(route{page: pageBrowse, id: page})
				}).Key(page)
			}
		}
	})
}

// sectionOf finds the section a section's page shows.
func (a *app) sectionOf(r route) *music.Section {
	page := a.library.home
	if r.id != "" {
		if d := a.library.browses[r.id]; d != nil {
			page = d.page
		}
	}
	at, err := strconv.Atoi(r.query)
	if page == nil || err != nil || at < 0 || at >= len(page.Sections) {
		return nil
	}
	return &page.Sections[at]
}

// sectionPage lists the tracks of a section the feature card shows only a few
// of. It's headed as the card is: the day over the first cover's colors, and
// the day's date over the title.
func (a *app) sectionPage() {
	c := ui.Current()
	r := a.route.Peek()
	lib := a.library
	now := c.Now()
	ui.Dynamic(func() {
		lib.homeRev.Get()
		lib.pageRev.Get()
		sec := a.sectionOf(r)
		if sec == nil {
			a.centered(T("This page is gone"), nil)
			return
		}
		p := a.pal
		title := sec.PageTitle
		if title == "" {
			title = sec.Title
		}
		about := i18n.Songs(len(sec.Tracks))
		if sec.Subtitle != "" {
			about += " · " + sec.Subtitle
		}
		a.trackRows(sec.Tracks, true, func() {
			ui.Row().Style(style.Gap(28), style.Align(style.End), style.Padding(0, 0, 26, 0)).Children(func() {
				a.dayCover(sec.Tracks, now)
				ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Gap(8)).Children(func() {
					ui.Text(i18n.Today(now)).Style(style.FontSize(12), style.FontWeight(600), style.LetterSpacing(0.3), style.TextColor(p.muted), style.MaxLines(1))
					ui.Text(title).Style(style.FontSize(30), style.FontWeight(800), style.LetterSpacing(-0.6), style.MaxLines(2), style.LineHeight(1.2))
					ui.Text(about).Style(style.FontSize(13), style.TextColor(p.muted), style.MaxLines(2))
					ui.Row().Style(style.Gap(10), style.Margin(8, 0, 0, 0)).Children(func() { a.playButtons(sec.Tracks) })
				})
			})
		})
	})
}
