// Copyright (c) 2026 Kubai087 and the Kubai Icons contributors.
// Port of kubai-icons v3.0.1 packages/core/src/line-motion.js. See LICENSE-KUBAI-ICONS.

package icon

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
)

const (
	tau        = 2 * math.Pi
	keySegment = 150  // milliseconds
	keyHome    = 0.42 // seconds
)

func clamp(v float64) float64 { return min(1, max(0, v)) }

// impulse peaks at one after a kick, then swings back and dies away.
func impulse(t, hz, z float64) float64 {
	if t <= 0 {
		return 0
	}
	w := tau * hz
	wd := w * math.Sqrt(1-z*z)
	tp := math.Atan(wd/(z*w)) / wd
	peak := math.Exp(-z*w*tp) * math.Sin(wd*tp)
	return math.Exp(-z*w*t) * math.Sin(wd*t) / peak
}

// settle springs from one back to zero with a little overshoot.
func settle(t, hz, z float64) float64 {
	if t <= 0 {
		return 1
	}
	w := tau * hz
	wd := w * math.Sqrt(1-z*z)
	return math.Exp(-z*w*t) * (math.Cos(wd*t) + (z*w/wd)*math.Sin(wd*t))
}

func easeOut(u float64) float64 { return 1 - math.Pow(1-clamp(u), 3) }

func inOut(u float64) float64 {
	u = clamp(u)
	if u < 0.5 {
		return 4 * u * u * u
	}
	return 1 - math.Pow(-2*u+2, 3)/2
}

// The channel order matches the upstream REST pose.
const (
	moveX = iota
	moveY
	rotate
	scale
	scaleX
	scaleY
	bendX
	bendY
	alpha
)

var channels = [...]string{"x", "y", "r", "s", "sx", "sy", "gx", "gy", "a"}
var restValues = [len(channels)]float64{0, 0, 0, 1, 1, 1, 1, 1, 1}

type optional struct {
	value float64
	set   bool
}

func some(v float64) optional { return optional{v, true} }

func (o optional) minimum(next optional) optional {
	if !o.set || next.set && next.value < o.value {
		return next
	}
	return o
}

type pose struct {
	values             [len(channels)]float64
	hasAlpha           bool
	draw, clipX, clipY optional
	origin             *[2]float64
}

func restPose() pose { return pose{values: restValues} }

func (p *pose) opacity(a float64) {
	p.values[alpha] = a
	p.hasAlpha = true
}

func (p *pose) merge(next pose) {
	for i := range p.values {
		if i <= rotate {
			p.values[i] += next.values[i]
		} else {
			p.values[i] *= next.values[i]
		}
	}
	p.hasAlpha = p.hasAlpha || next.hasAlpha
	p.draw = p.draw.minimum(next.draw)
	p.clipX = p.clipX.minimum(next.clipX)
	p.clipY = p.clipY.minimum(next.clipY)
	if next.origin != nil {
		p.origin = next.origin
	}
}

func (p pose) pivot() [2]float64 {
	if p.origin != nil {
		return *p.origin
	}
	return [2]float64{12, 12}
}

type effect struct {
	kind, dir, mode, axis string
	by, ghost, badge      bool
	origin                *[2]float64
	params                map[string][]float64
	groups                [][]string
}

func compileEffect(raw json.RawMessage, fill bool) (effect, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return effect{}, err
	}
	if fill && len(fields["fill"]) > 0 {
		var overrides map[string]json.RawMessage
		if err := json.Unmarshal(fields["fill"], &overrides); err != nil {
			return effect{}, err
		}
		for key, v := range overrides {
			fields[key] = v
		}
	}
	var p effect
	p.params = make(map[string][]float64)
	for name, v := range fields {
		var err error
		switch name {
		case "t":
			err = json.Unmarshal(v, &p.kind)
		case "dir":
			err = json.Unmarshal(v, &p.dir)
		case "mode":
			err = json.Unmarshal(v, &p.mode)
		case "axis":
			err = json.Unmarshal(v, &p.axis)
		case "by":
			err = json.Unmarshal(v, &p.by)
		case "ghost":
			err = json.Unmarshal(v, &p.ghost)
		case "oBadge":
			err = json.Unmarshal(v, &p.badge)
		case "o":
			err = json.Unmarshal(v, &p.origin)
		case "fill", "on":
			// The variant override was applied above. Grouping needs t and by.
		default:
			if bytes.Equal(v, []byte("null")) {
				continue
			}
			var values []float64
			if v[0] == '[' {
				err = json.Unmarshal(v, &values)
			} else {
				var value float64
				err = json.Unmarshal(v, &value)
				values = []float64{value}
			}
			p.params[name] = values
		}
		if err != nil {
			return effect{}, fmt.Errorf("effect field %s: %w", name, err)
		}
	}
	on := fields["on"]
	if len(on) == 0 || string(on) == `"all"` || string(on) == "null" {
		p.groups = [][]string{{"all"}}
		return p, nil
	}
	var targets []json.RawMessage
	if err := json.Unmarshal(on, &targets); err != nil {
		return effect{}, err
	}
	for _, target := range targets {
		var names []string
		if target[0] == '[' {
			if err := json.Unmarshal(target, &names); err != nil {
				return effect{}, err
			}
		} else {
			var name string
			if err := json.Unmarshal(target, &name); err != nil {
				return effect{}, err
			}
			names = []string{name}
		}
		p.groups = append(p.groups, names)
	}
	switch p.kind {
	case "draw", "variable", "turn", "leaf", "scan":
		return p, nil
	}
	if !p.by {
		var flat []string
		for _, g := range p.groups {
			flat = append(flat, g...)
		}
		p.groups = [][]string{flat}
	}
	return p, nil
}

func (p effect) number(key string, fallback float64) float64 {
	if v := p.params[key]; len(v) != 0 {
		return v[0]
	}
	return fallback
}

func (p effect) stagger(i int, fallback float64) float64 {
	if p.by {
		return float64(i) * p.number("stagger", fallback)
	}
	return 0
}

func (p effect) keyTime() float64 {
	if ms := p.number("ms", 0); ms != 0 {
		return ms
	}
	n := 1
	for _, key := range channels {
		n = max(n, len(p.params[key]))
	}
	return 190 + float64(n-1)*keySegment
}

func (p effect) variablePeriod(n int) float64 {
	return 120 + float64(n)*p.number("step", 160) + 460
}

func (p effect) duration() float64 {
	n := len(p.groups)
	switch p.kind {
	case "bounce":
		return 720 + p.stagger(n-1, 90)
	case "beat":
		return 760
	case "wiggle":
		return 1000 + p.number("delay", 0)
	case "shake":
		return p.number("ms", 520)
	case "rotate":
		if math.Abs(p.number("deg", 360)) >= 180 {
			return 1050
		}
		return 820
	case "flip":
		return 820 * p.number("turns", 1)
	case "orbit":
		return 700 * p.number("turns", 1)
	case "draw":
		return 380 + float64(n-1)*p.number("stagger", 150) + 40
	case "variable":
		return p.variablePeriod(n)
	case "from":
		return 760 + p.number("delay", 0) + p.stagger(n-1, 80)
	case "keys":
		end := p.keyTime() + keyHome*1000
		if p.number("ms", 0) == 0 && p.by {
			end += 70
		}
		return end
	case "turn":
		return p.number("ms", 1100)
	case "leaf":
		return p.number("ms", 560) + float64(n-1)*p.number("stagger", 200)
	case "scan":
		return 2*p.number("ms", 460) + p.number("hold", 200) + 120
	}
	return 0
}

func (p effect) at(t float64, i int) pose {
	out := restPose()
	out.origin = p.origin
	switch p.kind {
	case "bounce":
		u := (t - p.stagger(i, 90)) / 1000
		amp := p.number("amp", 1.6)
		lift, pre := impulse(u-0.07, 1.9, 0.45), 0.0
		if u > 0 && u < 0.07 {
			pre = math.Sin(math.Pi * u / 0.07)
		}
		land := impulse(u-0.07, 3.8, 0.5)
		out.values[moveY] = -amp * max(lift, -0.35)
		if p.dir == "down" {
			out.values[moveY] = amp * lift
		}
		out.values[scaleY] = 1 - 0.07*pre + 0.03*max(land, -0.6)
		out.values[scaleX] = 1 + 0.04*pre
	case "beat":
		beat := func(c float64) float64 {
			u := (t - c) / 200
			if u > 0 && u < 1 {
				b := math.Sin(math.Pi * u)
				return b * b
			}
			return 0
		}
		amp := p.number("amp", 0.12)
		tail := impulse((t-420)/1000, 3, 0.5)
		out.values[scale] = 1 + amp*beat(0) + amp*0.7*beat(240) + 0.015*max(0, tail)
	case "wiggle":
		u := (t - p.number("delay", 0)) / 1000
		if u > 0 {
			hz := p.number("hz", 3)
			env := math.Exp(-u*3.6) * clamp(u/0.05)
			out.values[rotate] = p.number("deg", 10) * env * math.Sin(tau*hz*u)
		}
	case "shake":
		u := t / p.number("ms", 520)
		out.values[moveX] = p.number("x", 0.7) * math.Sin(tau*7*u) * math.Sin(math.Pi*clamp(u))
	case "rotate":
		deg := p.number("deg", 360)
		hz, z := 1.9, 0.5
		if math.Abs(deg) >= 180 {
			hz, z = 1.25, 0.62
		}
		out.values[rotate] = deg * (1 - settle(t/1000, hz, z))
		out.values[scale] = 1 - p.number("dip", 0)*clamp(t/50)*clamp((p.duration()-t)/260)
	case "flip":
		q := tau * p.number("turns", 1) * inOut(t/p.duration())
		out.values[scaleX] = math.Cos(q)
	case "orbit":
		q := tau * p.number("turns", 1) * inOut(t/p.duration())
		r := p.number("R", 0.9)
		out.values[moveX], out.values[moveY] = r*math.Sin(q), r*(math.Cos(q)-1)*0.9
	case "draw":
		out.draw = some(easeOut((t - float64(i)*p.number("stagger", 150)) / 380))
	case "variable":
		out.opacity(p.variable(t, i))
	case "from":
		u := (t - p.number("delay", 0) - p.stagger(i, 80)) / 1000
		k := settle(max(u, 0), p.number("hz", 2.2), p.number("z", 0.55))
		for j, key := range channels[:alpha] {
			if v := p.params[key]; len(v) > 0 {
				out.values[j] = restValues[j] + (v[0]-restValues[j])*k
			}
		}
		if a := p.params["a"]; len(a) > 0 {
			out.opacity(a[0] + (1-a[0])*easeOut(u/0.18))
		}
	case "keys":
		goTime := p.keyTime()
		t -= p.stagger(i, 70)
		for j, key := range channels {
			if v := p.params[key]; len(v) > 0 {
				out.values[j] = keyPose(v, j, p.ghost, t, goTime)
				out.hasAlpha = out.hasAlpha || j == alpha
			}
		}
	case "turn":
		const rad = math.Pi / 180
		at := p.params["at"][i]
		q := at + p.number("step", 0)*math.Mod(t, p.duration())/p.duration()
		e0, e1 := 70.0, 90.0
		if edge := p.params["edge"]; len(edge) == 2 {
			e0, e1 = edge[0], edge[1]
		}
		off := math.Abs(math.Mod(q+540, 360) - 180)
		out.values[bendX] = math.Sin(q*rad) / math.Sin(at*rad)
		out.opacity(1 - clamp((off-e0)/(e1-e0)))
	case "leaf":
		u := (t - float64(i)*p.number("stagger", 200)) / p.number("ms", 560)
		if u <= 0 || u >= 1 {
			out.opacity(0)
		} else {
			k := bendX
			if p.axis == "y" {
				k = bendY
			}
			out.values[k] = math.Cos(math.Pi * inOut(u))
			out.opacity(1)
		}
	case "scan":
		p.scan(t, i, &out)
	}
	return out
}

func (p effect) variable(t float64, i int) float64 {
	const dim = 0.25
	step := p.number("step", 160)
	period := p.variablePeriod(len(p.groups))
	q := math.Mod(t, period)
	fade := func(v float64) float64 { return clamp(v / 120) }
	if q < 120 {
		return 1 - (1-dim)*fade(q)
	}
	on := q - 120 - float64(i)*step
	if p.mode != "iterative" {
		return dim + (1-dim)*fade(on)
	}
	lit := fade(on)
	if on >= step*1.5 {
		lit = 1 - fade(on-step*1.5)
	}
	return dim + (1-dim)*max(lit, fade(q-(period-140)))
}

func keyPose(v []float64, channel int, ghost bool, t, goTime float64) float64 {
	home := restValues[channel]
	if channel == alpha && ghost {
		home = 0
	}
	if t <= 0 {
		return home
	}
	last := v[len(v)-1]
	if t >= goTime {
		if channel == alpha {
			return last + (home-last)*easeOut((t-goTime)/(keyHome*600))
		}
		return home + (last-home)*settle((t-goTime)/1000, 2.2, 0.55)
	}
	point := func(i int) float64 {
		if i == 0 {
			return home
		}
		return v[i-1]
	}
	way := func(i int) int {
		a, b := point(i), point(i+1)
		if b > a {
			return 1
		}
		if b < a {
			return -1
		}
		return 0
	}
	seg := goTime / float64(len(v))
	a := min(len(v)-1, int(t/seg))
	b, d := a+1, way(a)
	if d != 0 {
		for a > 0 && way(a-1) == d {
			a--
		}
		for b < len(v) && way(b) == d {
			b++
		}
	}
	u := (t - float64(a)*seg) / (float64(b-a) * seg)
	ease := inOut
	if a == 0 {
		ease = easeOut
	}
	return point(a) + (point(b)-point(a))*ease(u)
}

func (p effect) scan(t float64, i int, out *pose) {
	const fade = 90
	sweep, hold := p.number("ms", 460), p.number("hold", 200)
	axis, clip, p0, p1 := moveX, &out.clipX, p.number("x0", 3), p.number("x1", 21)
	if p.axis == "y" {
		axis, clip, p0, p1 = moveY, &out.clipY, p.number("y0", 3), p.number("y1", 21)
	}
	back := t >= sweep+hold
	pos := p0
	switch {
	case t < sweep:
		pos = p1 + (p0-p1)*inOut(t/sweep)
	case back:
		pos = p0 + (p1-p0)*inOut((t-sweep-hold)/sweep)
	}
	if i > 0 {
		*clip = some(pos)
		return
	}
	a := clamp(t/60) * (1 - clamp((t-sweep+fade)/fade))
	if back {
		a = clamp((t-sweep-hold)/fade) * (1 - clamp((t-2*sweep-hold)/120))
	}
	out.values[axis] = pos - 12
	out.opacity(a)
}
