// Copyright (c) 2026 Kubai087 and the Kubai Icons contributors.
// The path bend follows kubai-icons v3.0.1 line-motion.js. See LICENSE-KUBAI-ICONS.

package icon

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

var pathTokens = regexp.MustCompile(`(?i)[a-z]|-?(?:\d+\.?\d*|\.\d+)(?:e[-+]?\d+)?`)

type pathSegment struct {
	command  byte
	explicit bool
	args     []float64
}

func readPath(d string) ([]pathSegment, error) {
	tokens := pathTokens.FindAllString(d, -1)
	var segments []pathSegment
	var command byte
	for len(tokens) > 0 {
		explicit := len(tokens[0]) == 1 && tokens[0][0]|32 >= 'a' && tokens[0][0]|32 <= 'z'
		if explicit {
			command = tokens[0][0]
			tokens = tokens[1:]
		}
		n := 0
		switch command | 32 {
		case 'm', 'l', 't':
			n = 2
		case 'h', 'v':
			n = 1
		case 'c':
			n = 6
		case 's', 'q':
			n = 4
		case 'a':
			n = 7
		case 'z':
			if explicit {
				segments = append(segments, pathSegment{command: command, explicit: true})
				continue
			}
		}
		if n == 0 || len(tokens) < n {
			return nil, fmt.Errorf("invalid path command %c in %q", command, d)
		}
		a := make([]float64, n)
		for i, token := range tokens[:n] {
			var err error
			if a[i], err = strconv.ParseFloat(token, 64); err != nil {
				return nil, err
			}
		}
		segments = append(segments, pathSegment{command, explicit, a})
		tokens = tokens[n:]
	}
	return segments, nil
}

func roundSVG(v float64) float64 { return math.Round(v*1000) / 1000 }

func appendSVGNumber(b *strings.Builder, v float64) {
	// Also normalize negative zero, as the upstream SVG serializer does.
	b.WriteString(strconv.FormatFloat(roundSVG(v)+0, 'f', -1, 64))
}

// writeBend scales path coordinates around the pose's origin while preserving
// stroke width. Reflections invert the sweep flags of arcs.
func writeBend(b *strings.Builder, segments []pathSegment, p pose) {
	kx, ky := p.values[bendX], p.values[bendY]
	origin := p.pivot()
	for _, seg := range segments {
		if seg.explicit {
			b.WriteByte(seg.command)
		}
		rel := seg.command >= 'a'
		for i, v := range seg.args {
			if i > 0 || !seg.explicit {
				b.WriteByte(' ')
			}
			axis := i % 2
			switch seg.command | 32 {
			case 'v':
				axis = 1
			case 'a':
				switch i {
				case 0:
					appendSVGNumber(b, math.Abs(v*kx))
					continue
				case 1:
					appendSVGNumber(b, math.Abs(v*ky))
					continue
				case 2, 3, 4:
					if i == 4 && kx*ky < 0 {
						v = 1 - v
					}
					appendSVGNumber(b, v)
					continue
				default:
					axis = (i - 5) % 2
				}
			}
			k := [2]float64{kx, ky}[axis]
			if rel {
				appendSVGNumber(b, v*k)
			} else {
				o := origin[axis]
				appendSVGNumber(b, o+(v-o)*k)
			}
		}
	}
}

// The SVG renderer uses absolute dash lengths, while Kubai specifies its
// outline draw in fractions of pathLength. Measure each eligible path once.
func pathLength(segments []pathSegment) (float64, error) {
	var length, x, y, sx, sy float64
	for _, seg := range segments {
		a := seg.args
		px, py := x, y
		rel := seg.command >= 'a'
		point := func(x2, y2 float64) (float64, float64) {
			if rel {
				return px + x2, py + y2
			}
			return x2, y2
		}
		switch seg.command | 32 {
		case 'm', 'l':
			x, y = point(a[0], a[1])
			if seg.command|32 == 'm' && seg.explicit {
				sx, sy = x, y
				continue
			}
		case 'h':
			x, _ = point(a[0], 0)
		case 'v':
			_, y = point(0, a[0])
		case 'a':
			x, y = point(a[5], a[6])
			length += arcLength(px-x, py-y, a)
			continue
		case 'z':
			x, y = sx, sy
		default:
			return 0, fmt.Errorf("unsupported outline draw command %c", seg.command)
		}
		length += math.Hypot(x-px, y-py)
	}
	return length, nil
}

// arcLength converts SVG endpoint coordinates to the ellipse's angle range.
func arcLength(dx, dy float64, a []float64) float64 {
	rx, ry := math.Abs(a[0]), math.Abs(a[1])
	if rx == 0 || ry == 0 || dx == 0 && dy == 0 {
		return math.Hypot(dx, dy)
	}
	sin, cos := math.Sincos(a[2] * math.Pi / 180)
	x := (cos*dx + sin*dy) / 2
	y := (-sin*dx + cos*dy) / 2
	ratio := math.Hypot(x/rx, y/ry)
	if ratio > 1 {
		rx, ry = rx*ratio, ry*ratio
	}
	x, y = x/rx, y/ry
	r2 := x*x + y*y
	c := math.Sqrt(max(0, (1-r2)/r2))
	if a[3] == a[4] {
		c = -c
	}
	cx, cy := c*y, -c*x
	start, end := math.Atan2(y-cy, x-cx), math.Atan2(-y-cy, -x-cx)
	span := end - start
	if a[4] == 1 && span < 0 {
		span += tau
	} else if a[4] == 0 && span > 0 {
		span -= tau
	}
	const slices = 64
	step := span / slices
	var length float64
	for i := range slices + 1 {
		s, c := math.Sincos(start + float64(i)*step)
		weight := 2.0
		if i == 0 || i == slices {
			weight = 1
		} else if i%2 != 0 {
			weight = 4
		}
		length += weight * math.Hypot(rx*s, ry*c)
	}
	return length * math.Abs(step) / 3
}
