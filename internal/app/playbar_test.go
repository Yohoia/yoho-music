package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/music"
)

// Collapsing the Playbar morphs it into the compact capsule with Play/Pause
// and Expand, and expanding brings back the waveform and full controls.
func TestPlaybarCollapseAndExpandMorph(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("1", "宝船", "DOUDOU")})
	out := audio.NewPlayer(&silence{})
	out.SetVolume(0)
	out.Play()
	a.pl.Attach(out)
	defer out.Close()

	tt := ui.NewTester(a.view, 1180, 780)
	settled(tt)
	if !a.playbarExpanded.Peek() {
		t.Fatal("playbar should start expanded")
	}
	if _, ok := tt.Find("Progress"); !ok {
		t.Fatal("expanded playbar missing waveform progress")
	}
	if err := tt.Click("Collapse Playbar"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(450 * time.Millisecond)
	tt.Frame()
	if a.playbarExpanded.Peek() {
		t.Fatal("playbar did not collapse")
	}
	if _, ok := tt.Find("Progress"); ok {
		t.Error("collapsed playbar still exposes waveform progress")
	}
	if _, ok := tt.Find("Expand Playbar"); !ok {
		t.Fatal("collapsed playbar missing Expand Playbar button")
	}
	// Compact Play/Pause still toggles playback.
	if err := tt.Click("Play/Pause"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.pl.Playing() {
		t.Error("compact Play/Pause did not pause")
	}
	if err := tt.Click("Expand Playbar"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(450 * time.Millisecond)
	tt.Frame()
	if !a.playbarExpanded.Peek() {
		t.Fatal("playbar did not expand back")
	}
	if _, ok := tt.Find("Progress"); !ok {
		t.Error("re-expanded playbar missing waveform progress")
	}
}

// Hovering the Playbar waveform shows the preview timestamp pill, and dragging
// seeks once on release without jumping mid-drag.
func TestPlaybarWaveformScrubAndPreview(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("7", "宝船", "DOUDOU"), song("8", "下一首", "DOUDOU")})
	out := audio.NewPlayer(&silence{})
	out.SetVolume(0)
	out.Play()
	a.pl.Attach(out)
	defer out.Close()

	tt := ui.NewTester(a.view, 1180, 780)
	tt.Advance(time.Second)
	tt.Frame()

	bar, ok := tt.Find("Progress")
	if !ok {
		t.Fatal("no Playbar waveform progress")
	}
	y := bar.Y + bar.H/2
	at := func(f float32) float32 { return bar.X + bar.W*f }

	// Hover at 50% of the 200s track -> preview pill displays 1:40.
	tt.MoveTo(ui.Point{X: at(0.5), Y: y})
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("1:40") {
		t.Errorf("preview pill missing 1:40 on hover, texts=%q", tt.Texts())
	}

	// Drag to 60% and release -> seeks once on release.
	tt.Press(ui.Point{X: at(0.25), Y: y}, 0)
	tt.Frame()
	tt.MoveTo(ui.Point{X: at(0.6), Y: y - 30})
	tt.Frame()
	if pos := a.pl.Position(); pos > 10*time.Second {
		t.Fatalf("seeked to %v while dragging", pos)
	}
	tt.Release(ui.Point{X: at(0.6), Y: y - 30})
	tt.Frame()
	tt.Frame()
	if pos := a.pl.Position(); pos < 110*time.Second || pos > 130*time.Second {
		t.Errorf("released at 60%%, position = %v", pos)
	}
}

// Clicking the Playbar Volume button opens the vertical frosted volume capsule
// whose Mute button mutes and restores the previous volume.
func TestPlaybarVolumePopoverMute(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("1", "宝船", "DOUDOU")})
	a.volume.Set(0.72)

	tt := ui.NewTester(a.view, 1180, 780)
	settled(tt)
	if err := tt.Click("Volume"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.volumeOpen.Peek() {
		t.Fatal("volume popover did not open")
	}
	if err := tt.Click("Mute"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if v := a.volume.Peek(); v != 0 {
		t.Fatalf("after Mute, volume = %v, want 0", v)
	}
	if err := tt.Click("Mute"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if v := a.volume.Peek(); v < 0.71 || v > 0.73 {
		t.Errorf("after unmuting, volume = %v, want ~0.72", v)
	}
}

// On Local Music, the floating "+ Add" pill shows while idle, and the right
// circular "+" button shows while playing and hides when the Playbar collapses.
func TestPlaybarLocalAddButtons(t *testing.T) {
	asked := 0
	real := pickFolders
	pickFolders = func(*app, func([]string)) { asked++ }
	defer func() { pickFolders = real }()

	a := localApp(t)
	// Populate a track in the local view so emptyHome's center button is not shown,
	// isolating the bottom "+ Add" floating pill.
	a.home = &music.Browse{Sections: []music.Section{{Title: "Songs", Tracks: []music.Track{song("1", "一")}}}}
	tt := ui.NewTester(a.view, 1180, 780)
	settled(tt)

	if err := tt.Click("Add a Music Folder"); err != nil {
		t.Fatalf("idle + Add pill missing: %v", err)
	}
	if asked != 1 {
		t.Fatalf("asked %d times, want 1", asked)
	}

	// Start playing: the right circular "+" button takes over beside the Playbar.
	a.pl.Cue([]music.Track{song("1", "一")})
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("Add a Music Folder"); err != nil {
		t.Fatalf("playing + circle button missing: %v", err)
	}
	if asked != 2 {
		t.Fatalf("asked %d times, want 2", asked)
	}

	// Collapsing the Playbar hides the right "+" button.
	if err := tt.Click("Collapse Playbar"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(450 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.Find("Add a Music Folder"); ok {
		t.Error("right + button still exposed when Playbar is collapsed")
	}
}

// Paused in either expanded or compact state, the Playbar asks for zero frames;
// under ReduceMotion, playing keeps the circular artwork still.
func TestPlaybarIdleAndReduceMotionBudget(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]music.Track{song("1", "宝船", "DOUDOU")})
	a.pl.Seek(30 * time.Second) // paused
	tt := ui.NewTester(a.view, 1180, 780)
	settled(tt)
	tt.Advance(time.Second)
	tt.Frame()
	if tt.FrameRequested() {
		t.Error("expanded paused Playbar asked for a frame")
	}

	a.playbarExpanded.Set(false)
	tt.Advance(time.Second)
	tt.Frame()
	if tt.FrameRequested() {
		t.Error("collapsed paused Playbar asked for a frame")
	}

	// Under ReduceMotion, playing does not advance spin angle.
	a.playbarExpanded.Set(true)
	a.playbarSpin.angle = 0
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	a.pl.Hold(30 * time.Second)
	tt.Advance(time.Second)
	tt.Frame()
	if a.playbarSpin.angle != 0 {
		t.Errorf("artwork spun to %v deg under ReduceMotion", a.playbarSpin.angle)
	}
}

// With MM_FRAMES set, saves Playbar states (light/dark expanded, hover preview,
// compact capsule, volume capsule, and Local Music + Add / + circle) for review.
func TestPlaybarFrames(t *testing.T) {
	dir := framesDir(t)

	// 1. Light & Dark expanded Playbar with artwork & hover preview pill.
	for _, dark := range []bool{false, true} {
		a := newTestApp()
		tracks := framesTracks(a)
		a.home = &music.Browse{Sections: []music.Section{
			{Title: "For You", Tracks: tracks[:4]},
		}}
		a.pl.Cue(tracks)
		a.pl.Seek(52 * time.Second)
		tt := ui.NewTester(a.view, 1180, 780)
		tt.SetDark(dark)
		settled(tt)
		if bar, ok := tt.Find("Progress"); ok {
			tt.MoveTo(ui.Point{X: bar.X + bar.W*0.62, Y: bar.Y + bar.H/2})
			tt.Advance(200 * time.Millisecond)
			tt.Frame()
		}
		name := "playbar-light-expanded.png"
		if dark {
			name = "playbar-dark-expanded.png"
		}
		saveFrame(t, dir, name, tt.Image())
	}

	// 2. Collapsed 328pt compact capsule with 3 warm-yellow equalizer bars.
	{
		a := newTestApp()
		tracks := framesTracks(a)
		a.home = &music.Browse{Sections: []music.Section{{Title: "For You", Tracks: tracks[:4]}}}
		a.pl.Cue(tracks)
		a.pl.Hold(52 * time.Second)
		a.playbarExpanded.Set(false)
		tt := ui.NewTester(a.view, 1180, 780)
		tt.SetDark(false)
		settled(tt)
		saveFrame(t, dir, "playbar-compact.png", tt.Image())
	}

	// 3. Volume popover open over Playbar.
	{
		a := newTestApp()
		tracks := framesTracks(a)
		a.pl.Cue(tracks)
		a.pl.Seek(52 * time.Second)
		a.volume.Set(0.68)
		tt := ui.NewTester(a.view, 1180, 780)
		tt.SetDark(false)
		settled(tt)
		_ = tt.Click("Volume")
		tt.Advance(250 * time.Millisecond)
		tt.Frame()
		saveFrame(t, dir, "playbar-volume.png", tt.Image())
	}

	// 4. Local Music idle "+ Add" pill and playing right "+" circle.
	{
		a := localApp(t)
		tracks := framesTracks(a)
		a.home = &music.Browse{Sections: []music.Section{{Title: "Library", Tracks: tracks[:4]}}}
		tt := ui.NewTester(a.view, 1180, 780)
		tt.SetDark(false)
		settled(tt)
		saveFrame(t, dir, "playbar-local-idle.png", tt.Image())

		a.pl.Cue(tracks)
		a.pl.Seek(52 * time.Second)
		tt.Advance(450 * time.Millisecond)
		tt.Frame()
		saveFrame(t, dir, "playbar-local-playing.png", tt.Image())
	}
}
