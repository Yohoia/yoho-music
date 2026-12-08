package app

import (
	"image"
	"image/draw"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/music"
	"yoho-music/internal/player"
)

// The drift eases in as the music plays and glides to a stop as it
// pauses; the bass swells and settles.
func TestBackdropDrifts(t *testing.T) {
	var bd backdropCache
	now := time.Unix(0, 0)
	var quiet [player.Bands]float32
	for range 120 {
		now = now.Add(backdropFrame)
		bd.step(now, true, quiet, true)
	}
	if bd.speed != 1 || bd.drift <= 0 {
		t.Fatalf("playing: speed %v, drift %v", bd.speed, bd.drift)
	}
	var loud [player.Bands]float32
	for i := range loud {
		loud[i] = 1
	}
	now = now.Add(backdropFrame)
	bd.step(now, true, loud, true)
	if bd.level.group(0, 6) <= 0.2 {
		t.Errorf("bass %v on a beat", bd.level.group(0, 6))
	}
	moving := true
	for range 120 {
		now = now.Add(backdropFrame)
		moving = bd.step(now, false, quiet, false)
	}
	if moving || bd.speed != 0 {
		t.Errorf("paused: still moving, speed %v", bd.speed)
	}
	at := bd.drift
	now = now.Add(time.Second)
	bd.step(now, false, quiet, false)
	if bd.drift != at {
		t.Error("drifted while paused")
	}
}

// With MM_FRAMES set, saves the fog of a few covers' colors as it drifts,
// and on a beat, one row a color.
func TestBackdropDriftFrames(t *testing.T) {
	dir := os.Getenv("MM_FRAMES")
	if dir == "" {
		t.Skip()
	}
	const w, h = 300, 420
	var rows []*image.RGBA
	for _, tint := range []style.Color{style.RGB(220, 120, 160), style.RGB(90, 140, 220), style.RGB(240, 200, 110)} {
		shots := []struct{ drift, bass float32 }{{0, 0}, {2, 0}, {4, 0}, {4, 0.9}}
		row := image.NewRGBA(image.Rect(0, 0, w*len(shots), h))
		for i, s := range shots {
			tt := ui.NewTester(func() {
				ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Draw(func(p *ui.Painter, r ui.Rect) { drawFog(p, r, tint, s.drift, s.bass) })
			}, w, h)
			tt.Frame()
			shot := tt.Image()
			draw.Draw(row, image.Rect(i*w, 0, (i+1)*w, h), shot, shot.Bounds().Min, draw.Src)
		}
		rows = append(rows, row)
	}
	out := image.NewRGBA(image.Rect(0, 0, rows[0].Bounds().Dx(), h*len(rows)))
	for i, r := range rows {
		draw.Draw(out, image.Rect(0, i*h, r.Bounds().Dx(), (i+1)*h), r, image.Point{}, draw.Src)
	}
	saveFrame(t, dir, "drift.png", out)
}

// Collection detail pages let their blurred cover backdrop reach y=0 without
// the paper header fade bleaching the top 64pt strip white: headerBackdrop used
// to paint headerFadeGradient (0.88->0.74->0 paper) over collectionBackdrop.
func TestCollectionBackdropReachesTopEdge(t *testing.T) {
	for _, dark := range []bool{false, true} {
		a := newTestApp()
		giveCover(a, "cover:green", coverImage(style.RGB(20, 210, 115), style.RGB(45, 225, 140)))
		var tracks []music.Track
		for i := range 20 {
			tracks = append(tracks, song(string(rune('a'+i)), "Song"))
		}
		a.playlists["10"] = &music.Playlist{
			ID: "10", Name: "New Songs", ImageURL: "cover:green", Tracks: tracks,
		}
		a.route.Set(route{page: pagePlaylist, src: "fake", id: "10"})
		tt := ui.NewTester(a.view, 1180, 780)
		tt.SetDark(dark)
		settled(tt)

		checkTopMatchesBelow := func(stage string) {
			t.Helper()
			img := tt.Image()
			scale := float32(img.Bounds().Dx()) / 1180
			// Sample horizontally at x=760 (clear of traffic lights, back button, and cover).
			x := int(760 * scale)
			topY := int(16 * scale)
			belowY := int((detailHeaderHeight + 16) * scale)
			tr, tg, tb, _ := img.At(x, topY).RGBA()
			br, bg, bb, _ := img.At(x, belowY).RGBA()
			diff := func(u, v uint32) int {
				d := int(u>>8) - int(v>>8)
				if d < 0 {
					return -d
				}
				return d
			}
			// Before the fix, headerFadeGradient bleached topY ~30-50 levels closer
			// to pure white/paper than belowY; without it, both follow the smooth veil.
			if dr, dg, db := diff(tr, br), diff(tg, bg), diff(tb, bb); dr > 12 || dg > 12 || db > 12 {
				t.Fatalf("dark=%v %s: top header pixel rgb(%d,%d,%d) diverges from backdrop below rgb(%d,%d,%d)",
					dark, stage, tr>>8, tg>>8, tb>>8, br>>8, bg>>8, bb>>8)
			}
		}

		checkTopMatchesBelow("at-rest")

		// Scrolling activates the pure progressive blur without reintroducing a white strip.
		tt.Scroll(ui.Point{X: 760, Y: 400}, 0, 240)
		settled(tt)
		if !a.underTop.Peek() {
			t.Fatalf("dark=%v: expected underTop after scrolling playlist", dark)
		}
		checkTopMatchesBelow("scrolled")
	}
}
