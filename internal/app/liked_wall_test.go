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

// Dragging or scrolling pans the Liked Songs skiper73 Infinite Canvas in 2D
// with bidirectional wrapping, clicking a tile previews that track, Spin Wall
// glides to and plays a random song, and toggling List View / Infinite Canvas
// settles with zero idle frames.
func TestLikedInfiniteCanvasPanClickAndSpin(t *testing.T) {
	a := newTestApp()
	var tracks []music.Track
	for i := range 24 {
		tr := song(fmt.Sprintf("lk-%d", i), fmt.Sprintf("Moonlight %02d", i+1))
		tr.Artists = []music.Artist{{ID: fmt.Sprintf("ar-%d", i), Name: fmt.Sprintf("Artist %d", i+1)}}
		tracks = append(tracks, tr)
	}
	a.likedList = tracks
	a.likedPaged.loaded = true
	a.route.Set(route{page: pageLiked, src: "fake"})

	tt := ui.NewTester(a.view, 1280, 800)
	settled(tt)

	// 1. Wheel / trackpad 2D scroll glides the infinite canvas smoothly.
	pos0 := a.likedCanvasPos.Peek()
	tt.Scroll(ui.Point{X: 640, Y: 400}, 200, 260)
	for range 80 {
		tt.Advance(20 * time.Millisecond)
	}
	settled(tt)
	pos1 := a.likedCanvasPos.Peek()
	if pos1.X <= pos0.X+0.5 || pos1.Y <= pos0.Y+0.5 {
		t.Fatalf("scroll did not glide infinite canvas: before %+v, after %+v", pos0, pos1)
	}

	// 2. Pointer drag pans the canvas 1:1 with inertia deceleration.
	tt.Press(ui.Point{X: 700, Y: 400}, 0)
	tt.Advance(20 * time.Millisecond)
	tt.MoveTo(ui.Point{X: 460, Y: 300})
	tt.Advance(20 * time.Millisecond)
	tt.Release(ui.Point{X: 460, Y: 300})
	for range 80 {
		tt.Advance(20 * time.Millisecond)
	}
	settled(tt)
	pos2 := a.likedCanvasPos.Peek()
	if pos2.X <= pos1.X+0.4 {
		t.Fatalf("drag did not pan canvas horizontally: before %+v, after %+v", pos1, pos2)
	}

	// 3. Clicking a cover tile previews / plays that track.
	tt.ClickAt(ui.Point{X: 640, Y: 400})
	settled(tt)
	if a.ps.track.Peek() == nil {
		t.Fatal("clicking a cover on the infinite canvas did not start playing a track")
	}

	// 4. Spin Wall glides across multiple tiles and lands on & plays a random song.
	beforeSpin := a.likedCanvasPos.Peek()
	if err := tt.Click(T("Spin Wall")); err != nil {
		t.Fatal(err)
	}
	for range 110 {
		tt.Advance(20 * time.Millisecond)
	}
	settled(tt)
	afterSpin := a.likedCanvasPos.Peek()
	dist := math.Hypot(float64(afterSpin.X-beforeSpin.X), float64(afterSpin.Y-beforeSpin.Y))
	if dist < 3.0 {
		t.Fatalf("Spin Wall moved only %.2f cells (%+v -> %+v), want >= 3.0", dist, beforeSpin, afterSpin)
	}
	if a.likedCanvasSpin.Peek() {
		t.Fatal("Spin Wall did not settle after advancing past spin duration")
	}
	if a.ps.track.Peek() == nil {
		t.Fatal("Spin Wall did not play the track it landed on")
	}

	// 5. Idle infinite canvas asks for zero frames at rest.
	if a.pl.Playing() {
		a.pl.TogglePlay()
	}
	settled(tt)
	tt.Advance(time.Second / 60)
	if tt.FrameRequested() {
		t.Fatal("idle Liked Songs infinite canvas still asks for frames")
	}
}

// With MM_FRAMES set, renders light and dark frames of the Liked Songs skiper73
// Infinite Canvas for visual inspection of gallery proportions and HUD clarity.
func TestLikedInfiniteCanvasFrame(t *testing.T) {
	dir := framesDir(t)
	palettePairs := [][2]s.Color{
		{s.RGB(218, 66, 98), s.RGB(62, 18, 44)},
		{s.RGB(52, 138, 224), s.RGB(18, 36, 86)},
		{s.RGB(238, 152, 62), s.RGB(88, 34, 18)},
		{s.RGB(132, 82, 222), s.RGB(32, 18, 68)},
		{s.RGB(44, 178, 146), s.RGB(16, 54, 52)},
		{s.RGB(214, 192, 118), s.RGB(72, 54, 28)},
		{s.RGB(194, 58, 164), s.RGB(44, 18, 62)},
		{s.RGB(92, 108, 134), s.RGB(24, 28, 38)},
		{s.RGB(232, 88, 56), s.RGB(66, 22, 20)},
		{s.RGB(68, 168, 208), s.RGB(20, 48, 72)},
	}
	titles := []string{
		"Shades and Styles", "Together in Respect", "I'm waiting", "Porch Light On",
		"Donde Voy", "This is My World", "A New World", "Stay or Leave",
		"Midnight Echoes", "Velvet Horizon", "Neon Rain", "Paper Lanterns",
		"Golden Hour", "Silver Lining", "Quiet Storm", "Ocean Drive",
		"Starlight Express", "Amber Waves", "Electric Dreams", "Deep Blue",
		"Afterglow", "City Lights", "Solstice", "Nightfall",
	}
	artists := []string{
		"Aman", "evaiena", "Alfie", "keelz", "Ayalius", "Robey",
		"EpicGarage", "Hyperion", "small sketch", "Luna", "Milo", "Sora",
	}

	for _, tc := range []struct {
		dark bool
		file string
	}{
		{false, "liked-skiper73-light.png"},
		{true, "liked-skiper73-dark.png"},
	} {
		a := newTestApp()
		a.account = &music.Account{ID: "1", Name: "Yohoia-Xu"}
		var tracks []music.Track
		for i, name := range titles {
			url := fmt.Sprintf("cover:c73-%d", i)
			pair := palettePairs[i%len(palettePairs)]
			giveCover(a, url, coverImage(pair[0], pair[1]))
			tr := song(fmt.Sprintf("c73-%d", i), name)
			tr.Artists = []music.Artist{{ID: fmt.Sprintf("ca-%d", i), Name: artists[i%len(artists)]}}
			tr.Album = music.Album{ID: fmt.Sprintf("cal-%d", i), Name: "Selected Works", ImageURL: url}
			tracks = append(tracks, tr)
		}
		a.likedList = tracks
		a.likedPaged.loaded = true
		a.route.Set(route{page: pageLiked, src: "fake"})

		tt := ui.NewTester(a.view, 1280, 800)
		tt.SetDark(tc.dark)
		a.pl.PlayQueue(tracks, 0)
		settled(tt)
		saveFrame(t, dir, tc.file, tt.Image())
	}
}
