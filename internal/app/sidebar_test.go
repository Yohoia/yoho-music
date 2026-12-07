package app

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"yoho-music/internal/music"
)

// Top-bar icon tabs navigate between category pages (including Playlists for
// created and saved playlists), and detail pages show the circular Back button.
func TestTopBarNavigationAndPlaylists(t *testing.T) {
	a := editTestApp()
	a.playlists["11"] = &music.Playlist{ID: "11", Name: "睡前", Mine: true}
	a.playlists["20"] = &music.Playlist{ID: "20", Name: "飙升榜", Saved: true}
	a.route.Set(route{page: pageHome, src: "fake"})
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()

	// Category page shows the floating top navigation bar, not the detail Back button.
	if _, ok := tt.Find("Back"); ok {
		t.Fatal("Home should not show the detail Back button")
	}
	if err := tt.Click("Playlists"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.route.Peek() != (route{page: pagePlaylists, src: "fake"}) {
		t.Fatalf("opened %+v, want pagePlaylists", a.route.Peek())
	}
	if !tt.HasText("My Playlists") || !tt.HasText("Saved Playlists") || !tt.HasText("睡前") || !tt.HasText("飙升榜") {
		t.Fatalf("playlists page missing expected sections or cards: %q", tt.Texts())
	}

	// Clicking a playlist opens its detail page with the circular Back button.
	if err := tt.Click("睡前"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.route.Peek() != (route{page: pagePlaylist, src: "fake", id: "11"}) {
		t.Fatalf("opened %+v, want playlist 11", a.route.Peek())
	}
	if _, ok := tt.Find("Playlists"); ok {
		t.Error("detail page should hide category icon tabs")
	}
	if err := tt.Click("Back"); err != nil {
		t.Fatalf("detail Back button missing: %v", err)
	}
	tt.Frame()
	if a.route.Peek() != (route{page: pagePlaylists, src: "fake"}) {
		t.Fatalf("Back went to %+v, want pagePlaylists", a.route.Peek())
	}
}

// Clicking the top-right avatar opens the source switcher popover listing
// sources with trailing sign-out for signed-in plugins.
func TestAvatarSourceSwitcherAndSignOut(t *testing.T) {
	signedOut := make(chan struct{}, 1)
	a := newTestApp()
	a.account = &music.Account{ID: "1", Name: "小明"}
	fake(a).signOut = func() error { signedOut <- struct{}{}; return nil }
	_, otherLib := addOther(a)
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()

	if err := tt.Click("Sources"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.accountOpen.Peek() {
		t.Fatal("source menu did not open")
	}
	if err := tt.Click("Sign out of fake"); err != nil {
		t.Fatalf("sign out button missing: %v", err)
	}
	tt.Frame()
	wait(t, signedOut, "sign out")
	if a.libs[0].account != nil || a.accountOpen.Peek() {
		t.Fatalf("after sign out: account %+v, menu open %v", a.libs[0].account, a.accountOpen.Peek())
	}

	if err := tt.Click("Sources"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("Other"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.library != otherLib || a.accountOpen.Peek() {
		t.Fatalf("active %q, menu open %v", a.library.id, a.accountOpen.Peek())
	}
}

// Spotlight search opens via /, Cmd+K, Cmd+F or the search button, shows
// debounced top songs/albums/playlists, and Enter opens the full search page.
func TestSpotlightLiveSearchAndShortcuts(t *testing.T) {
	a := newTestApp()
	ch := posts(a)
	fake(a).search = func(q string, kind music.SearchKind, offset int) (*music.SearchResult, error) {
		switch kind {
		case music.SearchTracks:
			return &music.SearchResult{Tracks: []music.Track{
				song("t1", "迷星叫", "MyGO!!!!!"),
				song("t2", "壱雫空", "MyGO!!!!!"),
				song("t3", "碧天伴走", "MyGO!!!!!"),
				song("t4", "春日影", "MyGO!!!!!"),
				song("t5", "第五首不展示", "MyGO!!!!!"),
			}}, nil
		case music.SearchAlbums:
			return &music.SearchResult{Albums: []music.Album{
				{ID: "al1", Name: "迷跡波"},
				{ID: "al2", Name: "跡暖空"},
				{ID: "al3", Name: "第三张不展示"},
			}}, nil
		case music.SearchPlaylists:
			return &music.SearchResult{Playlists: []music.Playlist{
				{ID: "pl1", Name: "精选歌单1", Owner: "小明"},
				{ID: "pl2", Name: "精选歌单2", Owner: "小明"},
				{ID: "pl3", Name: "第三张歌单不展示", Owner: "小明"},
			}}, nil
		}
		return &music.SearchResult{}, nil
	}

	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()

	// Test /, Cmd+K, Cmd+F shortcuts open and Escape closes Spotlight.
	for _, sc := range []struct {
		name string
		mods ui.Modifiers
		key  ui.Key
	}{
		{"slash", 0, ui.KeySlash},
		{"cmd+k", ui.Cmd, ui.KeyK},
		{"cmd+f", ui.Cmd, ui.KeyF},
	} {
		tt.Key(sc.mods, sc.key)
		tt.Frame()
		if !a.searchOpen.Peek() {
			t.Fatalf("%s did not open Spotlight", sc.name)
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if a.searchOpen.Peek() {
			t.Fatalf("Escape did not close Spotlight after %s", sc.name)
		}
	}

	// Open with Cmd+K, type query, wait for debounced live results (4 songs + 2 albums + 2 playlists).
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	tt.Type("MyGO")
	tt.Frame()
	until(t, ch, func() bool { return !a.quick.loading && len(a.quick.tracks) == 4 })
	tt.Frame()

	if len(a.quick.tracks) != 4 || len(a.quick.albums) != 2 || len(a.quick.playlists) != 2 {
		t.Fatalf("quick results = %d tracks, %d albums, %d playlists; want 4, 2, 2",
			len(a.quick.tracks), len(a.quick.albums), len(a.quick.playlists))
	}
	if !tt.HasText("迷星叫") || !tt.HasText("迷跡波") || !tt.HasText("精选歌单1") {
		t.Fatalf("Spotlight missing live results: %q", tt.Texts())
	}
	if tt.HasText("第五首不展示") || tt.HasText("第三张不展示") || tt.HasText("第三张歌单不展示") {
		t.Error("Spotlight showed more than 4 tracks / 2 albums / 2 playlists")
	}

	// Clicking a live track plays it and closes Spotlight.
	if err := tt.Click("春日影"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.searchOpen.Peek() {
		t.Error("Spotlight stayed open after clicking a track")
	}
	if cur := a.pl.Current(); cur == nil || cur.ID != "t4" {
		t.Fatalf("playing %+v, want t4", cur)
	}

	// Re-open and press Enter to jump to the full search page.
	tt.Key(ui.Cmd, ui.KeyK)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if a.searchOpen.Peek() {
		t.Error("Spotlight stayed open after Enter")
	}
	if a.route.Peek() != (route{page: pageSearch, src: "fake", query: "MyGO", kind: music.SearchTracks}) {
		t.Fatalf("route = %+v, want full search for MyGO", a.route.Peek())
	}
	if !slices.Equal(a.settings.SearchHistory, []string{"MyGO"}) {
		t.Errorf("history = %q", a.settings.SearchHistory)
	}
	// Drain any background post from full search before exiting.
	time.Sleep(10 * time.Millisecond)
}
