package icon

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The spring and each effect reproduce sampled poses and durations from the v3.0.1 JS engine.
func TestLineMotionMatchesUpstream(t *testing.T) {
	near := func(t *testing.T, field string, got, want float64) {
		t.Helper()
		if math.IsNaN(got) || math.Abs(got-want) > 1e-12 {
			t.Errorf("%s = %.15g, want %.15g", field, got, want)
		}
	}
	near(t, "impulse", impulse(0.2, 1.9, 0.45), 0.5646209346863413)
	near(t, "settle", settle(0.28, 1.25, 0.62), 0.16031135328645837)
	for _, c := range []struct {
		spec         string
		ms           float64
		group        int
		wantDuration float64
		want         map[string]float64
	}{
		{`{"t":"bounce"}`, 150, 0, 720, map[string]float64{"y": -1.531493104632606, "sy": 1.0243154795299279, "sx": 1}},
		{`{"t":"bounce","by":true,"amp":1.3,"dir":"down","stagger":70,"on":["a","b","c"]}`, 200, 1, 860, map[string]float64{"y": 1.098046240619895, "sy": 1.029307197899751}},
		{`{"t":"beat"}`, 340, 0, 760, map[string]float64{"s": 1.084}},
		{`{"t":"wiggle","deg":28,"hz":2,"delay":20}`, 130, 0, 1020, map[string]float64{"r": 18.510405118081344}},
		{`{"t":"shake","x":1.2,"ms":400}`, 130, 0, 400, map[string]float64{"x": 1.0105712988667903}},
		{`{"t":"rotate","dip":0.07}`, 170, 0, 1050, map[string]float64{"r": 173.70555743692108, "s": 0.93}},
		{`{"t":"flip","turns":2}`, 310, 0, 1640, map[string]float64{"sx": 0.9429255567683659}},
		{`{"t":"orbit","R":0.9}`, 210, 0, 700, map[string]float64{"x": 0.5649222251616305, "y": -0.179445535730711}},
		{`{"t":"draw","stagger":120,"on":["a","b"]}`, 280, 1, 540, map[string]float64{"w": 0.805948388977985}},
		{`{"t":"variable","step":110,"on":["a","b","c"]}`, 300, 1, 910, map[string]float64{"a": 0.6875}},
		{`{"t":"variable","mode":"iterative","on":["a","b","c"]}`, 650, 1, 1060, map[string]float64{"a": 0.25}},
		{`{"t":"from","gx":0.4,"a":0,"x":2,"by":true,"on":["a","b","c"]}`, 195, 1, 920, map[string]float64{"x": 0.7341593519421705, "gx": 0.7797521944173489, "a": 0.9529106652949246}},
		{`{"t":"keys","x":[1,2,4],"a":[1,0.4],"ghost":true}`, 220, 0, 910, map[string]float64{"x": 3.3307890419808075, "a": 0.9989375175309607}},
		{`{"t":"keys","x":[1,2,-0.2],"by":true,"stagger":70,"on":[["a","b"],"c"]}`, 500, 1, 980, map[string]float64{"x": 0.2362264022643632}},
		{`{"t":"turn","on":["a","b","c"],"at":[-30.74,30.74,-92.22],"step":61.48,"ms":900,"edge":[66,90],"fill":{"edge":[38,54]}}`, 390, 1, 900, map[string]float64{"gx": 1.6478298360057717, "a": 0}},
		{`{"t":"leaf","axis":"y","stagger":140,"on":["a","b","c"]}`, 465, 1, 840, map[string]float64{"gy": -0.5989202359270661, "a": 1}},
		{`{"t":"scan","axis":"y","on":["a","b"]}`, 735, 0, 1240, map[string]float64{"y": -8.6879366318731, "a": 0.8333333333333334}},
		{`{"t":"scan","axis":"y","on":["a","b"]}`, 735, 1, 1240, map[string]float64{"clipY": 3.3120633681269007}},
	} {
		p, err := compileEffect(json.RawMessage(c.spec), true)
		if err != nil {
			t.Fatal(err)
		}
		t.Run(p.kind, func(t *testing.T) {
			near(t, "duration", p.duration(), c.wantDuration)
			got := p.at(c.ms, c.group)
			values := map[string]float64{"w": got.draw.value, "clipY": got.clipY.value}
			for i, key := range channels {
				values[key] = got.values[i]
			}
			for k, want := range c.want {
				near(t, k, values[k], want)
			}
		})
	}
}

// A geometry bend reflects arc sweep flags while scaling around the chosen origin.
func TestLineMotionBendsPathCoordinates(t *testing.T) {
	segments, err := readPath("M3 4a6 8 0 0 1 12 4L6 18h3v-2Z")
	if err != nil {
		t.Fatal(err)
	}
	p := restPose()
	p.values[bendX], p.values[bendY] = -0.5, 1.25
	var out strings.Builder
	writeBend(&out, segments, p)
	if got, want := out.String(), "M16.5 2a3 10 0 0 0 -6 5L15 19.5h-1.5v-2.5Z"; got != want {
		t.Errorf("bent path = %q, want %q", got, want)
	}
}

// A Solid draw moves the knockout with its matching layer and an Outline draw trims the stroke.
func TestLineMotionTargetsMaskAndStroke(t *testing.T) {
	store := MotionOf(Solid("store"))
	at := store.poses(100)
	p, ok := at["awning"]
	if !ok || p.values[bendY] == 1 || len(at) != 1 {
		t.Fatalf("expected a bend on the awning alone, got %v", at)
	}
	const bentAwning = `d="M3.875 6.977V5.287`
	if got := strings.Count(store.svgAt(100), bentAwning); got != 2 {
		t.Fatalf("bent awning should appear in the mask and in the drawing, got %d", got)
	}
	solid := MotionOf(Solid("rows")).poses(190)["h"]
	if !solid.hasAlpha || solid.values[alpha] != 0.875 || math.Abs(solid.values[scale]-0.9625) > 1e-12 || solid.draw.set {
		t.Errorf("expected the Solid draw to fade and scale its part, got %+v", solid)
	}
	outline := MotionOf(Outline("rows")).svgAt(190)
	if !strings.Contains(outline, `stroke-dasharray="14.438 33"`) {
		t.Errorf("the Outline draw did not convert its fractional stroke length: %s", outline)
	}
}

// Every vendored motion renders supported SVG at intermediate frames and recovers its original artwork at rest.
func TestVendoredLineMotionFrames(t *testing.T) {
	for name, svg := range all() {
		t.Run(name, func(t *testing.T) {
			m := MotionOf(svg)
			if m == nil || m.Duration() == 0 {
				t.Fatal("missing official motion")
			}
			for _, at := range []time.Duration{0, m.Duration() / 4, m.Duration() / 2, m.Duration() * 3 / 4} {
				frame, err := ui.ParseSVG([]byte(m.svgAt(float64(at) / float64(time.Millisecond))))
				if err != nil {
					t.Fatal(err)
				}
				if unsupported := frame.Unsupported(); len(unsupported) != 0 {
					t.Errorf("at %v, unsupported SVG features: %v", at, unsupported)
				}
			}
			if m.Frame(-1) != svg || m.Frame(m.Duration()) != svg || m.Frame(10*time.Second) != svg {
				t.Error("outside one cycle the animation must use the original SVG")
			}
		})
	}
}
