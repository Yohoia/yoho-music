package app

import (
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/i18n"
	"yoho-music/internal/music"
)

func sampleCharts(withSub bool) []music.Playlist {
	names := []string{
		"飙升榜", "新歌榜", "原创榜", "热歌榜", "古典榜",
		"电音榜", "中文说唱榜", "欧美新歌榜", "小天才手表热歌榜", "实时分享榜",
		"全球说唱榜", "潮流风向榜", "音乐合伙人推荐榜", "音乐合伙人热歌榜", "音乐合伙人留名榜",
	}
	pls := make([]music.Playlist, len(names))
	for i, name := range names {
		pl := music.Playlist{
			ID:       fmt.Sprintf("chart-%d", i+1),
			Name:     name,
			ImageURL: fmt.Sprintf("cover:%d", i%6),
		}
		if withSub {
			pl.Owner = "网易云音乐"
			pl.TrackCount = 100 + i*10
		}
		pls[i] = pl
	}
	return pls
}

// Multi-row 5-column card grids on Browse (charts, artists, albums) and
// ScrollView pages (playlists, saved albums, search artists) reserve full
// cover + title/subtitle/more height plus 24pt vertical row gap so lower rows
// never overlap upper rows.
// Regression: browseRows used ui.List without RowStyle(Width(Fill)), so MyGo's
// virtual list measured each cardRow at its intrinsic text width instead of the
// full row width, collapsing AspectRatio(1) covers during measurement and
// placing row 2 directly on top of row 1's titles and overhanging play badge.
func TestMultiRowFiveColumnGridsDoNotOverlap(t *testing.T) {
	checkThreeRows := func(t *testing.T, tt *ui.Tester, names []string, minBelowCover float32) {
		t.Helper()
		var rows [3]ui.Rect
		for rowIdx := range 3 {
			first, ok := tt.Find(names[rowIdx*5])
			if !ok {
				t.Fatalf("row %d card %q not found", rowIdx+1, names[rowIdx*5])
			}
			last, ok := tt.Find(names[rowIdx*5+4])
			if !ok {
				t.Fatalf("row %d card %q not found", rowIdx+1, names[rowIdx*5+4])
			}
			if math.Abs(float64(first.Y-last.Y)) > 1 {
				t.Fatalf("row %d cards misaligned: first=%+v last=%+v", rowIdx+1, first, last)
			}
			if math.Abs(float64(first.W-first.H)) > 1.5 {
				t.Fatalf("row %d cover not square: %+v", rowIdx+1, first)
			}
			if first.W < 100 {
				t.Fatalf("row %d cover unexpectedly narrow: %+v", rowIdx+1, first)
			}
			rows[rowIdx] = first
		}
		for r := range 2 {
			// Gap between row r's cover bottom and row r+1's cover top must cover:
			// cover-to-text gap (10) + title/subtitle/more text block + cardRowGap (24).
			belowCover := rows[r+1].Y - (rows[r].Y + rows[r].H)
			if belowCover < minBelowCover {
				t.Fatalf("row %d overlapped row %d: row%d=%+v row%d=%+v belowCover=%.1f want>=%.1f",
					r+2, r+1, r+1, rows[r], r+2, rows[r+1], belowCover, minBelowCover)
			}
		}
	}

	t.Run("browse charts without subtitle", func(t *testing.T) {
		a := newTestApp()
		without(a, "isLiked")
		charts := sampleCharts(false)
		a.browses["charts"] = &browseData{
			page: &music.Browse{
				Title:    "排行榜",
				Sections: []music.Section{{Playlists: charts}},
			},
			at: time.Now(),
		}
		a.route.Set(route{page: pageBrowse, src: "fake", id: "charts"})
		tt := ui.NewTester(a.view, 1280, 1000)
		settled(tt)

		names := make([]string, len(charts))
		for i, c := range charts {
			names[i] = c.Name
		}
		// cover-to-text gap (10) + title (~16) + gap (3) + more row (22) + cardRowGap (24) = ~75pt.
		checkThreeRows(t, tt, names, 70)

		// Verify resizing the window keeps all 3 rows properly spaced.
		tt.Resize(1040, 1000)
		settled(tt)
		checkThreeRows(t, tt, names, 70)
	})

	t.Run("browse charts with subtitle", func(t *testing.T) {
		a := newTestApp()
		without(a, "isLiked")
		charts := sampleCharts(true)
		a.browses["charts"] = &browseData{
			page: &music.Browse{
				Title:    "排行榜",
				Sections: []music.Section{{Playlists: charts}},
			},
			at: time.Now(),
		}
		a.route.Set(route{page: pageBrowse, src: "fake", id: "charts"})
		tt := ui.NewTester(a.view, 1280, 1000)
		settled(tt)

		names := make([]string, len(charts))
		for i, c := range charts {
			names[i] = c.Name
		}
		checkThreeRows(t, tt, names, 70)
	})

	t.Run("browse artists multi-row", func(t *testing.T) {
		a := newTestApp()
		artists := make([]music.Artist, 15)
		names := make([]string, 15)
		for i := range artists {
			names[i] = fmt.Sprintf("歌手 %d", i+1)
			artists[i] = music.Artist{ID: fmt.Sprintf("ar-%d", i+1), Name: names[i]}
		}
		a.browses["artists"] = &browseData{
			page: &music.Browse{
				Title:    "热门歌手",
				Sections: []music.Section{{Artists: artists}},
			},
			at: time.Now(),
		}
		a.route.Set(route{page: pageBrowse, src: "fake", id: "artists"})
		tt := ui.NewTester(a.view, 1280, 1000)
		settled(tt)

		var rows [3]ui.Rect
		for rowIdx := range 3 {
			first, ok := tt.Find(names[rowIdx*5])
			if !ok {
				t.Fatalf("browse artist row %d not found", rowIdx+1)
			}
			last, ok := tt.Find(names[rowIdx*5+4])
			if !ok {
				t.Fatalf("browse artist row %d last not found", rowIdx+1)
			}
			if math.Abs(float64(first.Y-last.Y)) > 1 {
				t.Fatalf("browse artist row %d misaligned: %+v %+v", rowIdx+1, first, last)
			}
			rows[rowIdx] = first
		}
		for rowIdx := range 2 {
			gap := rows[rowIdx+1].Y - (rows[rowIdx].Y + rows[rowIdx].H)
			if gap < cardRowGap-1 {
				t.Fatalf("browse artist row %d overlapped row %d: gap=%.1f", rowIdx+2, rowIdx+1, gap)
			}
		}
	})

	t.Run("playlists page", func(t *testing.T) {
		a := newTestApp()
		charts := sampleCharts(true)
		a.mine = charts
		a.route.Set(route{page: pagePlaylists, src: "fake"})
		tt := ui.NewTester(a.view, 1280, 1000)
		settled(tt)

		// Playlists with 3+ items render in the forward-perspective coverflow carousel:
		// item 0 centered, item 1 to its right, and the last item wrapped to its left.
		center, ok0 := tt.Find(charts[0].Name)
		right, ok1 := tt.Find(charts[1].Name)
		left, okL := tt.Find(charts[len(charts)-1].Name)
		if !ok0 || !ok1 || !okL {
			t.Fatalf("expected center/left/right carousel cards to be visible: ok=(%v,%v,%v)", ok0, okL, ok1)
		}
		if !(left.X < center.X && center.X < right.X) {
			t.Fatalf("unexpected carousel order: left.X=%.1f center.X=%.1f right.X=%.1f", left.X, center.X, right.X)
		}
	})

	t.Run("saved albums page", func(t *testing.T) {
		a := newTestApp()
		albums := make([]music.Album, 15)
		names := make([]string, 15)
		for i := range albums {
			names[i] = fmt.Sprintf("专辑 %d", i+1)
			albums[i] = music.Album{
				ID:       fmt.Sprintf("al-%d", i+1),
				Name:     names[i],
				Artists:  []music.Artist{{Name: "歌手"}},
				Released: "2026",
			}
		}
		a.savedAlbums = albums
		a.savedAlbumsPaged.loaded = true
		a.route.Set(route{page: pageSavedAlbums, src: "fake"})
		tt := ui.NewTester(a.view, 1280, 1000)
		settled(tt)

		checkThreeRows(t, tt, names, 70)
	})

	t.Run("search artists grid", func(t *testing.T) {
		a := newTestApp()
		artists := make([]music.Artist, 15)
		names := make([]string, 15)
		for i := range artists {
			names[i] = fmt.Sprintf("歌手 %d", i+1)
			artists[i] = music.Artist{ID: fmt.Sprintf("ar-%d", i+1), Name: names[i]}
		}
		r := route{page: pageSearch, src: "fake", query: "test", kind: music.SearchArtists}
		a.searches[r] = &searchData{
			res:  music.SearchResult{Artists: artists},
			page: paged{loaded: true},
		}
		a.route.Set(r)
		tt := ui.NewTester(a.view, 1280, 1000)
		settled(tt)

		var rows [3]ui.Rect
		for rowIdx := range 3 {
			first, ok := tt.Find(names[rowIdx*5])
			if !ok {
				t.Fatalf("artist row %d not found", rowIdx+1)
			}
			last, ok := tt.Find(names[rowIdx*5+4])
			if !ok {
				t.Fatalf("artist row %d last not found", rowIdx+1)
			}
			if math.Abs(float64(first.Y-last.Y)) > 1 {
				t.Fatalf("artist row %d misaligned: %+v %+v", rowIdx+1, first, last)
			}
			rows[rowIdx] = first
		}
		for rowIdx := range 2 {
			gap := rows[rowIdx+1].Y - (rows[rowIdx].Y + rows[rowIdx].H)
			if gap < cardRowGap-1 {
				t.Fatalf("artist row %d overlapped row %d: gap=%.1f", rowIdx+2, rowIdx+1, gap)
			}
		}
	})
}

// The top-left masthead always displays the English "Yoho Music" wordmark and
// an English source subtitle even under zh-CN or Chinese-named plugins.
func TestTopLeftHeaderStaysEnglish(t *testing.T) {
	prevLang := i18n.Language()
	i18n.SetLanguage(i18n.Chinese)
	t.Cleanup(func() { i18n.SetLanguage(prevLang) })

	t.Run("local music under zh-CN", func(t *testing.T) {
		a := localApp(t)
		tt := ui.NewTester(a.view, 1200, 800)
		settled(tt)
		if !tt.HasText("Yoho Music") {
			t.Fatalf("missing Yoho Music wordmark: %q", tt.Texts())
		}
		if !tt.HasText("Local Music") {
			t.Fatalf("missing English Local Music subtitle: %q", tt.Texts())
		}
		if tt.HasText("本地音乐") {
			t.Fatalf("Chinese Local Music leaked into top-left header: %q", tt.Texts())
		}
	})

	t.Run("netease plugin under zh-CN", func(t *testing.T) {
		a := newTestApp()
		netease := newFakeSource("yoho-netease")
		netease.info.Name = "网易云音乐"
		netease.info.Navigation = []music.NavItem{
			{Title: "发现音乐", Builtin: "home"},
			{Title: "排行榜", Page: "charts", Icon: "chart"},
		}
		lib := addFake(a, netease)
		lib.account = &music.Account{ID: "1", Name: "Yoho"}
		lib.accountAsked = true
		a.activate(lib)
		a.route.Set(route{page: pageHome, src: lib.id})
		tt := ui.NewTester(a.view, 1200, 800)
		settled(tt)

		if !tt.HasText("Yoho Music") {
			t.Fatalf("missing Yoho Music wordmark on plugin source: %q", tt.Texts())
		}
		if !tt.HasText("NetEase Cloud Music") {
			t.Fatalf("missing English NetEase Cloud Music subtitle: %q", tt.Texts())
		}
		if tt.HasText("网易云音乐") {
			t.Fatalf("Chinese plugin name leaked into top-left header: %q", tt.Texts())
		}
	})

	t.Run("headerSourceName fallbacks", func(t *testing.T) {
		cases := []struct {
			id, name, want string
		}{
			{"yoho-netease", "网易云音乐", "NetEase Cloud Music"},
			{"qqmusic", "QQ音乐", "QQ Music"},
			{"kugou", "酷狗音乐", "KuGou Music"},
			{"spotify", "Spotify", "Spotify"},
			{"yoho-indie-fm", "独立电台", "Indie Fm"},
		}
		for _, tc := range cases {
			src := newFakeSource(tc.id)
			src.info.Name = tc.name
			lib := newLibrary(src)
			if got := headerSourceName(lib); got != tc.want {
				t.Errorf("headerSourceName(%q, %q) = %q, want %q", tc.id, tc.name, got, tc.want)
			}
		}
	})
}

// With MM_FRAMES set, saves a 3-row (15-card) Charts (排行榜) browse page with
// a hovered overhanging play badge and the English top-left header under zh-CN.
func TestChartsMultiRowGridFrame(t *testing.T) {
	dir := framesDir(t)
	prevLang := i18n.Language()
	i18n.SetLanguage(i18n.Chinese)
	t.Cleanup(func() { i18n.SetLanguage(prevLang) })

	gradients := [][2]s.Color{
		{s.Hex("#5886f3"), s.Hex("#7ca4fa")},
		{s.Hex("#38b7be"), s.Hex("#5ecdd0")},
		{s.Hex("#cf4a72"), s.Hex("#df6c8b")},
		{s.Hex("#b5644d"), s.Hex("#cf7f5f")},
		{s.Hex("#6b83a4"), s.Hex("#889ebb")},
		{s.Hex("#4cc351"), s.Hex("#8fd886")},
	}

	for _, dark := range []bool{false, true} {
		a := newTestApp()
		netease := newFakeSource("yoho-netease")
		netease.info.Name = "网易云音乐"
		netease.info.Navigation = []music.NavItem{
			{Title: "发现音乐", Builtin: "home"},
			{Title: "私人漫游", Builtin: "stations"},
			{Title: "排行榜", Page: "charts", Icon: "chart"},
			{Title: "我喜欢的音乐", Builtin: "liked"},
			{Title: "我的播客", Builtin: "shows"},
		}
		lib := addFake(a, netease)
		lib.account = &music.Account{ID: "1", Name: "Yoho"}
		lib.accountAsked = true
		for i, g := range gradients {
			giveCover(a, fmt.Sprintf("cover:%d", i), coverImage(g[0], g[1]))
		}
		charts := sampleCharts(true)
		lib.browses["charts"] = &browseData{
			page: &music.Browse{
				Title:    "排行榜",
				Sections: []music.Section{{Playlists: charts}},
			},
			at: time.Now(),
		}
		a.activate(lib)
		a.route.Set(route{page: pageBrowse, src: lib.id, id: "charts"})

		tt := ui.NewTester(a.view, 1280, 960)
		tt.SetDark(dark)
		settled(tt)
		// Hover card #3 ("原创榜") so the overhanging play badge is visible.
		if r, ok := tt.Find("原创榜"); ok {
			tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			tt.Advance(350 * time.Millisecond)
			tt.Frame()
		}
		name := "charts-grid-light.png"
		if dark {
			name = "charts-grid-dark.png"
		}
		saveFrame(t, dir, name, tt.Image())
	}
}
