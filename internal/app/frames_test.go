package app

import (
	"fmt"
	"image"
	"image/color"
	"math"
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

// editorialCover paints a deterministic, minimalist 320x320 album sleeve with
// atmospheric gradients, subtle film grain, and geometric light motifs so README
// captures look like real releases rather than flat placeholder rectangles.
func editorialCover(variant int, from, to, accent s.Color) *image.RGBA {
	const sz = 320
	img := image.NewRGBA(image.Rect(0, 0, sz, sz))
	fr, fg, fb := float64(from.R), float64(from.G), float64(from.B)
	tr, tg, tb := float64(to.R), float64(to.G), float64(to.B)
	ar, ag, ab := float64(accent.R), float64(accent.G), float64(accent.B)

	clamp := func(v float64) uint8 {
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return uint8(v + 0.5)
	}
	smoothstep := func(e0, e1, x float64) float64 {
		t := (x - e0) / (e1 - e0)
		if t < 0 {
			t = 0
		} else if t > 1 {
			t = 1
		}
		return t * t * (3 - 2*t)
	}
	blend := func(r, g, b, sr, sg, sb, a float64) (float64, float64, float64) {
		return r*(1-a) + sr*a, g*(1-a) + sg*a, b*(1-a) + sb*a
	}

	style := variant % 6
	for y := range sz {
		ny := float64(y) / float64(sz-1)
		for x := range sz {
			nx := float64(x) / float64(sz-1)
			// Base diagonal atmospheric gradient
			t := ny*0.78 + nx*0.22
			r := fr*(1-t) + tr*t
			g := fg*(1-t) + tg*t
			b := fb*(1-t) + tb*t

			switch style {
			case 0: // Solar Horizon: luminous disc + misty reflection band
				d := math.Hypot(nx-0.5, ny-0.44)
				sun := 1 - smoothstep(0.18, 0.20, d)
				halo := math.Exp(-d * d * 8.5)
				r, g, b = blend(r, g, b, ar, ag, ab, halo*0.42)
				r, g, b = blend(r, g, b, 252, 242, 228, sun*0.86)
				if ny > 0.62 {
					h := smoothstep(0.62, 0.65, ny)
					wave := 0.5 + 0.5*math.Sin(ny*58+nx*6)
					r, g, b = blend(r, g, b, tr*0.38, tg*0.38, tb*0.44, h*0.62)
					shimmer := math.Exp(-math.Pow((nx-0.5)*3.8, 2)) * wave * (1 - (ny-0.62)*2.2)
					if shimmer > 0 {
						r, g, b = blend(r, g, b, 255, 240, 224, shimmer*0.45)
					}
				}
			case 1: // Concentric Lunar Rings
				d := math.Hypot(nx-0.62, ny-0.38)
				orb := 1 - smoothstep(0.11, 0.13, d)
				r, g, b = blend(r, g, b, ar, ag, ab, math.Exp(-d*d*6.0)*0.45)
				r, g, b = blend(r, g, b, 250, 246, 240, orb*0.78)
				for _, rad := range []float64{0.24, 0.36, 0.48, 0.60} {
					ring := 1 - smoothstep(0.002, 0.009, math.Abs(d-rad))
					r, g, b = blend(r, g, b, 255, 250, 245, ring*0.26)
				}
			case 2: // Bauhaus Translucent Glass Discs
				d1 := math.Hypot(nx-0.38, ny-0.46)
				d2 := math.Hypot(nx-0.64, ny-0.54)
				c1 := 1 - smoothstep(0.27, 0.285, d1)
				c2 := 1 - smoothstep(0.24, 0.255, d2)
				r, g, b = blend(r, g, b, ar, ag, ab, c1*0.46)
				r, g, b = blend(r, g, b, 252, 246, 238, c2*0.34)
				if c1 > 0.2 && c2 > 0.2 {
					r, g, b = blend(r, g, b, 255, 252, 248, 0.22)
				}
			case 3: // Nocturne Layered Ridges
				glow := math.Exp(-(math.Pow(nx-0.72, 2)+math.Pow(ny-0.26, 2))*9.0)
				r, g, b = blend(r, g, b, ar, ag, ab, glow*0.58)
				ridge1 := 0.56 + 0.08*math.Sin(nx*5.2+0.4) + 0.03*math.Cos(nx*11.0)
				ridge2 := 0.70 + 0.07*math.Sin(nx*4.4+2.3) + 0.025*math.Sin(nx*9.5)
				ridge3 := 0.83 + 0.05*math.Sin(nx*6.1+4.1)
				if ny > ridge1 {
					m := smoothstep(ridge1, ridge1+0.012, ny)
					r, g, b = blend(r, g, b, fr*0.45, fg*0.45, fb*0.52, m*0.55)
				}
				if ny > ridge2 {
					m := smoothstep(ridge2, ridge2+0.012, ny)
					r, g, b = blend(r, g, b, tr*0.32, tg*0.32, tb*0.38, m*0.72)
				}
				if ny > ridge3 {
					m := smoothstep(ridge3, ridge3+0.012, ny)
					r, g, b = blend(r, g, b, 18, 16, 24, m*0.78)
				}
			case 4: // Diagonal Prism Light Beams
				u := nx*0.72 + ny*0.69
				for _, band := range []struct{ pos, width, alpha float64 }{
					{0.42, 0.14, 0.36},
					{0.64, 0.09, 0.52},
					{0.82, 0.16, 0.28},
				} {
					v := math.Exp(-math.Pow((u-band.pos)/band.width, 2))
					r, g, b = blend(r, g, b, ar, ag, ab, v*band.alpha)
				}
				bar := 1 - smoothstep(0.015, 0.022, math.Abs(nx-0.5)+math.Abs(ny-0.5)*0.0)
				_ = bar
				edge := math.Exp(-math.Pow((u-0.64)/0.022, 2))
				r, g, b = blend(r, g, b, 255, 250, 244, edge*0.38)
			case 5: // Crescent Eclipse
				dOut := math.Hypot(nx-0.50, ny-0.50)
				dIn := math.Hypot(nx-0.57, ny-0.46)
				outer := 1 - smoothstep(0.26, 0.28, dOut)
				inner := 1 - smoothstep(0.22, 0.24, dIn)
				crescent := math.Max(0, outer-inner)
				r, g, b = blend(r, g, b, ar, ag, ab, math.Exp(-dOut*dOut*5.5)*0.42)
				r, g, b = blend(r, g, b, 255, 248, 238, crescent*0.86)
				halo := 1 - smoothstep(0.005, 0.02, math.Abs(dOut-0.35))
				r, g, b = blend(r, g, b, ar, ag, ab, halo*0.24)
			}

			// Subtle analog film grain + gentle corner vignette
			h := uint32(x*374761393 + y*668265263 + variant*1442695041)
			h = (h ^ (h >> 13)) * 1274126177
			grain := (float64(h&255)/255.0 - 0.5) * 6.5
			vig := 1 - 0.18*math.Pow(math.Hypot(nx-0.5, ny-0.5)*1.4, 2)
			r = r*vig + grain
			g = g*vig + grain
			b = b*vig + grain

			img.SetRGBA(x, y, color.RGBA{R: clamp(r), G: clamp(g), B: clamp(b), A: 255})
		}
	}
	return img
}

// With MM_FRAMES set, saves cohesive 1180x780 English frames with rich editorial
// procedural artwork for all README visual plates.
func TestReadmeShowcaseFrames(t *testing.T) {
	dir := framesDir(t)

	type coverSpec struct {
		variant          int
		from, to, accent s.Color
	}
	specs := []coverSpec{
		{0, s.RGB(38, 52, 118), s.RGB(214, 98, 138), s.RGB(255, 198, 134)}, // twilight sun
		{1, s.RGB(26, 78, 86), s.RGB(18, 30, 48), s.RGB(118, 232, 212)},    // boreal rings
		{2, s.RGB(188, 76, 92), s.RGB(52, 22, 58), s.RGB(246, 186, 132)},   // crimson glass
		{3, s.RGB(44, 38, 92), s.RGB(142, 74, 168), s.RGB(244, 152, 196)},  // nocturne ridge
		{4, s.RGB(20, 46, 98), s.RGB(56, 142, 198), s.RGB(190, 236, 255)},  // azure prism
		{5, s.RGB(146, 78, 38), s.RGB(42, 20, 28), s.RGB(255, 208, 122)},   // amber eclipse
		{0, s.RGB(42, 114, 96), s.RGB(184, 198, 128), s.RGB(255, 238, 178)},
		{1, s.RGB(116, 48, 138), s.RGB(36, 18, 66), s.RGB(238, 146, 222)},
		{2, s.RGB(34, 84, 148), s.RGB(122, 188, 214), s.RGB(250, 222, 176)},
		{3, s.RGB(172, 66, 56), s.RGB(62, 22, 34), s.RGB(255, 188, 138)},
		{4, s.RGB(32, 54, 72), s.RGB(94, 134, 152), s.RGB(224, 208, 164)},
		{5, s.RGB(64, 48, 126), s.RGB(20, 20, 42), s.RGB(168, 192, 255)},
	}
	artFor := func(i int) *image.RGBA {
		sp := specs[i%len(specs)]
		return editorialCover(sp.variant+i/len(specs), sp.from, sp.to, sp.accent)
	}
	showcaseTracks := func(a *app) []music.Track {
		titles := []string{
			"Northern Lights", "Slow Tide", "A Long Way North", "Paper Boats",
			"The Harbor at Night", "Quiet Hours", "Last Ferry Home", "Snowfield",
		}
		var out []music.Track
		for i, name := range titles {
			url := fmt.Sprintf("cover:sc-tr-%d", i)
			giveCover(a, url, artFor(i))
			out = append(out, music.Track{
				ID:       fmt.Sprintf("tr-%d", i+1),
				Source:   "fake",
				Name:     name,
				Artists:  []music.Artist{{ID: "1", Name: "The Polar Lights"}},
				Album:    music.Album{ID: fmt.Sprintf("al-%d", i), Name: "Polar Night", ImageURL: url},
				Duration: int64(180000 + 21000*i),
			})
		}
		return out
	}

	// 1. Home Discovery Stage (Light): Radio swipe stack + paired Bento deck + bottom aurora mist & chevrons.
	{
		a := newTestApp()
		fake(a).info.Name = "Cloud Music"
		a.account = &music.Account{ID: "1", Name: "Alex"}
		giveCover(a, "cover:home-0", artFor(4))
		giveCover(a, "cover:home-1", artFor(3))
		giveCover(a, "cover:home-2", artFor(1))
		giveCover(a, "cover:radio-0", artFor(0))
		giveCover(a, "cover:radio-1", artFor(5))
		giveCover(a, "cover:radio-2", artFor(1))
		a.home = &music.Browse{Sections: []music.Section{
			{
				Title: "My Music",
				Links: []music.Link{
					{Title: "Last Week", Subtitle: "Top listening chart", ImageURL: "cover:radio-1", Page: "week"},
					{Title: "All Time", Subtitle: "Most played tracks", ImageURL: "cover:radio-2", Page: "all"},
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
					{ID: "roam", Name: "Personal Radio", Description: "Endless mixes tuned to your listening mood", ImageURL: "cover:radio-0"},
					{ID: "familiar", Name: "Familiar", Description: "Return to melodies you already love", ImageURL: "cover:radio-1"},
					{ID: "discover", Name: "New Finds", Description: "Explore artists you haven't heard yet", ImageURL: "cover:radio-2"},
				},
			},
		}}
		a.route.Set(route{page: pageHome, src: "fake"})
		a.pl.Cue(showcaseTracks(a))
		tt := ui.NewTester(a.view, 1180, 780)
		tt.SetDark(false)
		settled(tt)
		tt.MoveTo(ui.Point{X: 590, Y: 756})
		for range 20 {
			tt.Advance(20 * time.Millisecond)
		}
		tt.Frame()
		saveFrame(t, dir, "sc-home.png", tt.Image())
	}

	// 2. Home Strip-to-Square Expanding Playlists (Light, skiper52).
	{
		a := newTestApp()
		fake(a).info.Name = "Cloud Music"
		a.account = &music.Account{ID: "1", Name: "Alex"}
		names := []string{
			"Midnight Architecture", "Evening Walks", "Coastal Fog & Piano",
			"Analog Warmth", "Nordic Ambient", "Late Night Drive", "Sunlit Lo-Fi",
		}
		counts := []int{34, 48, 29, 42, 18, 56, 25}
		var pls []music.Playlist
		for i, name := range names {
			url := fmt.Sprintf("cover:strip-%d", i)
			giveCover(a, url, artFor(i+2))
			pls = append(pls, music.Playlist{
				ID: fmt.Sprintf("sp-%d", i), Name: name, Owner: "Curated",
				TrackCount: counts[i], ImageURL: url,
			})
		}
		a.home = &music.Browse{Sections: []music.Section{
			{Title: "Featured Playlists", Playlists: pls, MorePage: "playlists"},
		}}
		a.route.Set(route{page: pageHome, src: "fake"})
		tt := ui.NewTester(a.view, 1180, 780)
		tt.SetDark(false)
		settled(tt)
		if box, ok := tt.Find("Evening Walks"); ok {
			tt.MoveTo(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2})
			settled(tt)
		}
		saveFrame(t, dir, "sc-home-strips.png", tt.Image())
	}

	// 3. Playlists 3D Perspective Coverflow (Dark, skiper47).
	{
		a := newTestApp()
		fake(a).info.Name = "Cloud Music"
		a.account = &music.Account{ID: "1", Name: "Alex"}
		names := []string{"Evening Walks", "Late Night Drive", "Acoustic Sessions", "Focus Flow", "Northern Trails", "Weekend Coffee"}
		counts := []int{48, 32, 24, 65, 19, 41}
		for i, name := range names {
			url := fmt.Sprintf("cover:sc-pl-%d", i)
			giveCover(a, url, artFor(i))
			a.mine = append(a.mine, music.Playlist{ID: fmt.Sprintf("m%d", i), Name: name, ImageURL: url, TrackCount: counts[i], Owner: "Alex", Mine: true})
		}
		for i := range 3 {
			url := fmt.Sprintf("cover:sc-pl-%d", (i+2)%len(names))
			a.saved = append(a.saved, music.Playlist{ID: fmt.Sprintf("s%d", i), Name: fmt.Sprintf("Staff Picks %d", i+1), ImageURL: url, TrackCount: 30 + i*8, Owner: "Cloud Music", Saved: true})
		}
		a.route.Set(route{page: pagePlaylists, src: "fake"})
		tt := ui.NewTester(a.view, 1180, 780)
		tt.SetDark(true)
		settled(tt)
		saveFrame(t, dir, "sc-playlists.png", tt.Image())
	}

	// 4. Liked Songs Infinite Canvas (Light, skiper73) with Spin Wall & frosted waveform Playbar.
	{
		a := newTestApp()
		fake(a).info.Name = "Cloud Music"
		a.account = &music.Account{ID: "1", Name: "Alex"}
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
			giveCover(a, url, artFor(i))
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
		saveFrame(t, dir, "sc-liked.png", tt.Image())
	}

	// 5. Auto-Hiding Liquid Playbar 4-step sequence (Aurora hover -> Liquid neck -> Waveform -> Compact).
	{
		a := newTestApp()
		fake(a).info.Name = "Cloud Music"
		tracks := showcaseTracks(a)
		a.home = &music.Browse{Sections: []music.Section{{Title: "For You", Tracks: tracks[:4]}}}
		a.pl.Cue(tracks)
		a.pl.Seek(52 * time.Second)
		tt := ui.NewTester(a.view, 1180, 780)
		settled(tt)

		// Step 1: Bottom hover pastel aurora + frameless cascading chevrons.
		tt.MoveTo(ui.Point{X: 590, Y: 755})
		for range 20 {
			tt.Advance(20 * time.Millisecond)
		}
		tt.Frame()
		saveFrame(t, dir, "sc-playbar-aurora.png", tt.Image())

		// Step 2: Liquid-droplet emergence neck (skiper46).
		_ = tt.Click(T("Show Playbar"))
		tt.Frame()
		tt.Advance(85 * time.Millisecond)
		saveFrame(t, dir, "sc-playbar-morph.png", tt.Image())

		// Step 3: Expanded frosted dark Playbar with hover preview pill.
		settled(tt)
		if bar, ok := tt.Find("Progress"); ok {
			tt.MoveTo(ui.Point{X: bar.X + bar.W*0.62, Y: bar.Y + bar.H/2})
			tt.Advance(200 * time.Millisecond)
			tt.Frame()
		}
		saveFrame(t, dir, "sc-playbar-wave.png", tt.Image())

		// Step 4: Collapsed 328pt compact capsule with 3 warm-gold equalizer bars.
		a.pl.Hold(52 * time.Second)
		a.playbarExpanded.Set(false)
		settled(tt)
		saveFrame(t, dir, "sc-playbar-compact.png", tt.Image())
	}

	// 6. Now Playing Lyric Stage + Retro Vinyl + Retro Cassette with editorial artwork.
	{
		a := newTestApp()
		a.account = &music.Account{ID: "1", Name: "Alex"}
		tracks := showcaseTracks(a)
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
		saveFrame(t, dir, "sc-nowplaying.png", tt.Image())
	}
	for _, st := range []struct {
		id, file string
	}{
		{"vinyl", "sc-vinyl.png"},
		{"cassette", "sc-cassette.png"},
	} {
		a := newTestApp()
		a.settings.PlayerStyle = st.id
		a.pl.Cue(showcaseTracks(a))
		a.pl.SetLyrics(nil)
		a.pl.Hold(60 * time.Second)
		a.nowPlaying.Set(true)
		a.npPane.Set(paneQueue)
		tt := ui.NewTester(a.view, 1180, 780)
		tt.SetDark(true)
		settled(tt)
		saveFrame(t, dir, st.file, tt.Image())
	}

	// 7. Community Plugin Market (Light) & Glass Plugin Detail Modal (Dark), without "fake" card.
	{
		a := newTestApp()
		a.libs = nil
		a.allLibs = nil
		a.local = local.New(t.TempDir())
		addFake(a, a.local)
		a.local.AddFolders(t.TempDir())

		cloud := newFakeSource("cloud-music")
		cloud.info.Name = "Cloud Music"
		cloud.info.Version = "1.4.2"
		cloud.info.Settings = []music.Setting{
			{Key: "apiKey", Label: "API Key", Help: "Keys are free for personal use."},
		}
		a.library = addFake(a, cloud)
		a.libSig.Set(a.library)
		a.account = &music.Account{ID: "1", Name: "Alex"}

		wasAvatar := ownerAvatar
		ownerAvatar = func(owner string) string { return "avatar:" + owner }
		defer func() { ownerAvatar = wasAvatar }()
		a.art.art[sized("avatar:o", pluginTileSize*3)] = &artwork{bmp: ui.NewBitmap(artFor(1))}

		gh := addFake(a, githubPlugin(t))
		a.settings.PluginUpdates = map[string]string{gh.id: "v0.2.0"}

		tools := &guardedSource{fakeSource: newFakeSource("podcast-tools")}
		tools.info.Name = "Podcast Tools"
		tools.info.Version = "0.9.1"
		tools.perms.Process = []string{"ffmpeg"}
		tools.perms.Network = []string{"api.example.com"}
		tools.info.Settings = []music.Setting{
			{Key: "apiKey", Label: "API Key", Help: "Keys are free for personal use."},
			{Key: "quality", Label: "Audio Quality", Type: "select", Options: []music.SettingOption{{Value: "high", Label: "High"}, {Value: "lossless", Label: "Lossless"}}},
		}
		toolsLib := addFake(a, tools)

		a.route.Set(route{page: pagePlugins, src: a.library.id})
		tt := ui.NewTester(a.view, 1180, 780)
		tt.SetDark(false)
		settled(tt)
		saveFrame(t, dir, "sc-plugins-market.png", tt.Image())

		tt.SetDark(true)
		a.openPluginDetail(toolsLib)
		settled(tt)
		saveFrame(t, dir, "sc-plugin-modal.png", tt.Image())
	}
}
