package app

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/music"
)

// Hovering a card in the Home link accordion expands it wider than its siblings,
// clicking it opens its browse page, and settling requests zero idle frames.
func TestHomeLinkAccordionHoverAndClick(t *testing.T) {
	a, ch, asked := browseApp()
	a.home = &music.Browse{Sections: []music.Section{
		{
			Title: "为你推荐",
			Links: []music.Link{
				{Title: "每日推荐", Subtitle: "每天更新，为你推荐好音乐", Page: "daily"},
				{Title: "私人雷达", Subtitle: "发现属于你的音乐", Page: "radar"},
				{Title: "个性化歌单", Subtitle: "网易云为你推荐的歌单", Page: "personalized"},
			},
		},
	}}
	tt := ui.NewTester(a.view, 1200, 800)
	settled(tt)

	// At rest, all 3 accordion posters share equal widths and ask for no idle frames.
	r0, ok0 := tt.Find("每日推荐")
	r1, ok1 := tt.Find("私人雷达")
	r2, ok2 := tt.Find("个性化歌单")
	if !ok0 || !ok1 || !ok2 {
		t.Fatalf("missing accordion cards: ok=(%v,%v,%v)", ok0, ok1, ok2)
	}
	if r0.W < 240 || r1.W < 240 || r2.W < 240 {
		t.Fatalf("expected full-width 3-column accordion cards, got widths (%.1f, %.1f, %.1f)", r0.W, r1.W, r2.W)
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("idle Home link accordion requested frames")
	}

	// Hovering the middle card widens it beyond its siblings.
	if err := tt.Hover("私人雷达"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	h0, _ := tt.Find("每日推荐")
	h1, _ := tt.Find("私人雷达")
	if h1.W <= h0.W+40 {
		t.Fatalf("hovered accordion card did not expand: hovered=%.1f sibling=%.1f", h1.W, h0.W)
	}

	// Clicking opens the target browse page.
	if err := tt.Click("私人雷达"); err != nil {
		t.Fatal(err)
	}
	if a.route.Peek() != (route{page: pageBrowse, src: "fake", id: "radar"}) {
		t.Fatalf("clicked accordion card opened %+v, want radar", a.route.Peek())
	}
	if got := wait(t, asked, "radar browse"); got != "radar" {
		t.Fatalf("asked for %q, want radar", got)
	}
	runPost(t, ch)
}

// Home hoists Personal Roaming stations into the first section as a skiper48
// swipeable card-stack hero, removes the lower duplicate section, lets mode
// chips or peeking cards flip the stack, starts playback on click, and stays
// idle at rest.
func TestHomeStationModeCardsPlayAndToggle(t *testing.T) {
	asked := make(chan string, 4)
	a := newTestApp()
	ch := posts(a)
	without(a, "isLiked")
	a.account = &music.Account{ID: "1"}
	fake(a).stationNext = func(id string) ([]music.Track, error) {
		asked <- id
		return sourced(song("1", "晴天"), song("2", "七里香")), nil
	}
	tt := ui.NewTester(a.view, 1200, 960)
	tt.Frame()
	if _, ok := tt.Find(T("Radio")); !ok {
		t.Fatal("the top navigation should offer Radio when Home has no stations")
	}
	a.home = &music.Browse{Sections: []music.Section{
		{
			Title: "我的音乐",
			Links: []music.Link{
				{Title: "最近一周", Subtitle: "听歌排行", Page: "week"},
				{Title: "所有时间", Subtitle: "听歌排行", Page: "all"},
			},
		},
		{
			Title: "为你推荐",
			Links: []music.Link{
				{Title: "每日推荐", Subtitle: "每天更新", Page: "daily"},
				{Title: "私人雷达", Subtitle: "发现属于你的音乐", Page: "radar"},
				{Title: "个性化歌单", Subtitle: "为你推荐", Page: "personalized"},
			},
		},
		{
			Title: "私人漫游",
			Stations: []music.Station{
				{ID: "roam", Name: "私人漫游", Description: "随心听，持续推荐你可能喜欢的音乐"},
				{ID: "familiar", Name: "熟悉的歌", Description: "回到熟悉的旋律"},
				{ID: "discover", Name: "新发现", Description: "探索还没听过的音乐"},
			},
		},
	}}
	bump(a.homeRev)
	settled(tt)
	if _, ok := tt.Find(T("Radio")); ok {
		t.Fatal("Home already shows the stations, but the top navigation still links to Radio")
	}

	// The hoisted radio swipe hero sits ABOVE the "我的音乐 · 为你推荐" deck,
	// and no duplicate stations section remains underneath.
	radioPlay, okRadio := tt.Find("Start Listening")
	weekCard, okWeek := tt.Find("最近一周")
	if !okRadio || !okWeek {
		t.Fatalf("missing hoisted radio hero or deck: ok=(%v,%v)", okRadio, okWeek)
	}
	if radioPlay.Y >= weekCard.Y {
		t.Fatalf("expected radio swipe hero above 我的音乐 deck: radio.Y=%.1f week.Y=%.1f", radioPlay.Y, weekCard.Y)
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("idle Home radio swipe hero requested frames")
	}

	// Clicking the mode chip flips the skiper48 stack to "熟悉的歌".
	if err := tt.Click("熟悉的歌"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if modIdx(a.homeRadioAt.Peek(), 3) != 1 {
		t.Fatalf("front station index = %d, want 1", modIdx(a.homeRadioAt.Peek(), 3))
	}

	// Clicking Start Listening tunes into the now-front "熟悉的歌" station.
	if err := tt.Click("Start Listening"); err != nil {
		t.Fatal(err)
	}
	if got := wait(t, asked, "station start"); got != "familiar" {
		t.Fatalf("started station %q, want familiar", got)
	}
	until(t, ch, func() bool { return a.pl.Radio() != "" })
	if a.pl.Radio() != radioName("fake", &a.home.Sections[2].Stations[1]) {
		t.Fatalf("active radio = %q, want familiar", a.pl.Radio())
	}
}

// With MM_FRAMES set, saves the redesigned Home accordion + station mode cards in light and dark appearances.
func TestHomeAccordionAndStationsFrame(t *testing.T) {
	dir := framesDir(t)
	covers := []struct {
		url      string
		from, to s.Color
	}{
		{"cover:rec-0", s.RGB(62, 68, 84), s.RGB(156, 162, 174)},
		{"cover:rec-1", s.RGB(214, 128, 176), s.RGB(94, 86, 178)},
		{"cover:rec-2", s.RGB(18, 42, 96), s.RGB(68, 146, 212)},
		{"cover:st-0", s.RGB(204, 146, 118), s.RGB(118, 84, 72)},
		{"cover:st-1", s.RGB(38, 38, 44), s.RGB(132, 132, 142)},
		{"cover:st-2", s.RGB(224, 96, 62), s.RGB(72, 34, 68)},
	}
	for _, tc := range []struct {
		dark bool
		file string
	}{
		{false, "home-cards.png"},
		{true, "home-cards-dark.png"},
	} {
		a := newTestApp()
		a.account = &music.Account{ID: "1", Name: "Yohoia-Xu"}
		for _, cv := range covers {
			giveCover(a, cv.url, coverImage(cv.from, cv.to))
		}
		a.home = &music.Browse{Sections: []music.Section{
			{
				Title: "为你推荐",
				Links: []music.Link{
					{Title: "每日推荐", Subtitle: "每天更新，为你推荐好音乐", ImageURL: "cover:rec-0", Page: "daily"},
					{Title: "私人雷达", Subtitle: "发现属于你的音乐", ImageURL: "cover:rec-1", Page: "radar"},
					{Title: "个性化歌单", Subtitle: "网易云为你推荐的歌单", ImageURL: "cover:rec-2", Page: "personalized"},
				},
			},
			{
				Title: "私人漫游",
				Stations: []music.Station{
					{ID: "roam", Name: "私人漫游", Description: "随心听，持续推荐你可能喜欢的音乐", ImageURL: "cover:st-0"},
					{ID: "familiar", Name: "熟悉的歌", Description: "回到熟悉的旋律，重温单曲循环", ImageURL: "cover:st-1"},
					{ID: "discover", Name: "新发现", Description: "探索还没听过的宝藏音乐", ImageURL: "cover:st-2"},
				},
			},
		}}
		a.route.Set(route{page: pageHome, src: "fake"})
		tt := ui.NewTester(a.view, 1200, 960)
		tt.SetDark(tc.dark)
		settled(tt)
		saveFrame(t, dir, tc.file, tt.Image())
		_ = fmt.Sprint()
	}
}

// Two consecutive Home link sections ("我的音乐" + "为你推荐") merge into one
// skiper23 Minimal Card Expand deck: clicking "..." expands a card to full width
// above a compact bottom strip, clicking a bottom mini card swaps it into the
// hero slot, Esc/Close collapses back to the 2-row bento grid, and clicking the
// hero opens its browse page.
func TestHomePairedLinkExpandDeck(t *testing.T) {
	a, ch, asked := browseApp()
	a.home = &music.Browse{Sections: []music.Section{
		{
			Title: "我的音乐",
			Links: []music.Link{
				{Title: "最近一周", Subtitle: "听歌排行", Page: "week"},
				{Title: "所有时间", Subtitle: "听歌排行", Page: "all"},
			},
		},
		{
			Title: "为你推荐",
			Links: []music.Link{
				{Title: "每日推荐", Subtitle: "每天更新，为你推荐好音乐", Page: "daily"},
				{Title: "私人雷达", Subtitle: "发现属于你的音乐", Page: "radar"},
				{Title: "个性化歌单", Subtitle: "网易云为你推荐的歌单", Page: "personalized"},
			},
		},
	}}
	tt := ui.NewTester(a.view, 1200, 900)
	settled(tt)

	// Resting 2+3 bento layout: top row has 2 wider cards, bottom row has 3 cards, 0 idle frames.
	wWeek, ok1 := tt.Find("最近一周")
	wDaily, ok2 := tt.Find("每日推荐")
	if !ok1 || !ok2 {
		t.Fatalf("missing deck cards: ok=(%v,%v)", ok1, ok2)
	}
	if wWeek.W <= wDaily.W+40 || wDaily.Y <= wWeek.Y+100 {
		t.Fatalf("unexpected resting 2+3 bento layout: week=%+v daily=%+v", wWeek, wDaily)
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("idle paired link deck requested frames")
	}

	// Clicking "..." on 每日推荐 morphs it into a full-width top hero above the 4 mini cards.
	if err := tt.Click(T("More") + " 每日推荐"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	heroDaily, _ := tt.Find("每日推荐")
	miniWeek, _ := tt.Find("最近一周")
	if heroDaily.W < 800 || heroDaily.Y >= miniWeek.Y || miniWeek.H >= heroDaily.H {
		t.Fatalf("expanded 1+4 morph failed: hero=%+v mini=%+v", heroDaily, miniWeek)
	}

	// Clicking a bottom mini card swaps it smoothly into the top hero slot without leaving Home.
	if err := tt.Click("最近一周"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if a.route.Peek().page != pageHome {
		t.Fatalf("clicking mini card navigated away to %+v", a.route.Peek())
	}
	heroWeek, _ := tt.Find("最近一周")
	miniDaily, _ := tt.Find("每日推荐")
	if heroWeek.W < 800 || heroWeek.Y >= miniDaily.Y {
		t.Fatalf("swapping mini card failed: heroWeek=%+v miniDaily=%+v", heroWeek, miniDaily)
	}

	// Clicking the top-right Close button collapses back to the resting 2+3 grid.
	if err := tt.Click(T("Close") + " 最近一周"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	restWeek, _ := tt.Find("最近一周")
	if restWeek.W > 550 {
		t.Fatalf("collapse failed: week width=%v", restWeek.W)
	}

	// Re-expand and click the hero card itself to open its browse page.
	if err := tt.Click(T("More") + " 私人雷达"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if err := tt.Click("私人雷达"); err != nil {
		t.Fatal(err)
	}
	if a.route.Peek() != (route{page: pageBrowse, src: "fake", id: "radar"}) {
		t.Fatalf("clicking hero opened %+v, want radar", a.route.Peek())
	}
	if got := wait(t, asked, "radar browse"); got != "radar" {
		t.Fatalf("asked %q, want radar", got)
	}
	runPost(t, ch)
}

// With MM_FRAMES set, saves resting (2+3) and expanded (1+4) frames of the
// merged "我的音乐 · 为你推荐" skiper23 deck.
func TestHomePairedDeckFrame(t *testing.T) {
	dir := framesDir(t)
	covers := []struct {
		url      string
		from, to s.Color
	}{
		{"cover:d-0", s.RGB(62, 68, 84), s.RGB(156, 162, 174)},
		{"cover:d-1", s.RGB(214, 128, 176), s.RGB(94, 86, 178)},
		{"cover:d-2", s.RGB(18, 42, 96), s.RGB(68, 146, 212)},
	}
	for _, tc := range []struct {
		expand bool
		dark   bool
		file   string
	}{
		{false, false, "home-deck-rest.png"},
		{true, false, "home-deck-expanded.png"},
		{true, true, "home-deck-expanded-dark.png"},
	} {
		a := newTestApp()
		a.account = &music.Account{ID: "1", Name: "Yohoia-Xu"}
		for _, cv := range covers {
			giveCover(a, cv.url, coverImage(cv.from, cv.to))
		}
		a.home = &music.Browse{Sections: []music.Section{
			{
				Title: "我的音乐",
				Links: []music.Link{
					{Title: "最近一周", Subtitle: "听歌排行", Page: "week"},
					{Title: "所有时间", Subtitle: "听歌排行", Page: "all"},
				},
			},
			{
				Title: "为你推荐",
				Links: []music.Link{
					{Title: "每日推荐", Subtitle: "每天更新，为你推荐好音乐", ImageURL: "cover:d-0", Page: "daily"},
					{Title: "私人雷达", Subtitle: "发现属于你的音乐", ImageURL: "cover:d-1", Page: "radar"},
					{Title: "个性化歌单", Subtitle: "网易云为你推荐的歌单", ImageURL: "cover:d-2", Page: "personalized"},
				},
			},
			{
				Title: "私人漫游",
				Stations: []music.Station{
					{ID: "roam", Name: "私人漫游", Description: "随心听，持续推荐你可能喜欢的音乐"},
					{ID: "familiar", Name: "熟悉的歌", Description: "回到熟悉的旋律"},
					{ID: "discover", Name: "新发现", Description: "探索还没听过的音乐"},
				},
			},
		}}
		a.route.Set(route{page: pageHome, src: "fake"})
		tt := ui.NewTester(a.view, 1200, 860)
		tt.SetDark(tc.dark)
		settled(tt)
		if tc.expand {
			_ = tt.Click(T("More") + " 私人雷达")
			settled(tt)
		}
		saveFrame(t, dir, tc.file, tt.Image())
	}
}

// Home playlist sections with 3+ items render in the skiper52 strip-to-square
// ExpandOnHover row: one active panel is a 1:1 square while siblings are narrow
// vertical strips, hovering a strip smoothly expands it into the square and
// keeps it active, clicking the active square opens its playlist, and idle
// frames stay at zero.
func TestHomePlaylistSkiper52Expand(t *testing.T) {
	a := newTestApp()
	playlists := make([]music.Playlist, 8)
	for i := range playlists {
		pl := music.Playlist{
			ID:         fmt.Sprintf("rec-%d", i),
			Name:       fmt.Sprintf("推荐歌单 %d", i+1),
			TrackCount: 20 + i*5,
			Owner:      "网易云音乐",
		}
		playlists[i] = pl
		a.playlists[pl.ID] = &pl
	}
	a.home = &music.Browse{Sections: []music.Section{
		{Title: "推荐歌单", Playlists: playlists},
	}}
	tt := ui.NewTester(a.view, 1200, 800)
	settled(tt)

	// Default active panel is index 1 (1:1 square); index 0 and index 4 are narrow vertical strips.
	p0, ok0 := tt.Find("推荐歌单 1")
	p1, ok1 := tt.Find("推荐歌单 2")
	p4, ok4 := tt.Find("推荐歌单 5")
	if !ok0 || !ok1 || !ok4 {
		t.Fatalf("missing playlist panels: ok=(%v,%v,%v)", ok0, ok1, ok4)
	}
	// Active panel is roughly square (W ≈ H), while inactive strips are much narrower than tall.
	if p1.W < p1.H-10 || p1.W > p1.H+10 {
		t.Fatalf("active panel should be ~1:1 square, got %.1f×%.1f", p1.W, p1.H)
	}
	if p0.W >= p1.W*0.5 || p4.W >= p1.W*0.5 {
		t.Fatalf("inactive strips should be narrow vertical slices: p0.W=%.1f p4.W=%.1f active.W=%.1f", p0.W, p4.W, p1.W)
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("idle Home playlist expand row requested frames")
	}

	// Hovering strip #5 expands it into the 1:1 square and collapses #2 into a strip.
	if err := tt.Hover("推荐歌单 5"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	p1After, _ := tt.Find("推荐歌单 2")
	p4After, _ := tt.Find("推荐歌单 5")
	if p4After.W < p4After.H-10 || p1After.W >= p4After.W*0.5 {
		t.Fatalf("hover did not morph #5 into square and #2 into strip: #2=%.1f×%.1f #5=%.1f×%.1f", p1After.W, p1After.H, p4After.W, p4After.H)
	}

	// Clicking the active expanded square opens its playlist detail page.
	if err := tt.Click("推荐歌单 5"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.route.Peek() != (route{page: pagePlaylist, src: "fake", id: "rec-4"}) {
		t.Fatalf("clicking expanded square went to %+v, want rec-4", a.route.Peek())
	}
}

// With MM_FRAMES set, saves the skiper52 strip-to-square Home Recommended
// Playlists section in light and dark appearances.
func TestHomePlaylistExpandFrame(t *testing.T) {
	dir := framesDir(t)
	palettes := []struct{ from, to s.Color }{
		{s.RGB(28, 44, 78), s.RGB(92, 168, 224)},
		{s.RGB(214, 92, 146), s.RGB(66, 52, 148)},
		{s.RGB(38, 128, 118), s.RGB(184, 212, 132)},
		{s.RGB(186, 86, 48), s.RGB(52, 28, 38)},
		{s.RGB(62, 68, 84), s.RGB(168, 174, 192)},
		{s.RGB(134, 62, 196), s.RGB(242, 152, 186)},
		{s.RGB(24, 92, 128), s.RGB(238, 194, 92)},
		{s.RGB(92, 48, 56), s.RGB(26, 26, 34)},
	}
	names := []string{
		"深夜emo说唱",
		"伤感说唱｜不要再为他鼻酸了",
		"华语R&B微醺歌单",
		"写代码专用纯音乐",
		"车载重低音精选",
		"复古港风黄金年代",
		"日系CityPop漫步",
		"独立摇滚现场合集",
	}
	for _, tc := range []struct {
		dark bool
		file string
	}{
		{false, "home-playlists-expand.png"},
		{true, "home-playlists-expand-dark.png"},
	} {
		a := newTestApp()
		a.account = &music.Account{ID: "1", Name: "Yohoia-Xu"}
		var pls []music.Playlist
		for i, name := range names {
			url := fmt.Sprintf("cover:hp-%d", i)
			giveCover(a, url, coverImage(palettes[i].from, palettes[i].to))
			pls = append(pls, music.Playlist{ID: fmt.Sprintf("hp-%d", i), Name: name, ImageURL: url, TrackCount: 36 + i*9, Owner: "网易云音乐"})
		}
		a.home = &music.Browse{Sections: []music.Section{
			{Title: "推荐歌单", Playlists: pls, MorePage: "playlists"},
		}}
		a.route.Set(route{page: pageHome, src: "fake"})
		tt := ui.NewTester(a.view, 1200, 760)
		tt.SetDark(tc.dark)
		settled(tt)
		saveFrame(t, dir, tc.file, tt.Image())
	}
}
