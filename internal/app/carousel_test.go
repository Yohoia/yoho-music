package app

import (
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/music"
)

// wrapDelta wraps indices symmetrically on a ring and coverflowPose scales,
// dims, and layers flanking slides monotonically with distance from center.
func TestCoverflowPoseAndWrapMath(t *testing.T) {
	if got := wrapDelta(5, 0, 6); got != -1 {
		t.Fatalf("wrapDelta(5, 0, 6) = %v, want -1", got)
	}
	if got := wrapDelta(0, 5, 6); got != 1 {
		t.Fatalf("wrapDelta(0, 5, 6) = %v, want 1", got)
	}
	if got := wrapDelta(0, -1, 6); got != 1 {
		t.Fatalf("wrapDelta(0, -1, 6) = %v, want 1", got)
	}

	tx0, _, sc0, op0, z0 := coverflowPose(0, 240, 2.5)
	tx1, _, sc1, op1, z1 := coverflowPose(1, 240, 2.5)
	txL, _, scL, opL, zL := coverflowPose(-1, 240, 2.5)
	tx2, _, sc2, op2, z2 := coverflowPose(2, 240, 2.5)
	_, _, _, opFar, _ := coverflowPose(2.6, 240, 2.5)
	if tx0 != 0 || sc0 != 1 || op0 != 1 {
		t.Fatalf("center pose = (tx=%v sc=%v op=%v), want (0, 1, 1)", tx0, sc0, op0)
	}
	if math.Abs(float64(tx1+txL)) > 0.01 || sc1 != scL || op1 != opL || z1 != zL {
		t.Fatalf("left/right symmetry broken: +1=(%v,%v,%v,%d) -1=(%v,%v,%v,%d)", tx1, sc1, op1, z1, txL, scL, opL, zL)
	}
	if !(sc0 > sc1 && sc1 > sc2 && op0 == 1 && op1 == 1 && op2 == 1 && opFar == 0 && z0 > z1 && z1 > z2 && tx2 > tx1) {
		t.Fatalf("depth falloff unexpected: sc=(%v,%v,%v) op=(%v,%v,%v,%v) z=(%d,%d,%d)", sc0, sc1, sc2, op0, op1, op2, opFar, z0, z1, z2)
	}
}

// On the Playlists page with 3+ playlists, clicking a side card or navigation
// arrow brings it to center, clicking the centered card opens it, and the
// settled carousel requests zero idle frames.
func TestPlaylistsPerspectiveCarouselInteraction(t *testing.T) {
	a := newTestApp()
	a.mine = []music.Playlist{
		{ID: "p0", Name: "喜欢的音乐", TrackCount: 461, Owner: "Yoho"},
		{ID: "p1", Name: "2024年歌单", TrackCount: 23, Owner: "Yoho"},
		{ID: "p2", Name: "2025年歌单", TrackCount: 18, Owner: "Yoho"},
		{ID: "p3", Name: "2023年歌单", TrackCount: 12, Owner: "Yoho"},
		{ID: "p4", Name: "2022年歌单", TrackCount: 24, Owner: "Yoho"},
		{ID: "p5", Name: "2021年歌单", TrackCount: 50, Owner: "Yoho"},
	}
	for i := range a.mine {
		pl := a.mine[i]
		a.playlists[pl.ID] = &pl
	}
	a.route.Set(route{page: pagePlaylists, src: "fake"})
	tt := ui.NewTester(a.view, 1200, 800)
	settled(tt)

	// Idle carousel requests no frames.
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("settled perspective carousel requested idle frames")
	}

	// Clicking the right flanking card centers it instead of immediately leaving the page.
	if err := tt.Click("2024年歌单"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if modIdx(a.mineCarouselAt.Peek(), len(a.mine)) != 1 {
		t.Fatalf("active carousel index = %d, want 1", modIdx(a.mineCarouselAt.Peek(), len(a.mine)))
	}
	if a.route.Peek().page != pagePlaylists {
		t.Fatalf("clicking side card navigated to %+v, want pagePlaylists", a.route.Peek())
	}

	// No side arrow buttons are rendered; Left/Right keys navigate slides smoothly.
	if _, ok := tt.Find(T("Next") + " mine"); ok {
		t.Fatal("carousel should not render side arrow buttons")
	}
	tt.Key(0, ui.KeyRight)
	settled(tt)
	if modIdx(a.mineCarouselAt.Peek(), len(a.mine)) != 2 {
		t.Fatalf("after Right key active index = %d, want 2", modIdx(a.mineCarouselAt.Peek(), len(a.mine)))
	}

	// Clicking a pagination dot focuses that playlist directly.
	if err := tt.Click("2022年歌单 5"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if modIdx(a.mineCarouselAt.Peek(), len(a.mine)) != 4 {
		t.Fatalf("after dot click active index = %d, want 4", modIdx(a.mineCarouselAt.Peek(), len(a.mine)))
	}

	// Clicking the now-centered card opens its playlist detail page.
	if err := tt.Click("2022年歌单"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.route.Peek() != (route{page: pagePlaylist, src: "fake", id: "p4"}) {
		t.Fatalf("clicking centered card went to %+v, want playlist p4", a.route.Peek())
	}
}

// Dragging each deck respects its fling limit, and only a horizontal swipe selects another card.
func TestCarouselDragAndSwipe(t *testing.T) {
	for _, tc := range []struct {
		name, firstCard string
		step            float32
		flingLimit      int
		prepare         func(*app) *ui.Signal[int]
	}{
		{"playlists", "First mix", carouselStep, 2, func(a *app) *ui.Signal[int] {
			a.mine = []music.Playlist{
				{ID: "mix1", Name: "First mix"}, {ID: "mix2", Name: "Second mix"}, {ID: "mix3", Name: "Third mix"},
			}
			a.route.Set(route{page: pagePlaylists, src: "fake"})
			return a.mineCarouselAt
		}},
		{"radio", "First station #1", radioDeckStep, 1, func(a *app) *ui.Signal[int] {
			a.home = &music.Browse{Sections: []music.Section{{Stations: []music.Station{
				{ID: "radio1", Name: "First station"}, {ID: "radio2", Name: "Second station"}, {ID: "radio3", Name: "Third station"},
			}}}}
			return a.homeRadioAt
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newTestApp()
			active := tc.prepare(a)
			routeBefore := a.route.Peek()
			tt := ui.NewTester(a.view, 1200, 960)
			settled(tt)
			card, ok := tt.Find(tc.firstCard)
			if !ok {
				t.Fatalf("could not find the front card %q", tc.firstCard)
			}
			center := ui.Point{X: card.X + card.W/2, Y: card.Y + card.H/2}
			end := ui.Point{X: center.X - 2.7*tc.step, Y: center.Y}
			tt.Press(center, 0)
			tt.Advance(16 * time.Millisecond)
			tt.MoveTo(end)
			tt.Release(end)
			settled(tt)
			if got := active.Peek(); got != tc.flingLimit || a.route.Peek() != routeBefore || a.radioStarting.Peek() != "" {
				t.Fatalf("drag selected %d and opened %+v, want %d without activating the card", got, a.route.Peek(), tc.flingLimit)
			}

			tt.Scroll(center, -tc.step, 2*tc.step)
			tt.Advance(150 * time.Millisecond)
			if got := active.Peek(); got != tc.flingLimit {
				t.Fatalf("vertical scroll selected %d, want %d", got, tc.flingLimit)
			}
			tt.Scroll(center, -tc.step, 0)
			tt.Advance(150 * time.Millisecond)
			if got := active.Peek(); got != tc.flingLimit-1 {
				t.Fatalf("horizontal swipe selected %d, want %d", got, tc.flingLimit-1)
			}
		})
	}
}

// With MM_FRAMES set, saves the Playlists perspective carousel in light and dark appearances.
func TestPlaylistsCarouselFrame(t *testing.T) {
	dir := framesDir(t)
	palettes := []struct{ from, to s.Color }{
		{s.RGB(35, 58, 128), s.RGB(215, 92, 138)},
		{s.RGB(186, 132, 232), s.RGB(246, 186, 162)},
		{s.RGB(44, 186, 178), s.RGB(152, 92, 230)},
		{s.RGB(36, 146, 210), s.RGB(242, 162, 74)},
		{s.RGB(22, 42, 82), s.RGB(82, 152, 212)},
		{s.RGB(118, 52, 62), s.RGB(28, 28, 36)},
	}
	for _, tc := range []struct {
		dark bool
		file string
	}{
		{false, "playlists-carousel.png"},
		{true, "playlists-carousel-dark.png"},
	} {
		a := newTestApp()
		a.account = &music.Account{ID: "1", Name: "Yohoia-Xu"}
		names := []string{"Yohoia-Xu喜欢的音乐", "2024年音乐歌单", "2025年音乐歌单", "2023年音乐歌单", "2022年音乐歌单", "2021年音乐歌单"}
		counts := []int{461, 23, 18, 1, 24, 50}
		for i, name := range names {
			url := fmt.Sprintf("cover:pl-%d", i)
			giveCover(a, url, coverImage(palettes[i].from, palettes[i].to))
			a.mine = append(a.mine, music.Playlist{ID: fmt.Sprintf("m%d", i), Name: name, ImageURL: url, TrackCount: counts[i], Owner: "Yohoia-Xu", Mine: true})
		}
		for i := range 4 {
			url := fmt.Sprintf("cover:pl-%d", (i+2)%len(palettes))
			a.saved = append(a.saved, music.Playlist{ID: fmt.Sprintf("s%d", i), Name: fmt.Sprintf("收藏精选 %d", i+1), ImageURL: url, TrackCount: 30 + i*7, Owner: "云音乐", Saved: true})
		}
		a.route.Set(route{page: pagePlaylists, src: "fake"})
		tt := ui.NewTester(a.view, 1200, 820)
		tt.SetDark(tc.dark)
		settled(tt)
		saveFrame(t, dir, tc.file, tt.Image())
	}
}
