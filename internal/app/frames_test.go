package app

import (
	"fmt"
	"image"
	"os"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/local"
	"yoho-music/internal/lyrics"
	"yoho-music/internal/music"
)

// framesDir is where MM_FRAMES says to save a look at the views, which a test
// skips without.
func framesDir(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("MM_FRAMES")
	if dir == "" {
		t.Skip()
	}
	return dir
}

// With MM_FRAMES set, saves Home as it greets a listener with no music yet.
func TestHomeEmptyFrame(t *testing.T) {
	dir := framesDir(t)
	a := localApp(t)
	tt := ui.NewTester(a.view, 1180, 780)
	settled(tt)
	saveFrame(t, dir, "home-empty.png", tt.Image())
}

// framesTracks are songs with covers, by an invented band.
func framesTracks(a *app) []music.Track {
	covers := []struct{ from, to s.Color }{
		{s.RGB(40, 90, 170), s.RGB(220, 120, 160)},
		{s.RGB(230, 150, 70), s.RGB(120, 40, 90)},
		{s.RGB(30, 130, 110), s.RGB(210, 220, 140)},
	}
	band := music.Artist{ID: "1", Name: "The Polar Lights"}
	var tracks []music.Track
	for i, name := range []string{"Northern Lights", "Slow Tide", "A Long Way North", "Paper Boats", "The Harbor at Night", "Quiet Hours", "Last Ferry Home", "Snowfield"} {
		url := fmt.Sprintf("cover:%d", i%len(covers))
		giveCover(a, url, coverImage(covers[i%len(covers)].from, covers[i%len(covers)].to))
		tracks = append(tracks, music.Track{
			ID: fmt.Sprint(i + 1), Source: "fake", Name: name, Artists: []music.Artist{band},
			Album:    music.Album{ID: fmt.Sprint(10 + i%len(covers)), Name: "Polar Night", ImageURL: url},
			Duration: int64(180000 + 21000*i),
		})
	}
	return tracks
}

// With MM_FRAMES set, saves a playlist's page in both light and dark appearances.
func TestPlaylistFrame(t *testing.T) {
	dir := framesDir(t)
	for _, tc := range []struct {
		dark bool
		file string
	}{
		{false, "playlist.png"},
		{true, "playlist-dark.png"},
	} {
		a := newTestApp()
		a.account = &music.Account{ID: "1", Name: "Alex"}
		tracks := framesTracks(a)
		a.mine = []music.Playlist{
			{ID: "10", Name: "Evening Walks", ImageURL: "cover:0", Mine: true},
			{ID: "11", Name: "Focus", ImageURL: "cover:1", Mine: true},
		}
		a.saved = []music.Playlist{{ID: "20", Name: "Staff Picks", ImageURL: "cover:2", Saved: true}}
		a.playlists["10"] = &music.Playlist{ID: "10", Name: "Evening Walks", Owner: "Alex", Description: "For the long way home.", ImageURL: "cover:0", Mine: true, Tracks: tracks}
		a.route.Set(route{page: pagePlaylist, src: "fake", id: "10"})
		tt := ui.NewTester(a.view, 1180, 780)
		tt.SetDark(tc.dark)
		settled(tt)
		saveFrame(t, dir, tc.file, tt.Image())
	}
}

// With MM_FRAMES set, saves Now Playing with lyrics following a song.
func TestNowPlayingFrame(t *testing.T) {
	dir := framesDir(t)
	a := newTestApp()
	a.account = &music.Account{ID: "1", Name: "Alex"}
	tracks := framesTracks(a)
	a.pl.Cue(tracks)
	a.pl.SetLyrics(lyrics.Build(
		"[00:04.00]The sky goes green at the edges\n[00:09.00]And everyone stops to look\n[00:14.00]Nobody says a word\n[00:19.00]Nobody needs to\n[00:24.00]We stand out on the ice\n[00:29.00]Until the light goes home",
		"",
	))
	a.pl.Hold(10 * time.Second)
	a.nowPlaying.Set(true)
	a.npPane.Set(paneLyrics)
	tt := ui.NewTester(a.view, 1180, 780)
	tt.SetDark(true)
	tt.Advance(2 * time.Second)
	tt.Frame()
	saveFrame(t, dir, "now-playing.png", tt.Image())
}

// With MM_FRAMES set, saves Now Playing for a local song with no cover.
func TestNowPlayingNoCoverFrame(t *testing.T) {
	dir := framesDir(t)
	a := newTestApp()
	tracks := framesTracks(a)
	for i := range tracks {
		tracks[i].Album.ImageURL = ""
	}
	a.pl.Cue(tracks)
	a.pl.Hold(10 * time.Second)
	a.nowPlaying.Set(true)
	a.npPane.Set(paneQueue)
	tt := ui.NewTester(a.view, 1180, 780)
	tt.SetDark(true)
	tt.Advance(2 * time.Second)
	tt.Frame()
	saveFrame(t, dir, "now-playing-no-cover.png", tt.Image())
}

// With MM_FRAMES set, saves Now Playing growing out of the player bar's
// cover, a frame every 50 ms, and shrinking back into it, in a sheet each.
func TestNowPlayingMotionFrames(t *testing.T) {
	dir := framesDir(t)
	a := newTestApp()
	a.pl.Cue(framesTracks(a))
	a.pl.SetLyrics(nil)
	a.pl.Hold(10 * time.Second)
	a.npPane.Set(paneQueue)
	tt := ui.NewTester(a.view, 1180, 780)
	tt.SetDark(true)
	settled(tt)
	sheet := func(name string) {
		var shots []image.Image
		for range 12 {
			shots = append(shots, tt.Image())
			tt.Advance(50 * time.Millisecond)
		}
		saveFrame(t, dir, name, contactSheet(shots, 4))
	}
	if err := tt.Click("Open Now Playing"); err != nil {
		t.Fatal(err)
	}
	sheet("np-open.png")
	settled(tt)
	a.nowPlaying.Set(false)
	tt.Frame()
	sheet("np-close.png")

	// Pulled down halfway, then let go to fall into the bar.
	a.nowPlaying.Set(true)
	settled(tt)
	tt.Press(ui.Point{X: 450, Y: 300}, 0)
	tt.Frame()
	for i := 1; i <= 10; i++ {
		tt.Advance(16 * time.Millisecond)
		tt.MoveTo(ui.Point{X: 450, Y: 300 + float32(i)*24})
		tt.Frame()
	}
	saveFrame(t, dir, "np-pulled.png", tt.Image())
	tt.Release(ui.Point{X: 450, Y: 540})
	tt.Frame()
	sheet("np-let-go.png")
}

// contactSheet lays shots out in rows of cols, each a third of its size.
func contactSheet(shots []image.Image, cols int) image.Image {
	b := shots[0].Bounds()
	cw, ch := b.Dx()/3, b.Dy()/3
	rows := (len(shots) + cols - 1) / cols
	out := image.NewRGBA(image.Rect(0, 0, cw*cols, ch*rows))
	for i, shot := range shots {
		x0, y0 := (i%cols)*cw, (i/cols)*ch
		for y := range ch {
			for x := range cw {
				out.Set(x0+x, y0+y, shot.At(x*3, y*3))
			}
		}
	}
	return out
}

// With MM_FRAMES set, saves the Plugins page (2-column grid) and 2-column detail
// dialog in both light and dark appearances.
func TestPluginsFrame(t *testing.T) {
	dir := framesDir(t)
	for _, dark := range []bool{false, true} {
		a := newTestApp()
		a.libs = nil
		a.local = local.New(t.TempDir())
		addFake(a, a.local)
		plug := newFakeSource("radio-garden")
		plug.info.Name = "Example Source"
		plug.info.Version = "1.2.0"
		plug.info.Settings = []music.Setting{
			{Key: "apiKey", Label: "API Key", Help: "Keys are free for personal use.", Link: "https://example.com/keys"},
			{Key: "region", Label: "Region"},
		}
		plug.vals["region"] = "Nordics"
		a.library = addFake(a, plug)
		a.account = &music.Account{ID: "1", Name: "Alex"}
		a.needsSetup = true
		wasAvatar := ownerAvatar
		ownerAvatar = func(owner string) string { return "avatar:" + owner }
		a.art.art[sized("avatar:o", pluginTileSize*3)] = &artwork{bmp: ui.NewBitmap(coverImage(s.RGB(20, 20, 30), s.RGB(90, 200, 170)))}
		gh := addFake(a, githubPlugin(t))
		a.settings.PluginUpdates = map[string]string{gh.id: "v0.2.0"}
		tools := &guardedSource{fakeSource: newFakeSource("tools")}
		tools.info.Name = "Podcast Tools"
		tools.info.Version = "0.9.1"
		tools.perms.Process = []string{"ffmpeg"}
		tools.perms.Network = []string{"api.example.com"}
		tools.info.Settings = []music.Setting{
			{Key: "apiKey", Label: "API Key", Help: "Keys are free for personal use."},
			{Key: "quality", Label: "Audio Quality", Type: "select", Options: []music.SettingOption{{Value: "high", Label: "High"}, {Value: "lossless", Label: "Lossless"}}},
		}
		toolsLib := addFake(a, tools)
		a.local.AddFolders(t.TempDir())
		a.installer.marked = gh.id
		tt := pluginsView(a, 780)
		tt.SetDark(dark)
		settled(tt)
		suffix := "light"
		if dark {
			suffix = "dark"
		}
		saveFrame(t, dir, "plugins-"+suffix+".png", tt.Image())

		a.openPluginDetail(toolsLib)
		settled(tt)
		saveFrame(t, dir, "plugin-detail-"+suffix+".png", tt.Image())
		ownerAvatar = wasAvatar
	}
}

// With MM_FRAMES set, saves the independent Settings window (General and Playback)
// in light and dark appearances.
func TestSettingsWindowFrames(t *testing.T) {
	dir := framesDir(t)
	for _, dark := range []bool{false, true} {
		a := newTestApp()
		a.updates = true
		tt := ui.NewTester(a.settingsView, 780, 640)
		tt.SetDark(dark)
		settled(tt)
		suffix := "light"
		if dark {
			suffix = "dark"
		}
		saveFrame(t, dir, "settings-general-"+suffix+".png", tt.Image())

		a.settingsPage.Set("playback")
		settled(tt)
		saveFrame(t, dir, "settings-playback-"+suffix+".png", tt.Image())
	}
}

// With MM_FRAMES set, saves Now Playing with and without a radio: the
// radio chip used to lift the cover almost against the tabs.
func TestNowPlayingRadioFrames(t *testing.T) {
	dir := framesDir(t)
	for _, size := range [][2]int{{880, 580}, {900, 650}, {1200, 800}, {1400, 900}, {600, 1400}} {
		for _, radio := range []bool{false, true} {
			a := newTestApp()
			a.pl.Cue(framesTracks(a))
			a.pl.Hold(10 * time.Second)
			if radio {
				a.pl.AttachRadio(radioName("fake", &music.Station{ID: "station", Name: "Evening Radio"}), func(func([]music.Track)) {})
			}
			a.nowPlaying.Set(true)
			a.npPane.Set(paneQueue)
			tt := ui.NewTester(a.view, float32(size[0]), float32(size[1]))
			tt.SetDark(true)
			settled(tt)
			tt.MoveTo(ui.Point{X: float32(size[0]) / 2, Y: 70})
			settled(tt)
			saveFrame(t, dir, fmt.Sprintf("np-radio-%t-%dx%d.png", radio, size[0], size[1]), tt.Image())
		}
	}
}

// With MM_FRAMES set, saves Now Playing in each retro player style, a third
// of the way through a song, playing and paused.
func TestRetroPlayerFrames(t *testing.T) {
	dir := framesDir(t)
	for _, style := range playerStyles[1:] {
		for _, playing := range []bool{true, false} {
			a := newTestApp()
			a.settings.PlayerStyle = style.id
			a.pl.Cue(framesTracks(a))
			a.pl.SetLyrics(nil)
			a.pl.Seek(60 * time.Second)
			name := "retro-" + style.id + "-paused.png"
			if playing {
				a.pl.Hold(60 * time.Second)
				name = "retro-" + style.id + ".png"
			}
			a.nowPlaying.Set(true)
			a.npPane.Set(paneQueue)
			tt := ui.NewTester(a.view, 1180, 780)
			tt.SetDark(true)
			settled(tt)
			saveFrame(t, dir, name, tt.Image())
		}
	}
}

// With MM_FRAMES set, saves cohesive 1180x780 English frames for the README showcase.
func TestReadmeShowcaseFrames(t *testing.T) {
	dir := framesDir(t)

	// 1. Home Discovery Stage (Light): Radio swipe stack + paired Bento deck + bottom aurora mist & chevrons.
	{
		a := newTestApp()
		fake(a).info.Name = "Cloud Music"
		a.account = &music.Account{ID: "1", Name: "Alex"}
		giveCover(a, "cover:home-0", coverImage(s.RGB(62, 68, 84), s.RGB(156, 162, 174)))
		giveCover(a, "cover:home-1", coverImage(s.RGB(214, 128, 176), s.RGB(94, 86, 178)))
		giveCover(a, "cover:home-2", coverImage(s.RGB(18, 42, 96), s.RGB(68, 146, 212)))
		a.home = &music.Browse{Sections: []music.Section{
			{
				Title: "My Music",
				Links: []music.Link{
					{Title: "Last Week", Subtitle: "Top listening chart", Page: "week"},
					{Title: "All Time", Subtitle: "Most played tracks", Page: "all"},
				},
			},
			{
				Title: "Made For You",
				Links: []music.Link{
					{Title: "Daily Mix", Subtitle: "Refreshed every morning", ImageURL: "cover:home-0", Page: "daily"},
					{Title: "Personal Radar", Subtitle: "Tailored to your taste", ImageURL: "cover:home-1", Page: "radar"},
					{Title: "Curated Picks", Subtitle: "Handpicked collections", ImageURL: "cover:home-2", Page: "personalized"},
				},
			},
			{
				Title: "Personal Radio",
				Stations: []music.Station{
					{ID: "roam", Name: "Personal Radio", Description: "Endless mixes tuned to your listening mood"},
					{ID: "familiar", Name: "Familiar", Description: "Return to melodies you already love"},
					{ID: "discover", Name: "New Finds", Description: "Explore artists you haven't heard yet"},
				},
			},
		}}
		a.route.Set(route{page: pageHome, src: "fake"})
		a.pl.Cue(framesTracks(a))
		tt := ui.NewTester(a.view, 1180, 780)
		tt.SetDark(false)
		settled(tt)
		tt.MoveTo(ui.Point{X: 590, Y: 756})
		for range 20 {
			tt.Advance(20 * time.Millisecond)
		}
		tt.Frame()
		saveFrame(t, dir, "showcase-home.png", tt.Image())
	}

	// 2. Playlists 3D Perspective Coverflow (Dark).
	{
		a := newTestApp()
		fake(a).info.Name = "Cloud Music"
		a.account = &music.Account{ID: "1", Name: "Alex"}
		palettes := [][2]s.Color{
			{s.RGB(35, 58, 128), s.RGB(215, 92, 138)},
			{s.RGB(186, 132, 232), s.RGB(246, 186, 162)},
			{s.RGB(44, 186, 178), s.RGB(152, 92, 230)},
			{s.RGB(36, 146, 210), s.RGB(242, 162, 74)},
			{s.RGB(22, 42, 82), s.RGB(82, 152, 212)},
			{s.RGB(118, 52, 62), s.RGB(28, 28, 36)},
		}
		names := []string{"Evening Walks", "Late Night Drive", "Acoustic Sessions", "Focus Flow", "Northern Trails", "Weekend Coffee"}
		counts := []int{48, 32, 24, 65, 19, 41}
		for i, name := range names {
			url := fmt.Sprintf("cover:sc-pl-%d", i)
			giveCover(a, url, coverImage(palettes[i][0], palettes[i][1]))
			a.mine = append(a.mine, music.Playlist{ID: fmt.Sprintf("m%d", i), Name: name, ImageURL: url, TrackCount: counts[i], Owner: "Alex", Mine: true})
		}
		for i := range 3 {
			url := fmt.Sprintf("cover:sc-pl-%d", (i+2)%len(palettes))
			a.saved = append(a.saved, music.Playlist{ID: fmt.Sprintf("s%d", i), Name: fmt.Sprintf("Staff Picks %d", i+1), ImageURL: url, TrackCount: 30 + i*8, Owner: "Cloud Music", Saved: true})
		}
		a.route.Set(route{page: pagePlaylists, src: "fake"})
		tt := ui.NewTester(a.view, 1180, 780)
		tt.SetDark(true)
		settled(tt)
		saveFrame(t, dir, "showcase-playlists.png", tt.Image())
	}

	// 3. Liked Songs Infinite Canvas (Light) with Spin Wall dock & floating frosted waveform Playbar.
	{
		a := newTestApp()
		fake(a).info.Name = "Cloud Music"
		a.account = &music.Account{ID: "1", Name: "Alex"}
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
			"Shades and Styles", "Together in Respect", "Paper Boats", "Porch Light On",
			"Northern Lights", "Velvet Horizon", "Quiet Hours", "Stay or Leave",
			"Midnight Echoes", "Last Ferry Home", "Neon Rain", "Golden Hour",
			"Silver Lining", "Ocean Drive", "Amber Waves", "Afterglow",
		}
		artists := []string{
			"Aman", "evaiena", "The Polar Lights", "keelz",
			"small sketch", "Luna", "Milo", "Sora",
		}
		var tracks []music.Track
		for i, name := range titles {
			url := fmt.Sprintf("cover:sc-lk-%d", i)
			pair := palettePairs[i%len(palettePairs)]
			giveCover(a, url, coverImage(pair[0], pair[1]))
			tr := song(fmt.Sprintf("lk-%d", i), name)
			tr.Artists = []music.Artist{{ID: fmt.Sprintf("a-%d", i), Name: artists[i%len(artists)]}}
			tr.Album = music.Album{ID: fmt.Sprintf("al-%d", i), Name: "Selected Works", ImageURL: url}
			tr.Duration = 200000
			tracks = append(tracks, tr)
		}
		a.likedList = tracks
		a.likedPaged.loaded = true
		a.route.Set(route{page: pageLiked, src: "fake"})
		a.pl.Cue(tracks)
		a.pl.Hold(64 * time.Second)
		a.playbarVisible.Set(true)
		tt := ui.NewTester(a.view, 1180, 780)
		tt.SetDark(false)
		settled(tt)
		saveFrame(t, dir, "showcase-liked.png", tt.Image())
	}
}
