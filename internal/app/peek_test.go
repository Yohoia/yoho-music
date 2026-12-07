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

// Clicking an artist in a playlist track row opens the right-side Peek drawer,
// shows a skeleton while loading, toggles Songs/Albums capsules, drills into an
// album with Back history, and expands via Open (↗) to the full detail page.
func TestPeekDrawerArtistDrillAndExpand(t *testing.T) {
	a := newTestApp()
	ch := posts(a)
	without(a, "isLiked")
	artistDone := make(chan struct{})
	fake(a).artist = func(id string) (*music.ArtistPage, error) {
		<-artistDone
		return &music.ArtistPage{
			Artist: music.Artist{ID: id, Name: "MyGO!!!!!"},
			Tracks: []music.Track{song("t1", "詩超絆", "MyGO!!!!!")},
			Albums: []music.Album{{ID: "al1", Name: "迷跡波", Released: "2023-11-01"}},
		}, nil
	}
	fake(a).album = func(id string) (*music.AlbumPage, error) {
		return &music.AlbumPage{
			Album:  music.Album{ID: id, Name: "迷跡波", Artists: []music.Artist{{ID: "ar1", Name: "MyGO!!!!!"}}},
			Tracks: []music.Track{song("t2", "碧天伴走", "MyGO!!!!!")},
		}, nil
	}
	tr := music.Track{
		ID:       "p1",
		Source:   "fake",
		Name:     "迷星叫",
		Artists:  []music.Artist{{ID: "ar1", Name: "MyGO!!!!!"}},
		Album:    music.Album{ID: "al1", Name: "迷跡波"},
		Duration: 210000,
	}
	a.playlists["pl1"] = &music.Playlist{ID: "pl1", Name: "夜间歌单", Tracks: []music.Track{tr}}
	a.open(route{page: pagePlaylist, id: "pl1"})

	tt := ui.NewTester(a.view, 1200, 800)
	settled(tt)

	// Click artist link in the playlist track row.
	r, ok := tt.Find("MyGO!!!!!")
	if !ok {
		t.Fatal("artist link not found in track row")
	}
	tt.ClickAt(ui.Point{X: r.X + 6, Y: r.Y + r.H/2})
	tt.Advance(350 * time.Millisecond)
	tt.Frame()

	if st := a.peek.Peek(); !st.open || st.current.kind != "artist" || st.current.id != "ar1" {
		t.Fatalf("peek did not open for artist: %+v", st)
	}
	if a.pl.Current() != nil {
		t.Fatalf("clicking artist link unexpectedly played %+v", a.pl.Current())
	}
	// While loading, skeleton is shown and songs have not appeared yet.
	if tt.HasText("詩超絆") {
		t.Fatal("artist songs appeared before source answered")
	}

	close(artistDone)
	until(t, ch, func() bool { return a.artists["ar1"] != nil && a.artists["ar1"].page != nil })
	settled(tt)
	if !tt.HasText("詩超絆") {
		t.Fatalf("artist songs missing after load: %q", tt.Texts())
	}

	// Switch to Albums capsule tab and drill into album "迷跡波".
	if err := tt.Click("Albums"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if err := tt.Click("迷跡波"); err != nil {
		t.Fatal(err)
	}
	until(t, ch, func() bool { return a.albums["al1"] != nil && a.albums["al1"].album != nil })
	settled(tt)
	if st := a.peek.Peek(); !st.open || st.current.kind != "album" || st.current.id != "al1" || len(st.history) != 1 {
		t.Fatalf("drill into album left peek state %+v", st)
	}
	if !tt.HasText("碧天伴走") {
		t.Fatalf("drilled album track missing: %q", tt.Texts())
	}

	// Back inside Peek returns to artist without leaving the underlying playlist page.
	if err := tt.Click("Back"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if st := a.peek.Peek(); !st.open || st.current.kind != "artist" || st.current.id != "ar1" || len(st.history) != 0 {
		t.Fatalf("peek back left state %+v", st)
	}
	if a.route.Peek().page != pagePlaylist {
		t.Fatalf("underlying route changed to %+v", a.route.Peek())
	}

	// Expand ↗ closes Peek and navigates to the full artist page.
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	settled(tt)
	if a.peek.Peek().open {
		t.Fatal("peek stayed open after expanding")
	}
	if a.route.Peek() != (route{page: pageArtist, src: "fake", id: "ar1"}) {
		t.Fatalf("expand navigated to %+v", a.route.Peek())
	}
}

// Opening and closing the Peek drawer (via Esc and via clicking the veil) runs
// its push-back depth transition and settles to strictly 0 idle frame requests.
func TestPeekDrawerDismissAndIdleFrameBudget(t *testing.T) {
	a := catalogApp()
	a.open(route{page: pageAlbum, id: "8"})
	tt := ui.NewTester(a.view, 1200, 800)
	settled(tt)

	// Open Peek drawer for preloaded artist "7".
	a.openPeek("fake", "artist", "7", "MyGO!!!!!", "")
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("open Peek drawer requests frames while idle")
	}

	// Esc dismisses Peek and resets the pushed-back main stage cleanly to 0 frames.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.peek.Peek().open {
		t.Fatal("Esc did not close Peek drawer")
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("closing Peek via Esc left frames requested while idle")
	}

	// Clicking the veil outside the drawer also closes Peek cleanly.
	a.openPeek("fake", "album", "8", "迷跡波", "")
	settled(tt)
	if !a.peek.Peek().open {
		t.Fatal("Peek did not reopen")
	}
	tt.ClickAt(ui.Point{X: 100, Y: 400})
	settled(tt)
	if a.peek.Peek().open {
		t.Fatal("clicking veil did not close Peek drawer")
	}
	tt.Advance(time.Second)
	if tt.FrameRequested() {
		t.Fatal("closing Peek via veil left frames requested while idle")
	}
}

// Home renders a 5-column fluid card grid (all 5 cards on one row) and pairs
// two consecutive Home track sections side by side in homePairedTrackColumns.
func TestHomeFiveColumnsAndPairedTrackColumns(t *testing.T) {
	a := newTestApp()
	without(a, "isLiked")
	a.home = &music.Browse{Sections: []music.Section{
		{
			Title: "Albums",
			Albums: []music.Album{
				{ID: "a1", Name: "Album 1"},
				{ID: "a2", Name: "Album 2"},
				{ID: "a3", Name: "Album 3"},
				{ID: "a4", Name: "Album 4"},
				{ID: "a5", Name: "Album 5"},
			},
		},
		{
			Title:    "Trending",
			MorePage: "trending",
			Tracks:   []music.Track{song("t1", "Left Song", "Artist L"), song("t2", "Left 2")},
		},
		{
			Title:    "New Releases",
			MorePage: "new",
			Tracks:   []music.Track{song("t3", "Right Song", "Artist R"), song("t4", "Right 2")},
		},
	}}
	tt := ui.NewTester(a.view, 1200, 900)
	settled(tt)

	// All 5 album cards sit on the same row.
	r1, ok1 := tt.Find("Album 1")
	r5, ok5 := tt.Find("Album 5")
	if !ok1 || !ok5 {
		t.Fatalf("missing 5-column cards: ok1=%v ok5=%v", ok1, ok5)
	}
	if math.Abs(float64(r1.Y-r5.Y)) > 1 {
		t.Fatalf("5 cards wrapped instead of 5 columns: Album 1 Y=%.1f, Album 5 Y=%.1f", r1.Y, r5.Y)
	}

	// Left and right paired track columns sit side by side on the same Y band.
	leftRect, okL := tt.Find("Left Song")
	rightRect, okR := tt.Find("Right Song")
	if !okL || !okR {
		t.Fatalf("missing paired track cards: okL=%v okR=%v", okL, okR)
	}
	if math.Abs(float64(leftRect.Y-rightRect.Y)) > 2 || rightRect.X <= leftRect.X {
		t.Fatalf("paired columns not side by side: left=%+v right=%+v", leftRect, rightRect)
	}

	// Clicking a paired track card plays it.
	if err := tt.Click("Right Song"); err != nil {
		t.Fatal(err)
	}
	if cur := a.pl.Current(); cur == nil || cur.ID != "t3" {
		t.Fatalf("clicking paired track card played %+v", cur)
	}
}

// With MM_FRAMES set, saves light and dark P2 verification frames: 5-column
// Home cards + paired track columns, collection detail with blurred backdrop,
// Peek drawer over pushed-back main stage, and local empty home sleeve+disc.
func TestP2Frames(t *testing.T) {
	dir := framesDir(t)
	for _, dark := range []bool{false, true} {
		suffix := "light"
		if dark {
			suffix = "dark"
		}

		// 1. Home with 5-column cards (cover + default gradients + hovered play badge) + dashed divider + paired track columns.
		a := newTestApp()
		a.account = &music.Account{ID: "1", Name: "Alex"}
		tracks := framesTracks(a)
		a.home = &music.Browse{Sections: []music.Section{
			{
				Title:    "Library",
				MorePage: "albums",
				Albums: []music.Album{
					{ID: "1", Name: "untitled project", Artists: []music.Artist{{Name: "The Polar Lights"}}, Released: "2026"},
					{ID: "2", Name: "Northern Lights", ImageURL: "cover:0", Artists: []music.Artist{{Name: "The Polar Lights"}}, Released: "2025"},
					{ID: "3", Name: "Amber Drift", ImageURL: "cover:1", Artists: []music.Artist{{Name: "Slow Tide"}}, Released: "2024"},
					{ID: "4", Name: "Quiet Hours", ImageURL: "cover:2", Artists: []music.Artist{{Name: "Paper Boats"}}, Released: "2024"},
					{ID: "5", Name: "Velvet Dusk", Artists: []music.Artist{{Name: "Harbor"}}, Released: "2026"},
				},
			},
			{
				Title:    "Popular",
				MorePage: "popular",
				Tracks:   tracks[:3],
			},
			{
				Title:    "Recently Added",
				MorePage: "recent",
				Tracks:   tracks[3:6],
			},
		}}
		tt := ui.NewTester(a.view, 1180, 780)
		tt.SetDark(dark)
		settled(tt)
		if r, ok := tt.Find("Northern Lights"); ok {
			tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			settled(tt)
		}
		saveFrame(t, dir, fmt.Sprintf("p2-home-%s.png", suffix), tt.Image())

		// 2. Album detail page with collectionWrap, blurred backdrop, 186pt hero, and active achromatic trackRow.
		a2 := newTestApp()
		tracks2 := framesTracks(a2)
		a2.albums["10"] = &albumData{album: &music.AlbumPage{
			Album:  music.Album{ID: "10", Name: "Polar Night", ImageURL: "cover:0", Artists: []music.Artist{{ID: "1", Name: "The Polar Lights"}}, Released: "2026-02-14"},
			Tracks: tracks2,
		}}
		a2.artists["1"] = &artistData{page: &music.ArtistPage{
			Artist: music.Artist{ID: "1", Name: "The Polar Lights", ImageURL: "cover:1"},
			Tracks: tracks2,
			Albums: []music.Album{
				{ID: "10", Name: "Polar Night", ImageURL: "cover:0", Released: "2026"},
				{ID: "11", Name: "Slow Tide", ImageURL: "cover:2", Released: "2024"},
			},
		}}
		a2.pl.Cue(tracks2)
		a2.pl.Seek(32 * time.Second)
		a2.open(route{page: pageAlbum, id: "10"})
		tt2 := ui.NewTester(a2.view, 1180, 780)
		tt2.SetDark(dark)
		settled(tt2)
		saveFrame(t, dir, fmt.Sprintf("p2-album-%s.png", suffix), tt2.Image())

		// 3. Peek preview drawer open over the pushed-back album page.
		a2.openPeek("fake", "artist", "1", "The Polar Lights", "cover:1")
		settled(tt2)
		saveFrame(t, dir, fmt.Sprintf("p2-peek-%s.png", suffix), tt2.Image())

		// 4. Local empty home sleeve + disc illustration.
		a3 := localApp(t)
		tt3 := ui.NewTester(a3.view, 1180, 780)
		tt3.SetDark(dark)
		settled(tt3)
		saveFrame(t, dir, fmt.Sprintf("p2-empty-%s.png", suffix), tt3.Image())
		_ = s.RGB(0, 0, 0)
	}
}
