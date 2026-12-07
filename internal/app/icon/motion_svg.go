package icon

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

type motionAsset struct {
	Effects json.RawMessage `json:"fx"`
	SVG     string          `json:"svg"`
}

// Motion is the vendored artwork and effects for one icon variant.
type Motion struct {
	still   *ui.SVG
	root    artNode
	effects []effect
	fill    bool
	ghosts  map[string]bool
	span    float64
}

var motions = sync.OnceValue(func() map[*ui.SVG]*Motion {
	body, err := artwork.ReadFile("motion.json")
	if err != nil {
		panic(err)
	}
	var assets map[string]motionAsset
	if err := json.Unmarshal(body, &assets); err != nil {
		panic(err)
	}
	result := make(map[*ui.SVG]*Motion, len(assets))
	for name, asset := range assets {
		m, err := loadMotion(name, asset)
		if err != nil {
			panic(fmt.Errorf("load Kubai motion %s: %w", name, err))
		}
		result[m.still] = m
	}
	return result
})

// MotionOf looks up motion for a vendored SVG. App-specific glyphs have none.
func MotionOf(svg *ui.SVG) *Motion { return motions()[svg] }

func loadMotion(name string, asset motionAsset) (*Motion, error) {
	m := &Motion{still: Must(name), fill: !strings.HasPrefix(name, "outline/"), ghosts: map[string]bool{}}
	var list []json.RawMessage
	if len(asset.Effects) > 0 && asset.Effects[0] == '[' {
		if err := json.Unmarshal(asset.Effects, &list); err != nil {
			return nil, err
		}
	} else if len(asset.Effects) > 0 {
		list = []json.RawMessage{asset.Effects}
	}
	if err := xml.Unmarshal([]byte(asset.SVG), &m.root); err != nil {
		return nil, err
	}
	targets := make(map[string][]*artNode)
	m.root.index(targets, m.ghosts)
	draw := map[string]bool{}
	for _, raw := range list {
		p, err := compileEffect(raw, m.fill)
		if err != nil {
			return nil, err
		}
		length := p.duration()
		if length <= 0 {
			return nil, fmt.Errorf("unknown or empty effect %q", p.kind)
		}
		if p.badge && len(p.groups) > 0 && len(p.groups[0]) > 0 {
			center := badgeCenter(targets[p.groups[0][0]])
			p.origin = &center
		}
		m.span = max(m.span, length)
		m.effects = append(m.effects, p)
		if p.kind == "draw" && !m.fill {
			for _, group := range p.groups {
				for _, layer := range group {
					draw[layer] = true
				}
			}
		}
	}
	if err := m.root.prepare(draw, false); err != nil {
		return nil, err
	}
	return m, nil
}

// Duration is the length of one cycle, including for upstream looping effects.
func (m *Motion) Duration() time.Duration {
	return time.Duration(m.span * float64(time.Millisecond))
}

// Frame returns the posed artwork while playing and the original SVG at rest.
func (m *Motion) Frame(t time.Duration) *ui.SVG {
	if t < 0 || t >= m.Duration() {
		return m.still
	}
	return ui.MustParseSVG([]byte(m.svgAt(float64(t) / float64(time.Millisecond))))
}

func (m *Motion) poses(ms float64) map[string]pose {
	out := map[string]pose{}
	for _, p := range m.effects {
		for i, group := range p.groups {
			next := p.at(ms, i)
			if next.draw.set && m.fill {
				w := next.draw.value
				next.opacity(w)
				next.values[scale] = 0.7 + 0.3*w
				next.draw = optional{}
			}
			for _, name := range group {
				prev, ok := out[name]
				if !ok {
					prev = restPose()
				}
				prev.merge(next)
				out[name] = prev
			}
		}
	}
	return out
}

func (m *Motion) svgAt(ms float64) string {
	var b strings.Builder
	poses := m.poses(ms)
	b.Grow(len(m.root.head) + 1024)
	b.WriteString(m.root.head)
	b.WriteByte('>')
	// The upstream scan shares the rectangular wipe across the picture layers.
	for _, p := range poses {
		if p.clipX.set || p.clipY.set {
			b.WriteString(`<defs><clipPath id="kubai-wipe" clipPathUnits="userSpaceOnUse"><rect x="-6" y="-6" width="`)
			appendSVGNumber(&b, clipSide(p.clipX))
			b.WriteString(`" height="`)
			appendSVGNumber(&b, clipSide(p.clipY))
			b.WriteString(`"/></clipPath></defs>`)
			break
		}
	}
	for i := range m.root.Children {
		m.root.Children[i].write(&b, poses, m.ghosts, restPose(), optional{})
	}
	b.WriteString("</svg>")
	return b.String()
}

func clipSide(v optional) float64 {
	if v.set {
		return max(0, v.value+6)
	}
	return 36
}

type artNode struct {
	XMLName      xml.Name
	Attrs        []xml.Attr `xml:",any,attr"`
	Children     []artNode  `xml:",any"`
	key, head, d string
	hidden       bool
	path         []pathSegment
	length       float64
}

func (n *artNode) index(targets map[string][]*artNode, ghosts map[string]bool) {
	for _, attr := range n.Attrs {
		switch attr.Name.Local {
		case "data-l":
			n.key = attr.Value
		case "opacity":
			n.hidden = attr.Value == "0"
		}
	}
	if n.key != "" {
		targets[n.key] = append(targets[n.key], n)
		ghosts[n.key] = ghosts[n.key] || n.hidden
	}
	for i := range n.Children {
		n.Children[i].index(targets, ghosts)
	}
}

func (n *artNode) prepare(draw map[string]bool, draws bool) error {
	draws = draws || draw[n.key]
	var head bytes.Buffer
	head.WriteByte('<')
	head.WriteString(n.XMLName.Local)
	for _, attr := range n.Attrs {
		switch attr.Name.Local {
		case "data-l", "data-vc", "data-variant", "data-s", "pathLength":
			continue
		case "d":
			n.d = attr.Value
			continue
		case "opacity":
			if n.key != "" && n.hidden {
				continue
			}
		}
		head.WriteByte(' ')
		head.WriteString(attr.Name.Local)
		head.WriteString(`="`)
		if err := xml.EscapeText(&head, []byte(attr.Value)); err != nil {
			return err
		}
		head.WriteByte('"')
	}
	n.head = head.String()
	if n.d != "" {
		var err error
		n.path, err = readPath(n.d)
		if err != nil {
			return err
		}
		if draws {
			n.length, err = pathLength(n.path)
			if err != nil {
				return err
			}
		}
	}
	for i := range n.Children {
		if err := n.Children[i].prepare(draw, draws); err != nil {
			return err
		}
	}
	return nil
}

func (n *artNode) write(b *strings.Builder, poses map[string]pose, ghosts map[string]bool, bend pose, draw optional) {
	b.WriteString(n.head)
	if p, ok := poses[n.key]; ok {
		writeTransform(b, p)
		if p.hasAlpha {
			writeNumberAttr(b, "opacity", clamp(p.values[alpha]))
		} else if ghosts[n.key] {
			b.WriteString(` opacity="0"`)
		}
		if p.clipX.set || p.clipY.set {
			b.WriteString(` clip-path="url(#kubai-wipe)"`)
		}
		if math.Abs(p.values[bendX]-1) > 1e-6 || math.Abs(p.values[bendY]-1) > 1e-6 {
			bend = p
		}
		if p.draw.set {
			draw = p.draw
		}
	} else if n.hidden && n.key != "" {
		b.WriteString(` opacity="0"`)
	}
	if n.d != "" {
		b.WriteString(` d="`)
		if bend.values[bendX] == 1 && bend.values[bendY] == 1 {
			b.WriteString(n.d)
		} else {
			writeBend(b, n.path, bend)
		}
		b.WriteByte('"')
		if draw.set && n.length > 0 {
			if draw.value < 0.01 {
				b.WriteString(` stroke-opacity="0"`)
			} else if roundSVG(clamp(draw.value)) < 1 {
				b.WriteString(` stroke-dasharray="`)
				appendSVGNumber(b, roundSVG(clamp(draw.value))*n.length)
				b.WriteByte(' ')
				appendSVGNumber(b, 2*n.length)
				b.WriteByte('"')
			}
		}
	}
	if len(n.Children) == 0 {
		b.WriteString("/>")
		return
	}
	b.WriteByte('>')
	for i := range n.Children {
		n.Children[i].write(b, poses, ghosts, bend, draw)
	}
	b.WriteString("</")
	b.WriteString(n.XMLName.Local)
	b.WriteByte('>')
}

func writeNumberAttr(b *strings.Builder, name string, value float64) {
	b.WriteByte(' ')
	b.WriteString(name)
	b.WriteString(`="`)
	appendSVGNumber(b, value)
	b.WriteByte('"')
}

func writeTransform(b *strings.Builder, p pose) {
	x, y, r := p.values[moveX], p.values[moveY], p.values[rotate]
	sx, sy := p.values[scale]*p.values[scaleX], p.values[scale]*p.values[scaleY]
	if x == 0 && y == 0 && r == 0 && sx == 1 && sy == 1 {
		return
	}
	o := p.pivot()
	b.WriteString(` transform="translate(`)
	appendSVGNumber(b, x+o[0])
	b.WriteByte(' ')
	appendSVGNumber(b, y+o[1])
	b.WriteString(") rotate(")
	appendSVGNumber(b, r)
	b.WriteString(") scale(")
	appendSVGNumber(b, sx)
	b.WriteByte(' ')
	appendSVGNumber(b, sy)
	b.WriteString(") translate(")
	appendSVGNumber(b, -o[0])
	b.WriteByte(' ')
	appendSVGNumber(b, -o[1])
	b.WriteString(`)"`)
}

// Kubai uses the part's bounding box in the browser, falling back to the
// bounds of its path endpoints and control points for parts inside masks.
func badgeCenter(nodes []*artNode) [2]float64 {
	if len(nodes) == 0 {
		return [2]float64{12, 12}
	}
	var low = [2]float64{math.Inf(1), math.Inf(1)}
	var high = [2]float64{math.Inf(-1), math.Inf(-1)}
	var visit func(*artNode)
	visit = func(n *artNode) {
		var segments []pathSegment
		for _, attr := range n.Attrs {
			if attr.Name.Local == "d" {
				segments, _ = readPath(attr.Value)
				break
			}
		}
		pathBounds(segments, &low, &high)
		for i := range n.Children {
			visit(&n.Children[i])
		}
	}
	visit(nodes[0])
	if low[0] <= high[0] {
		return [2]float64{roundSVG((low[0] + high[0]) / 2), roundSVG((low[1] + high[1]) / 2)}
	}
	return [2]float64{12, 12}
}

func pathBounds(segments []pathSegment, low, high *[2]float64) {
	var x, y, sx, sy float64
	for _, seg := range segments {
		px, py := x, y
		rel := seg.command >= 'a'
		add := func(a, b float64) {
			if rel {
				a, b = px+a, py+b
			}
			x, y = a, b
			low[0], low[1] = min(low[0], x), min(low[1], y)
			high[0], high[1] = max(high[0], x), max(high[1], y)
		}
		a := seg.args
		switch seg.command | 32 {
		case 'h':
			if rel {
				add(a[0], 0)
			} else {
				add(a[0], y)
			}
		case 'v':
			if rel {
				add(0, a[0])
			} else {
				add(x, a[0])
			}
		case 'a':
			add(a[5], a[6])
		case 'z':
			x, y = sx, sy
		default:
			for i := 0; i < len(a); i += 2 {
				add(a[i], a[i+1])
			}
			if seg.command|32 == 'm' && seg.explicit {
				sx, sy = x, y
			}
		}
	}
}
