package app

import (
	"math"
	"math/rand/v2"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/local"
	"yoho-music/internal/music"
	"yoho-music/internal/player"
)

// Playbar visual tokens ([untitled] dark frosted glass capsule on both themes).
var (
	playbarWarmYellow    = style.Hex("#f5d033")
	playbarWavePlayed    = style.Hex("#e5e5ea")
	playbarWavePreview   = style.Hex("#9e9ea6")
	playbarWaveUnplayed  = style.Hex("#636369")
	playbarSurfaceFill   = style.LightDark(style.RGBA(24, 24, 27, 0.80), style.RGBA(32, 32, 36, 0.76))
	playbarSurfaceBorder = style.LightDark(style.RGBA(255, 255, 255, 0.14), style.RGBA(255, 255, 255, 0.16))
	playbarSurfaceShadow = style.LightDark(style.RGBA(0, 0, 0, 0.24), style.RGBA(0, 0, 0, 0.48))
	playbarVolFill       = style.RGBA(56, 56, 62, 0.84)
	playbarVolBorder     = style.RGBA(255, 255, 255, 0.16)

	playbarBtnTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 140 * time.Millisecond}, Colors: true, Pose: true})
	playbarAddTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut}, Pose: true})

	// Idle auto-hide delay for the floating Playbar when playback is paused.
	playbarIdleHideDelay = 30 * time.Second

	// skiper46 two-stage liquid-droplet appear & reverse-order hide curves.
	playbarDropLiftIn    = ui.Animation{Spring: ui.SpringOptions{Duration: 360 * time.Millisecond, Bounce: 0.24}}
	playbarDropExpandIn  = ui.Animation{Delay: 85 * time.Millisecond, Spring: ui.SpringOptions{Duration: 420 * time.Millisecond, Bounce: 0.20}}
	playbarDropContentIn = ui.Animation{Delay: 155 * time.Millisecond, Duration: 200 * time.Millisecond, Ease: ui.EaseOut}

	playbarDropContentOut = ui.Animation{Duration: 100 * time.Millisecond, Ease: ui.EaseIn}
	playbarDropExpandOut  = ui.Animation{Duration: 210 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)}
	playbarDropLiftOut    = ui.Animation{Delay: 120 * time.Millisecond, Duration: 280 * time.Millisecond, Ease: ui.CubicBezier(0.45, 0, 0.85, 0.35)}

	bottomMistMask = &ui.LinearGradient{
		Angle: 0,
		From:  style.RGB(0, 0, 0),
		To:    style.Transparent,
		Start: 0,
		End:   1,
	}
	bottomMistFade = ui.LinearGradient{
		Angle: 0,
		Stops: []ui.GradientStop{
			{Color: style.LightDark(style.RGBA(255, 255, 255, 0.72), style.RGBA(21, 21, 23, 0.72)), At: 0},
			{Color: style.LightDark(style.RGBA(255, 255, 255, 0.32), style.RGBA(21, 21, 23, 0.32)), At: 0.55},
			{Color: style.LightDark(style.RGBA(255, 255, 255, 0), style.RGBA(21, 21, 23, 0)), At: 1},
		},
	}
)

const (
	playbarMonoFont    = "SF Mono, Menlo, monospace"
	playbarPillHeight  = 60
	playbarPillRadius  = 30
	playbarCompactW    = 328
	playbarMaxW        = 900
	playbarCoverSize   = 44
	playbarBottomInset = 20
	bottomMistHeight   = 72
	playbarSpinDPS     = 36.0 // degrees per second for rotating circular artwork
	playbarFramePeriod = time.Second / 30
)

// playbarSpinState advances the circular artwork rotation and compact equalizer
// phase purely at paint time, keeping idle frame requests at zero.
type playbarSpinState struct {
	angle float64
	last  time.Time
}

func (s *playbarSpinState) step(now time.Time, active bool) float32 {
	if !active {
		s.last = time.Time{}
		return float32(s.angle)
	}
	if !s.last.IsZero() {
		dt := now.Sub(s.last).Seconds()
		if dt > 0 && dt < 0.25 {
			s.angle = math.Mod(s.angle+dt*playbarSpinDPS, 360)
		}
	}
	s.last = now
	return float32(s.angle)
}

// paintFrostedCapsule paints the translucent dark tint, subtle top white sheen,
// and crisp 1px rim over a glass.Blur material.
func paintFrostedCapsule(p *ui.Painter, r ui.Rect, radius float32, fill, border style.Color, sheenTop, sheenBot float32) {
	p.Fill(r, p.Theme().Resolve(fill), radius)
	p.FillGradient(r, ui.LinearGradient{
		Angle: 180,
		From:  white.Alpha(sheenTop),
		To:    white.Alpha(sheenBot),
	}, radius)
	p.Border(r, p.Theme().Resolve(border), 1, radius)
}

// waveformHeights generates deterministic [untitled]-style needle heights for a track.
func waveformHeights(seed string, count int) []float32 {
	if seed == "" {
		seed = "yoho"
	}
	h := uint32(2166136261)
	for i := 0; i < len(seed); i++ {
		h ^= uint32(seed[i])
		h *= 16777619
	}
	bars := make([]float32, count)
	for i := 0; i < count; i++ {
		h ^= h << 13
		h ^= h >> 17
		h ^= h << 5
		r1 := float32(h%1000) / 1000.0
		h ^= h << 13
		h ^= h >> 17
		h ^= h << 5
		r2 := float32(h%1000) / 1000.0
		t := float64(i) / float64(max(1, count-1))
		edge := float32(0.38 + 0.62*math.Sin(t*math.Pi))
		phrase := float32(0.76 + 0.24*math.Sin(t*math.Pi*5.2+float64(seed[0]%7)))
		amp := (0.14 + 0.86*(0.65*r1+0.35*r2)) * edge * phrase
		bars[i] = min(1, max(0.12, amp))
	}
	return bars
}

// scrubState is a progress bar's own: the value dragged, while it is, and
// the levels of the music its smoke follows.
type scrubState struct {
	v *ui.Signal[float64]
	// held is set while the pointer pressed on the bar is down, wherever
	// it has gone since: Pressed is false off the bar, which is thin.
	held   *ui.Signal[bool]
	active bool // dragged since press, to seek once let go
	level  barState
}

func (st *scrubState) init() {
	if st.v == nil {
		st.v = ui.NewSignal(0.0)
	}
	if st.held == nil {
		st.held = ui.NewSignal(false)
	}
}

func secs(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

func (a *app) watchScrub(st *scrubState) {
	st.init()
	ui.Watch(a.ps.pos.Get, func(pos, _ time.Duration) {
		if !st.active && !st.held.Peek() {
			st.v.Set(pos.Seconds())
		}
	})
}

func (a *app) scrubDuration() float64 {
	a.ps.dur.Get()
	return max(a.pl.Duration().Seconds(), 1)
}

// bindScrub seeks once a pointer drag ends, or immediately for other changes
// such as keyboard input. A view may also follow the pointer during the drag.
func (a *app) bindScrub(st *scrubState, slider ui.Element, followPointer func(float32)) {
	seek := func() {
		end := max(0, a.pl.Duration().Seconds()-1)
		a.pl.Seek(secs(min(st.v.Peek(), end)))
	}
	slider.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				st.held.Set(true)
				st.active = true
				if followPointer != nil {
					followPointer(ev.X)
				}
			}
		case ui.PointerMove:
			if st.active && followPointer != nil {
				followPointer(ev.X)
			}
		case ui.PointerRelease, ui.PointerCancel:
			if st.held.Peek() {
				st.held.Set(false)
			}
			if st.active {
				st.active = false
				seek()
			}
		}
	})
	slider.OnChange(func() {
		if !st.active && !st.held.Peek() {
			seek()
		}
		slider.Repaint()
	})
}

// scrubber shows how far the track is, and seeks where it is dragged or
// clicked: the bar thickens under the pointer, and its knob shows. With a
// smoke color, the bar is a comet while music plays: what has played is a
// streak brightening to the playhead, which glows and trails smoke that
// rises and fades, thicker as the music is louder. Used by Now Playing and Notch.
func (a *app) scrubber(st *scrubState, track, fill style.Color, height float32, smokeFn func() style.Color) ui.Element {
	a.watchScrub(st)
	pl := a.pl
	hovered := ui.NewSignal(false)

	s := ui.SliderBase(st.v, 0, a.scrubDuration).Style(style.Height(height), style.Cursor(style.CursorPointer)).FocusRing(false).Label(T("Progress"))
	s.OnHover(func(in bool) { hovered.Set(in) })
	a.bindScrub(st, s, nil)

	hot := ui.NewMemo(func() bool { return hovered.Get() || st.held.Get() })
	thick := ui.AnimateTo(func() float32 {
		if hot.Get() {
			return 6
		}
		return 4
	}, ui.Snappy)
	knob := ui.AnimateTo(func() float32 {
		if hot.Get() {
			return 1
		}
		return 0
	}, ui.Snappy)
	smoking := ui.AnimateTo(func() float32 {
		a.settingsRev.Get()
		var smoke style.Color
		if smokeFn != nil {
			smoke = smokeFn()
		}
		if smoke.IsSet() && smoke.A > 0 && a.settings.Smoke && a.ps.playing.Get() && !a.ps.loading.Get() && !st.held.Get() {
			return 1
		}
		return 0
	}, ui.Animation{Duration: 600 * time.Millisecond})

	// Repaint when animations or playback state change.
	ui.Effect(func() {
		thick.Get()
		knob.Get()
		smoking.Get()
		if smokeFn != nil {
			smokeFn()
		}
		st.v.Get()
		a.ps.seekRev.Get()
		a.ps.dur.Get()
		a.ps.playing.Get()
		a.ps.loading.Get()
		s.Repaint()
	})

	s.Draw(func(p *ui.Painter, r ui.Rect) {
		dur := pl.Duration().Seconds()
		at := st.v.Peek()
		if !st.active {
			at = pl.Position().Seconds()
		}
		frac := float32(0)
		if dur > 0 {
			frac = float32(min(1, max(0, at/dur)))
		}
		th := thick.Peek()
		kn := knob.Peek()
		sm := smoking.Peek()
		trColor := p.Theme().Resolve(track)
		flColor := p.Theme().Resolve(fill)
		var smoke style.Color
		if smokeFn != nil {
			smoke = ui.Untrack(smokeFn)
		}
		smColor := p.Theme().Resolve(smoke)

		y := r.Y + (r.H-th)/2
		head, cy := r.X+r.W*frac, r.Y+r.H/2
		p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: th}, trColor, th/2)
		// What has downloaded, a shade lighter.
		if got, ok := pl.Downloaded(); ok && float32(got) < 1 {
			p.Fill(ui.Rect{X: r.X, Y: y, W: r.W * float32(got), H: th}, trColor, th/2)
		}
		played := ui.Rect{X: r.X, Y: y, W: max(th, head-r.X), H: th}
		if sm > 0.01 {
			// A streak of light, brightest at the head.
			p.FillGradient(played, ui.LinearGradient{Angle: 90, Oklab: true,
				From: flColor.Mix(smColor, sm).Alpha(0.3), To: flColor.Mix(smColor, 0.8*sm)}, th/2)
			lv, live := pl.Levels()
			st.level.step(p.Now(), lv, live)
			bass := st.level.group(0, 6)
			drawSmoke(p, head, cy, p.Now(), bass, smColor, sm)
			// The glow of the head, swelling with the bass, and its core.
			glow := 9 + 8*bass
			p.Shadow(ui.Rect{X: head, Y: cy}, 0, 0, 0, glow, 2.5+2.5*bass, smColor.Alpha(0.95*sm))
			core := th * (1 + 0.25*bass)
			p.Fill(ui.Rect{X: head - core/2, Y: cy - core/2, W: core, H: core}, white.Mix(smColor, 0.15).Alpha(sm), core/2)
		} else {
			p.Fill(played, flColor, th/2)
		}
		if kn > 0.01 {
			k := 12 * kn
			p.Shadow(ui.Rect{X: head - k/2, Y: r.Y + (r.H-k)/2, W: k, H: k}, k/2, 0, 1, 3, 0, style.RGBA(0, 0, 0, 0.3))
			p.Fill(ui.Rect{X: head - k/2, Y: r.Y + (r.H-k)/2, W: k, H: k}, flColor, k/2)
		}
		switch {
		case sm > 0.01 && (pl.Playing() || sm < 1):
			p.RepaintAfter(playbarFramePeriod)
		case pl.Playing() && !st.active && dur > 0:
			perPixel := dur / float64(r.W*p.Scale())
			p.RepaintAfter(max(16*time.Millisecond, secs(perPixel)))
		}
	})
	return s
}

// Smoke from the playhead: wisps shed one after another, each drifting
// back along the bar and rising, growing and fading over its life.
const (
	smokeLife  = 1.4 // seconds
	smokeWisps = 24  // alive at once, at most
)

func drawSmoke(p *ui.Painter, x, y float32, now time.Time, loud float32, color style.Color, shown float32) {
	t := float64(now.UnixMilli()) / 1000
	interval := smokeLife / smokeWisps
	first := math.Floor(t / interval)
	for j := range smokeWisps {
		k := first - float64(j)
		age := float32(t - k*interval)
		if age < 0 || age > smokeLife {
			continue
		}
		r := func(o float64) float32 { return lineRandom(k, o) }
		if r(5) > 0.6+0.4*loud {
			continue
		}
		f := age / smokeLife
		wx := x - age*(12+22*r(1))
		wy := y - age*(12+18*r(2)) + float32(math.Sin(float64(age)*(2.5+2*float64(r(3)))+float64(r(4))*2*math.Pi))*6*f
		size := 3 + f*(12+10*r(4))
		alpha := 0.5 * float32(math.Pow(float64(1-f), 1.4)) * shown * (0.75 + 0.5*loud)
		if alpha < 0.01 {
			continue
		}
		p.Shadow(ui.Rect{X: wx, Y: wy}, 0, 0, 0, size, size*0.45, color.Alpha(alpha))
	}
}

// volumeButton opens the vertical frosted [untitled] volume capsule upward
// above the Playbar while keeping direct mouse-wheel / touchpad volume control.
func (a *app) volumeButton(color style.Color) {
	b := ui.ButtonBase().Key("volume-button").Style(
		style.Width(30), style.Height(30), style.Radius(15),
		style.Align(style.Center), style.Justify(style.Center),
		style.TextColor(color),
		style.Background(style.Transparent),
		style.Hover(style.Background(white.Alpha(0.10))),
		iconButtonFeedback(playbarBtnTransition, 0.88),
	).FocusRing(false).Label(T("Volume"))
	b.Children(func() {
		buttonGlyphDyn(b, func() *ui.SVG { return volumeIcon(a.volume.Get()) }, 16)
	})
	b.OnClick(func() {
		a.volumeOpen.Set(!a.volumeOpen.Peek())
	})
	b.OnScroll(a.scrollVolume)

	ui.PopoverBase(b, a.volumeOpen, func(panel ui.Element) {
		panel.Key("volume-popover").Style(
			style.Width(44), style.Height(174), style.Radius(22),
			style.Padding(14, 0, 6, 0), style.Gap(6),
			style.Align(style.Center), style.Justify(style.End),
			style.Shadow(style.BoxShadow{X: 0, Y: 6, Blur: 18, Color: style.RGBA(0, 0, 0, 0.32)}),
		).Material(glass.Blur{Radius: 24}).Draw(func(p *ui.Painter, r ui.Rect) {
			paintFrostedCapsule(p, r, 22, playbarVolFill, playbarVolBorder, 0.10, 0.02)
		}).OnScroll(a.scrollVolume).Label(T("Volume"))

		a.nativeVolumeSlider()

		mute := ui.ButtonBase().Key("volume-mute").Style(
			style.Width(34), style.Height(34), style.Radius(17),
			style.Align(style.Center), style.Justify(style.Center),
			style.TextColor(style.Hex("#d4d4d8")),
			style.Background(style.Transparent),
			style.Hover(style.Background(white.Alpha(0.10))),
			iconButtonFeedback(playbarBtnTransition, 0.90),
		).FocusRing(false).Label(T("Mute"))
		mute.Children(func() {
			buttonGlyphDyn(mute, func() *ui.SVG { return volumeIcon(a.volume.Get()) }, 16)
		})
		mute.OnClick(a.toggleMute)
	}, ui.Placement{Side: ui.SideTop, Offset: 10})
}

// toggleMute mutes or restores the last non-zero volume.
func (a *app) toggleMute() {
	v := a.volume.Peek()
	if v > 0.001 {
		a.mutedFrom = v
		v = 0
	} else {
		v = max(a.mutedFrom, 0.5)
	}
	a.volume.Set(v)
	a.pl.SetVolume(v)
}

// nativeVolumeSlider is the vertical [untitled] warm-yellow slider inside the
// frosted volume capsule: 3.2pt vertical track, #F5D033 fill and circular thumb.
func (a *app) nativeVolumeSlider() {
	const padY = 8
	const trackW = 3.2
	const thumbR = 5.5
	s := ui.SliderBase(a.volume, 0, 1, ui.SliderOptions{Orientation: ui.Vertical, Step: 0.01}).
		Key("volume").
		Style(style.Width(40), style.Height(114), style.Padding(padY, 0, padY, 0), style.Cursor(style.CursorPointer)).
		AutoFocus().FocusRing(false).Label(T("Volume"))
	s.OnChange(func() {
		a.pl.SetVolume(a.volume.Peek())
	})
	s.OnScroll(a.scrollVolume)
	ui.Effect(func() {
		a.volume.Get()
		s.Repaint()
	})
	s.Draw(func(p *ui.Painter, r ui.Rect) {
		v := float32(min(1, max(0, a.volume.Peek())))
		cx := r.X + r.W/2
		topY := r.Y + padY
		botY := r.Y + r.H - padY
		usableH := botY - topY
		if usableH <= 4 {
			return
		}
		thumbY := topY + (1-v)*usableH
		// Unfilled vertical track.
		p.Fill(ui.Rect{X: cx - trackW/2, Y: topY, W: trackW, H: usableH}, white.Alpha(0.24), trackW/2)
		// Filled warm-yellow vertical bar.
		if fillH := botY - thumbY; fillH > 0.5 {
			p.Fill(ui.Rect{X: cx - trackW/2, Y: thumbY, W: trackW, H: fillH}, playbarWarmYellow, trackW/2)
		}
		// Warm-yellow circular thumb.
		tr := float32(thumbR)
		if p.Pressed() {
			tr = 6.2
		}
		k := ui.Rect{X: cx - tr, Y: thumbY - tr, W: tr * 2, H: tr * 2}
		p.Shadow(k, tr, 0, 1, 4, 0, style.RGBA(0, 0, 0, 0.28))
		p.Fill(k, playbarWarmYellow, tr)
	})
}

// wheelVolumeStep is how much one mouse-wheel event turns the volume.
const wheelVolumeStep = 0.03

// scrollVolume turns the volume up as the wheel or the fingers scroll up.
func (a *app) scrollVolume(ev ui.ScrollEvent) bool {
	v := min(1, max(0, a.volume.Peek()-volumeScroll(ev)))
	a.volume.Set(v)
	a.pl.SetVolume(v)
	return true
}

// volumeScroll is how much a scroll turns the volume down.
func volumeScroll(ev ui.ScrollEvent) float64 {
	if ev.Precise {
		return float64(ev.DY) / 400
	}
	switch {
	case ev.DY > 0:
		return wheelVolumeStep
	case ev.DY < 0:
		return -wheelVolumeStep
	}
	return 0
}

// volumeIcon returns the 4-state [untitled] speaker glyph for volume v.
func volumeIcon(v float64) *ui.SVG {
	switch {
	case v <= 0.001:
		return iconMute
	case v <= 0.33:
		return iconVolumeLow
	case v <= 0.66:
		return iconVolumeMid
	default:
		return iconVolume
	}
}

// muteButton is the speaker, which mutes and unmutes (used by Now Playing).
func (a *app) muteButton(color style.Color) {
	iconButtonDyn(
		func() *ui.SVG { return volumeIcon(a.volume.Get()) },
		16,
		func() style.Color { return color },
		func() string { return T("Mute") },
	).Key("mute").OnClick(a.toggleMute)
}

// volumeSlider is a slim slider with the speaker before it, which mutes (Now Playing).
func (a *app) volumeSlider(color, track style.Color, width float32) {
	ui.Row().Style(style.Gap(4), style.Align(style.Center)).Children(func() {
		a.muteButton(color)
		hovered := ui.NewSignal(false)
		pressed := ui.NewSignal(false)
		s := ui.SliderBase(a.volume, 0, 1).Key("volume").Style(style.Width(width), style.Height(16)).FocusRing(false).Label(T("Volume"))
		s.OnChange(func() {
			a.pl.SetVolume(a.volume.Peek())
		})
		s.OnHover(func(in bool) { hovered.Set(in) })
		s.OnPress(func(down bool) { pressed.Set(down) })
		thick := ui.AnimateTo(func() float32 {
			if hovered.Get() || pressed.Get() {
				return 5
			}
			return 4
		}, ui.Snappy)
		ui.Effect(func() {
			thick.Get()
			a.volume.Get()
			s.Repaint()
		})
		s.Draw(func(p *ui.Painter, r ui.Rect) {
			th := thick.Peek()
			v := float32(a.volume.Peek())
			y := r.Y + (r.H-th)/2
			p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: th}, p.Theme().Resolve(track), th/2)
			p.Fill(ui.Rect{X: r.X, Y: y, W: max(th, r.W*v), H: th}, p.Theme().Resolve(color), th/2)
		})
	})
}

// transport is the row of controls: shuffle, previous, play, next, repeat (Now Playing & Notch).
func (a *app) transport(color, dim, on style.Color, size float32) {
	a.transportDyn(color, dim, func() style.Color { return on }, size)
}

func (a *app) transportDyn(color, dim style.Color, on func() style.Color, size float32) {
	pl := a.pl
	ui.Row().Style(style.Gap(size*0.5), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
		iconButtonDyn(
			func() *ui.SVG {
				if a.ps.shuffle.Get() {
					return iconShuffle
				}
				return iconShuffleOutline
			},
			size*0.62,
			func() style.Color {
				if a.ps.shuffle.Get() {
					return on()
				}
				return dim
			},
			func() string { return T("Shuffle") },
		).Key("shuffle").OnClick(func() {
			pl.ToggleShuffle()
		})
		iconButton(iconPrev, size*0.85, color, T("Previous")).Key("prev").OnClick(func() {
			pl.Prev()
		})
		playButton(a.ps.playing.Get, size*1.25, color).Key("play").OnClick(func() {
			pl.TogglePlay()
		})
		iconButton(iconNext, size*0.85, color, T("Next")).Key("next").OnClick(func() {
			pl.Next()
		})
		iconButtonDyn(
			func() *ui.SVG {
				switch a.ps.repeat.Get() {
				case player.RepeatOne:
					return iconRepeat1
				case player.RepeatAll:
					return iconRepeat
				default:
					return iconRepeatOutline
				}
			},
			size*0.62,
			func() style.Color {
				if a.ps.repeat.Get() != player.RepeatOff {
					return on()
				}
				return dim
			},
			func() string { return T("Repeat") },
		).Key("repeat").OnClick(func() {
			pl.CycleRepeat()
		})
	})
}

// playbarButton builds the 30x30 dark-glass button shared by the Playbar controls.
func playbarButton(key string, tint func() style.Color, label string, action func()) ui.Element {
	return ui.ButtonBase().Key(key).Style(
		style.Width(30), style.Height(30), style.Radius(15),
		style.Align(style.Center), style.Justify(style.Center),
		style.TextColor(tint),
		style.Background(style.Transparent),
		style.Hover(style.Background(white.Alpha(0.10))),
		iconButtonFeedback(playbarBtnTransition, 0.88),
	).FocusRing(false).Label(label).OnClick(action)
}

func playbarBtn(key string, icon func() *ui.SVG, size float32, tint func() style.Color, label string, action func()) {
	b := playbarButton(key, tint, label, action)
	b.Children(func() {
		buttonGlyphDyn(b, icon, size)
	})
}

func playbarIconBtn(key string, icon *ui.SVG, size float32, tint func() style.Color, label string, action func()) {
	playbarBtn(key, func() *ui.SVG { return icon }, size, tint, label, action)
}

func (a *app) playbarPlayBtn(key string, size float32) {
	b := playbarButton(key, func() style.Color { return white }, T("Play/Pause"), a.pl.TogglePlay)
	b.Children(func() {
		playPause(b, a.ps.playing.Get, size)
	})
}

// playbarTrackInfo renders the rotating 44pt circular cover and title/album
// metadata on the left of the Playbar capsule. Clicking expands Now Playing.
func (a *app) playbarTrackInfo(tr *music.Track, npCovered *ui.Memo[bool], morph, dropLift, dropExpand *ui.Animated) {
	c := ui.Current()
	winSize := c.Size()
	hovered := ui.NewSignal(false)

	var artKey string
	if tr.Album.ImageURL != "" {
		artKey = sized(tr.Album.ImageURL, 120)
	}
	bmpMemo := ui.NewMemo(func() *ui.Bitmap {
		if artKey == "" {
			return nil
		}
		return bitmap(a.art.watch(artKey, false))
	})

	info := ui.ButtonBase().Key("info").Style(
		style.Width(174), style.MinWidth(174), style.NoShrink(true),
		style.Gap(11), style.Align(style.Center), style.Radius(22),
		style.Background(style.Transparent),
		style.Hover(style.Opacity(0.88)),
		style.Pressed(style.Scale(0.98)),
		playbarBtnTransition,
	).FocusRing(false).Label(T("Open Now Playing"))
	info.OnHover(func(in bool) { hovered.Set(in) })
	info.OnClick(func() {
		a.nowPlaying.Set(true)
	})

	info.Children(func() {
		// Circular 44x44 rotating artwork; hides while GrowFromCover morphs out of it.
		mini := ui.Box().Key("mini-cover").Style(
			style.Width(playbarCoverSize), style.Height(playbarCoverSize),
			style.Radius(npFromRadius), style.NoShrink(true),
			ui.LiveOpacity(func() float32 {
				if a.npT.Get() > 0 && !a.npStill.Get() {
					return 0
				}
				return 1
			}),
		)
		ui.Effect(func() {
			mini.Size().Get()
			winSize.Get()
			morph.Get()
			l := dropLift.Get()
			e := dropExpand.Get()
			if l >= 0.99 && e >= 0.99 {
				if b := mini.LayoutBounds(); b.W > 0 {
					a.npFrom = b
				}
			}
		})
		ui.Effect(func() {
			a.ps.playing.Get()
			a.nowPlaying.Get()
			npCovered.Get()
			bmpMemo.Get()
			hovered.Get()
			mini.Repaint()
		})
		mini.Draw(func(p *ui.Painter, r ui.Rect) {
			shouldSpin := a.pl.Playing() && !npCovered.Peek() && !a.nowPlaying.Peek() && !p.ReduceMotion()
			angle := a.playbarSpin.step(p.Now(), shouldSpin)
			if p.ReduceMotion() {
				angle = 0
			}
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			bmp := bmpMemo.Peek()
			p.Clip(r, npFromRadius, func() {
				p.Transform(ui.Rotation(angle).Around(cx, cy), func() {
					if bmp != nil {
						p.Image(bmp, r, ui.Cover)
					} else {
						p.FillGradient(r, coverGradientFor(tr.Name), 0)
					}
				})
				if hovered.Peek() {
					p.Fill(r, style.RGBA(0, 0, 0, 0.22), 0)
				}
			})
			p.Border(r, white.Alpha(0.14), 1, npFromRadius)
			if shouldSpin {
				p.RepaintAfter(playbarFramePeriod)
			}
		})

		ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Gap(2)).Children(func() {
			ui.Text(tr.Name).Style(
				style.FontSize(13.5), style.FontWeight(600),
				style.TextColor(white), style.SingleLine(true),
			)
			ui.Dynamic(func() {
				sub := tr.Album.Name
				if sub == "" {
					sub = tr.ArtistNames()
				}
				col := style.Hex("#98989d")
				switch {
				case a.ps.err.Get() != "":
					sub, col = a.ps.err.Get(), style.Hex("#ff6b6b")
				case a.ps.loading.Get():
					sub = T("Buffering…")
				}
				ui.Text(sub).Style(style.FontSize(12), style.TextColor(col), style.SingleLine(true))
			})
		})
	})
}

// playbarWaveform draws the center [untitled] fine-needle waveform progress bar
// (1.5pt needles / 1.5pt gaps, #F5D033 warm-yellow playhead, hover hairline and
// floating PlaybarPreviewPill timestamp) flanked by SF Mono tabular clocks.
func (a *app) playbarWaveform(st *scrubState, npCovered *ui.Memo[bool], expanded *ui.Signal[bool]) {
	a.watchScrub(st)
	pl := a.pl

	hovered := ui.NewSignal(false)
	hoverRatio := ui.NewSignal(float32(-1))
	hoverX := ui.NewSignal(float32(0))
	waveW := ui.NewSignal(float32(0))

	// Cached deterministic waveform bars so repaints allocate nothing.
	var cachedSeed string
	var cachedCount int
	var cachedBars []float32

	ui.Row().Key("playbar-scrubber").Style(style.Grow(1), style.Shrink(1), style.MinWidth(120), style.Gap(8), style.Align(style.Center)).Children(func() {
		// Left elapsed time readout (SF Mono / tabular numerals).
		ui.Text(func() string {
			if st.held.Get() {
				return clock(secs(st.v.Get()))
			}
			return clock(a.ps.pos.Get())
		}).Style(
			style.Font(playbarMonoFont), style.FontSize(11), style.FontFeatures("tnum"),
			style.TextColor(style.Hex("#d4d4d8")), style.Width(36), style.TextAlign(style.End), style.NoShrink(true),
		)

		// Waveform container holding the SliderBase and floating PlaybarPreviewPill.
		ui.Box().Key("wave-wrap").Style(style.Grow(1), style.Shrink(1), style.MinWidth(48), style.Height(34), style.Justify(style.Center)).Children(func() {
			s := ui.SliderBase(st.v, 0, a.scrubDuration).Key("bar-scrub").Style(
				style.Width(style.Fill), style.Height(34), style.Cursor(style.CursorPointer),
			).FocusRing(false).Label(T("Progress"))

			updateHoverX := func(localX float32) {
				b := s.Bounds()
				if b.W <= 0 {
					return
				}
				lx := min(max(localX, 0), b.W)
				waveW.Set(b.W)
				hoverX.Set(lx)
				hoverRatio.Set(lx / b.W)
			}

			s.OnHover(func(in bool) {
				hovered.Set(in)
				if !in {
					hoverRatio.Set(-1)
				}
			})
			s.OnPointerMove(func(x, _ float32) {
				updateHoverX(x)
			})
			a.bindScrub(st, s, updateHoverX)

			ui.Effect(func() {
				st.v.Get()
				st.held.Get()
				hovered.Get()
				hoverRatio.Get()
				a.ps.track.Get()
				a.ps.seekRev.Get()
				a.ps.dur.Get()
				a.ps.playing.Get()
				npCovered.Get()
				expanded.Get()
				s.Repaint()
			})

			s.Draw(func(p *ui.Painter, r ui.Rect) {
				if r.W <= 4 || r.H <= 4 {
					return
				}
				dur := pl.Duration().Seconds()
				at := st.v.Peek()
				if !st.active {
					at = pl.Position().Seconds()
				}
				ratio := float32(0)
				if dur > 0 {
					ratio = float32(min(1, max(0, at/dur)))
				}
				hr := hoverRatio.Peek()
				held := st.held.Peek()

				seed := "yoho"
				if tr := a.ps.track.Peek(); tr != nil {
					seed = tr.ID + tr.Name
				}
				const barW float32 = 1.5
				const gap float32 = 1.5
				step := barW + gap
				count := max(12, int(r.W/step))
				if seed != cachedSeed || count != cachedCount {
					cachedSeed, cachedCount = seed, count
					cachedBars = waveformHeights(seed, count)
				}

				playX := ratio * r.W
				hoverPosX := hr * r.W
				for i, amp := range cachedBars {
					lx := float32(i) * step
					if lx+barW > r.W {
						break
					}
					bh := max(float32(3), amp*(r.H-5))
					y := r.Y + (r.H-bh)/2
					col := playbarWaveUnplayed
					switch {
					case lx <= playX:
						col = playbarWavePlayed
					case hr >= 0 && !held && lx <= hoverPosX:
						col = playbarWavePreview
					}
					p.Fill(ui.Rect{X: r.X + lx, Y: y, W: barW, H: bh}, col, 0)
				}

				// Subtle hover hairline cursor.
				if hr >= 0 && !held {
					hx := r.X + min(max(hoverPosX, 0), r.W-1)
					p.Fill(ui.Rect{X: hx, Y: r.Y + 2, W: 1, H: r.H - 4}, white.Alpha(0.42), 0)
				}

				// Signature [untitled] warm-yellow playhead with rounded caps.
				headX := r.X + min(max(playX-1, 0), r.W-2)
				p.Fill(ui.Rect{X: headX, Y: r.Y, W: 2, H: r.H}, playbarWarmYellow, 1)

				// Pace repaints to ~30fps while playing and visible; 0 frames when paused or hidden.
				if pl.Playing() && !st.active && dur > 0 && !npCovered.Peek() && expanded.Peek() {
					p.RepaintAfter(playbarFramePeriod)
				}
			})

			// PlaybarPreviewPill: floating timestamp bubble above the hovered/scrubbed position.
			previewShown := ui.NewMemo(func() bool {
				if a.ps.dur.Get() <= 0 {
					return false
				}
				return st.held.Get() || (hovered.Get() && hoverRatio.Get() >= 0)
			})
			pillOp := ui.AnimateTo(func() float32 {
				if previewShown.Get() {
					return 1
				}
				return 0
			}, ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut})

			ui.Show(func() bool { return pillOp.Get() > 0.01 }, func() {
				ui.Box().Key("playbar-preview-pill").Style(
					style.Position(style.Absolute), style.Bottom(40), style.Left(0),
					style.Height(24), style.Padding(0, 8), style.Radius(12),
					style.Background(style.Hex("#1c1c1e")),
					style.BorderWidth(1), style.BorderColor(white.Alpha(0.14)),
					style.Align(style.Center), style.Justify(style.Center),
					style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 10, Color: style.RGBA(0, 0, 0, 0.32)}),
					ui.LiveOpacity(pillOp),
					ui.LivePose(func() style.Transform {
						w := waveW.Get()
						const halfPill float32 = 22
						px := hoverX.Get() - halfPill
						if w > halfPill*2 {
							px = min(max(px, 0), w-halfPill*2)
						} else {
							px = max(0, px)
						}
						return style.Transform{X: px, Y: 4 * (1 - pillOp.Get())}
					}),
				).PassThrough(true).Children(func() {
					ui.Text(func() string {
						dur := a.ps.dur.Get()
						if dur <= 0 {
							return ""
						}
						if st.held.Get() {
							return clock(secs(st.v.Get()))
						}
						r := hoverRatio.Get()
						if r < 0 {
							return ""
						}
						return clock(time.Duration(float64(r) * float64(dur)))
					}).Style(
						style.Font(playbarMonoFont), style.FontSize(10.5), style.FontFeatures("tnum"),
						style.TextColor(style.Hex("#f4f4f5")), style.SingleLine(true),
					)
				})
			})
		})

		// Right total duration readout (SF Mono / tabular numerals).
		ui.Text(func() string {
			return clock(a.ps.dur.Get())
		}).Style(
			style.Font(playbarMonoFont), style.FontSize(11), style.FontFeatures("tnum"),
			style.TextColor(style.Hex("#98989d")), style.Width(36), style.NoShrink(true),
		)
	})
}

// playbarControls renders the right-side [untitled] transport, shuffle/repeat,
// custom 3-bar queue icon, vertical frosted volume capsule, and collapse button.
func (a *app) playbarControls(tr *music.Track) {
	pl := a.pl
	hasNext := func() bool {
		a.ps.queueRev.Get()
		a.ps.repeat.Get()
		if pl.Repeat() == player.RepeatAll {
			return true
		}
		order, at := pl.PlayOrder()
		return at >= 0 && at+1 < len(order)
	}
	whiteFn := func() style.Color { return white }

	ui.Row().Key("playbar-controls").Style(style.Gap(4), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		// Subtle like heart for sources that support liking (hidden on Local Music).
		if tr != nil {
			a.likeButtonTinted(tr, 14.5, white.Alpha(0.68), likeHeartDark).Key("bar-like").Style(style.NoShrink(true))
		}
		playbarIconBtn("prev", iconPrev, 15.5, whiteFn, T("Previous"), pl.Prev)
		a.playbarPlayBtn("play", 15.5)
		playbarIconBtn("next", iconNext, 15.5, func() style.Color {
			if hasNext() {
				return white
			}
			return style.Hex("#7a7a80")
		}, T("Next"), pl.Next)
		playbarBtn("shuffle", func() *ui.SVG {
			if a.ps.shuffle.Get() {
				return iconShuffle
			}
			return iconShuffleOutline
		}, 14.5, func() style.Color {
			if a.ps.shuffle.Get() {
				return white
			}
			return style.Hex("#8e8e93")
		}, T("Shuffle"), pl.ToggleShuffle)
		playbarBtn("repeat", func() *ui.SVG {
			switch a.ps.repeat.Get() {
			case player.RepeatOne:
				return iconRepeat1
			case player.RepeatAll:
				return iconRepeat
			default:
				return iconRepeatOutline
			}
		}, 14.5, func() style.Color {
			if a.ps.repeat.Get() != player.RepeatOff {
				return white
			}
			return style.Hex("#8e8e93")
		}, T("Repeat"), pl.CycleRepeat)
		if tr != nil && tr.ShowID != "" {
			selected := func() bool { return a.nowPlaying.Get() && a.npPane.Get() == paneShow }
			playbarBtn("bar-episode", func() *ui.SVG {
				if selected() {
					return iconLyrics
				}
				return iconLyricsOutline
			}, 15, func() style.Color {
				if selected() {
					return white
				}
				return style.Hex("#d4d4d8")
			}, T("About This Episode"), func() {
				if pl.Current() != nil {
					a.npPane.Set(a.lyricsPaneChosen())
					a.nowPlaying.Set(true)
				}
			})
		}
		queueSelected := func() bool { return a.nowPlaying.Get() && a.npPane.Get() == paneQueue }
		playbarBtn("bar-queue", func() *ui.SVG {
			if queueSelected() {
				return iconQueue
			}
			return iconQueueOutline
		}, 15.5, func() style.Color {
			if queueSelected() {
				return white
			}
			return style.Hex("#d4d4d8")
		}, T("Queue"), func() {
			if pl.Current() != nil {
				a.npPane.Set(paneQueue)
				a.nowPlaying.Set(true)
			}
		})
		a.volumeButton(white)
		playbarIconBtn("playbar-collapse", iconMinimize2, 14, func() style.Color {
			return style.Hex("#b4b4ba")
		}, T("Collapse Playbar"), func() {
			a.volumeOpen.Set(false)
			a.playbarExpanded.Set(false)
		})
	})
}

// playbarCompactRight renders the right side of the collapsed 328pt capsule:
// 3 animated #F5D033 soundwave bars, Play/Pause, and Expand (Maximize2).
func (a *app) playbarCompactRight(npCovered *ui.Memo[bool], expanded *ui.Signal[bool]) {
	pl := a.pl
	ui.Row().Key("playbar-compact-row").Style(style.Gap(6), style.Align(style.Center)).Children(func() {
		eq := ui.Box().Key("compact-eq").Style(style.Width(14), style.Height(14), style.NoShrink(true))
		ui.Effect(func() {
			a.ps.playing.Get()
			npCovered.Get()
			expanded.Get()
			eq.Repaint()
		})
		eq.Draw(func(p *ui.Painter, r ui.Rect) {
			playing := pl.Playing()
			active := playing && !expanded.Peek() && !npCovered.Peek() && !a.nowPlaying.Peek() && !p.ReduceMotion()
			phase := a.playbarSpin.angle * math.Pi / 28.0
			const barW float32 = 2.4
			const gap float32 = 2.4
			for i := range 3 {
				frac := float32(0.28)
				if playing && !p.ReduceMotion() {
					frac = 0.32 + 0.68*float32(0.5+0.5*math.Sin(phase+float64(i)*1.9))
				} else if playing {
					frac = []float32{0.48, 0.82, 0.56}[i]
				}
				bh := max(float32(3.5), frac*r.H)
				x := r.X + float32(i)*(barW+gap)
				y := r.Y + r.H - bh
				p.Fill(ui.Rect{X: x, Y: y, W: barW, H: bh}, playbarWarmYellow, barW/2)
			}
			if active {
				p.RepaintAfter(playbarFramePeriod)
			}
		})

		a.playbarPlayBtn("compact-play", 15)

		playbarIconBtn("playbar-expand", iconMaximize2, 14.5, func() style.Color {
			return style.Hex("#b4b4ba")
		}, T("Expand Playbar"), func() {
			a.playbarExpanded.Set(true)
		})
	})
}

// paintLiquidDropletNeck paints the concave metaball surface-tension bridge
// connecting the bottom window edge to the emerging/retracting Playbar droplet
// (inspired by skiper46's SVG gooey bridge, without any resting circle).
func paintLiquidDropletNeck(p *ui.Painter, r ui.Rect, lift, expand float32) {
	l := clamp01(lift)
	e := clamp01(expand)
	alpha := smoothstep(0.02, 0.14, l) * (1 - smoothstep(0.58, 0.92, l)) * (1 - smoothstep(0.18, 0.56, e))
	if alpha <= 0.005 {
		return
	}
	curH := lerp(44, playbarPillHeight, e)
	baseY := r.Y + r.H
	dropCenterY := baseY - playbarBottomInset - curH/2 + 54*(1-l)
	attachY := dropCenterY + curH*0.20
	if baseY <= attachY+2 {
		return
	}

	stretch := clamp01((l - 0.08) / 0.74)
	cx := r.X + r.W/2
	baseHalfW := lerp(74, 24, stretch)
	topHalfW := lerp(38, 20, stretch)
	waistHalfW := lerp(28, 5, stretch)
	midY := (attachY + baseY) * 0.50

	var path ui.Path
	path.MoveTo(cx-topHalfW, attachY)
	path.CubeTo(
		cx-waistHalfW*0.72, lerp(attachY, midY, 0.65),
		cx-waistHalfW*0.92, lerp(midY, baseY, 0.55),
		cx-baseHalfW, baseY,
	)
	path.LineTo(cx+baseHalfW, baseY)
	path.CubeTo(
		cx+waistHalfW*0.92, lerp(midY, baseY, 0.55),
		cx+waistHalfW*0.72, lerp(attachY, midY, 0.65),
		cx+topHalfW, attachY,
	)
	path.Close()

	col := p.Theme().Resolve(playbarSurfaceFill)
	col.A = uint8(min(255, float32(col.A)*alpha))
	p.FillPath(&path, col)
}

// playbarAuroraState drives the dreamy multicolor pastel gradient aura across
// the 72pt bottom blurred mist whenever the pointer hovers the bottom reveal zone.
type playbarAuroraState struct {
	blobs  [9]auroraBlob
	origin time.Time
	seeded bool
}

type auroraBlob struct {
	hue   float64 // base hue in [0, 360)
	baseX float64 // normalized center X in [0.06, 0.94]
	drift float64 // horizontal wander amplitude
	speed float64 // radians/sec
	phase float64
}

func (st *playbarAuroraState) reseed(now time.Time) {
	baseHue := rand.Float64() * 360
	for i := range st.blobs {
		t := float64(i) / float64(len(st.blobs)-1)
		st.blobs[i] = auroraBlob{
			hue:   math.Mod(baseHue+t*320+rand.Float64()*24, 360),
			baseX: 0.06 + t*0.88 + (rand.Float64()-0.5)*0.04,
			drift: 0.04 + rand.Float64()*0.035,
			speed: 0.50 + rand.Float64()*0.45,
			phase: rand.Float64() * math.Pi * 2,
		}
	}
	st.origin = now
	st.seeded = true
}

func paintPastelAuroraMist(p *ui.Painter, r ui.Rect, st *playbarAuroraState, opacity float32) {
	if opacity <= 0.005 || r.W <= 0 || r.H <= 0 {
		return
	}
	now := p.Now()
	if !st.seeded {
		st.reseed(now)
	}
	elapsed := 0.0
	if !p.ReduceMotion() {
		elapsed = now.Sub(st.origin).Seconds()
	}
	// Soft translucent pastel wash strictly confined within bottomMistHeight (72pt).
	alphaScale := float32(0.38) * opacity
	if p.Theme().Dark {
		alphaScale = float32(0.28) * opacity
	}
	rad := r.H * 1.12
	for i := range st.blobs {
		b := st.blobs[i]
		cx := float32(b.baseX + b.drift*math.Sin(elapsed*b.speed+b.phase))
		hue := math.Mod(b.hue+elapsed*24+float64(i)*10, 360)
		// Dreamy pastel: gentle saturation (0.58) & high brightness (0.99).
		col := hsvColor(hue, 0.58, 0.99)
		p.FillRadialGradient(r, ui.RadialGradient{
			Center: ui.Point{X: cx, Y: 1.15},
			Radius: rad,
			Stops: []ui.GradientStop{
				{Color: col.Alpha(alphaScale), At: 0},
				{Color: col.Alpha(alphaScale * 0.54), At: 0.44},
				{Color: col.Alpha(alphaScale * 0.14), At: 0.76},
				{Color: style.Transparent, At: 1},
			},
		}, 0)
	}
	if !p.ReduceMotion() && opacity > 0.01 {
		p.RepaintAfter(33 * time.Millisecond)
	}
}

// playerBar renders the progressive bottom frosted mist, the bottom-hover
// circular orb + randomized pastel aurora glow (hidden at rest with zero idle
// frames), the centered Playbar capsule (emerging with a skiper46 liquid-drop
// morph when clicking the orb or playing music, and auto-hiding after idle
// pause), and the Local Music "+ Add" / "+" floating controls.
func (a *app) playerBar(npCovered *ui.Memo[bool]) {
	c := ui.Current()
	winSize := c.Size()

	hasTrack := ui.NewMemo(func() bool {
		return a.ps.track.Get() != nil
	})
	isPlaying := ui.NewMemo(func() bool {
		return a.ps.playing.Get() || a.ps.loading.Get()
	})
	isLocal := ui.NewMemo(func() bool {
		lib := a.libSig.Get()
		return lib != nil && lib.id == local.ID
	})
	idleAddVisible := ui.NewMemo(func() bool {
		if hasTrack.Get() || !isLocal.Get() {
			return false
		}
		return a.route.Get().page != pagePlugins
	})

	// Pointer is inside the bottom-center hover trigger zone while Playbar is hidden.
	zoneHover := ui.NewSignal(false)
	var aurora playbarAuroraState

	// Starting playback always wakes the Playbar and clears hover-peek mode.
	ui.Watch(isPlaying.Get, func(playing, _ bool) {
		if playing {
			zoneHover.Set(false)
			a.playbarVisible.Set(true)
		}
	})

	// Effective Playbar visibility: hidden at launch until playback starts or
	// the listener clicks the bottom-hover circular orb. Also stays present
	// while Now Playing is opening/closing so GrowFromCover lands cleanly.
	dockShown := ui.NewMemo(func() bool {
		if !hasTrack.Get() {
			return false
		}
		return isPlaying.Get() || a.playbarVisible.Get() || a.volumeOpen.Get() || a.npT.Get() > 0
	})

	// Reseed a fresh random pastel palette each time the pointer enters the bottom zone.
	ui.Watch(func() bool {
		return hasTrack.Get() && !dockShown.Get() && zoneHover.Get()
	}, func(peeking, _ bool) {
		if peeking {
			aurora.reseed(c.Now())
		}
	})

	// Auto-hide timer when playback is paused/idle and the pointer is away.
	type hideKey struct {
		hasTrack bool
		playing  bool
		visible  bool
		hover    bool
		volOpen  bool
	}
	ui.Watch(func() hideKey {
		return hideKey{
			hasTrack: hasTrack.Get(),
			playing:  isPlaying.Get(),
			visible:  a.playbarVisible.Get(),
			hover:    a.playbarHover.Get(),
			volOpen:  a.volumeOpen.Get(),
		}
	}, func(st, _ hideKey) {
		if !st.hasTrack || st.playing || !st.visible || st.hover || st.volOpen {
			return
		}
		cancel := c.After(playbarIdleHideDelay, func() {
			if a.ps.playing.Peek() || a.ps.loading.Peek() || a.playbarHover.Peek() || a.volumeOpen.Peek() || a.barScrub.active {
				return
			}
			a.playbarVisible.Set(false)
		})
		ui.OnCleanup(cancel)
	})

	// Two-stage skiper46 liquid-droplet choreography:
	//   Appear: lift up with concave liquid neck -> spring expand -> reveal content
	//   Hide:   fade content -> collapse into droplet -> melt down into bottom edge
	initDrop := float32(0)
	if dockShown.Peek() {
		initDrop = 1
	}
	dropLift := ui.NewAnimated(initDrop, playbarDropLiftIn)
	dropExpand := ui.NewAnimated(initDrop, playbarDropExpandIn)
	dropContent := ui.NewAnimated(initDrop, playbarDropContentIn)

	ui.Watch(dockShown.Get, func(show, _ bool) {
		if show {
			zoneHover.Set(false)
		}
		snap := a.playbarSnap
		a.playbarSnap = false
		// Jump straight into resting position under ReduceMotion or when Now Playing
		// is closing so GrowFromCover lands on the exact Playbar cover without blinking.
		if c.Preferences().ReduceMotion || (show && (snap || a.nowPlaying.Peek() || a.npT.Peek() > 0)) {
			v := float32(0)
			if show {
				v = 1
			}
			dropLift.Jump(v)
			dropExpand.Jump(v)
			dropContent.Jump(v)
			return
		}
		if show {
			dropLift.Animate(1, playbarDropLiftIn)
			dropExpand.Animate(1, playbarDropExpandIn)
			dropContent.Animate(1, playbarDropContentIn)
		} else {
			dropContent.Animate(0, playbarDropContentOut)
			dropExpand.Animate(0, playbarDropExpandOut)
			dropLift.Animate(0, playbarDropLiftOut)
		}
	})

	// Smoothly reveal the bottom circular orb & pastel multicolor mist on bottom hover.
	orbIn := ui.AnimateTo(func() float32 {
		if hasTrack.Get() && !dockShown.Get() && zoneHover.Get() {
			return 1
		}
		return 0
	}, ui.Animation{Spring: ui.SpringOptions{Duration: 340 * time.Millisecond, Bounce: 0.26}})

	auroraOp := ui.AnimateTo(func() float32 {
		if hasTrack.Get() && !dockShown.Get() && zoneHover.Get() {
			return 1
		}
		return 0
	}, ui.Animation{Duration: 320 * time.Millisecond, Ease: ui.EaseOut})

	// Subtle progressive bottom frosted mist so scrolling covers dissolve under the dock.
	mistOp := ui.AnimateTo(func() float32 {
		if dockShown.Get() || idleAddVisible.Get() || a.underBottom.Get() || (hasTrack.Get() && zoneHover.Get()) {
			return 1
		}
		return 0
	}, ui.Animation{Duration: 180 * time.Millisecond})

	ui.Box().Key("bottom-mist").Style(
		style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(0),
		style.Height(bottomMistHeight),
		ui.LiveOpacity(mistOp),
	).PassThrough(true).Children(func() {
		ui.Box().Style(
			style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0),
		).PassThrough(true).Material(glass.Blur{
			Radius: 12,
			Mask:   bottomMistMask,
		})
		ui.Box().Style(
			style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0),
			ui.GradientFill(bottomMistFade),
		).PassThrough(true)
	})

	// Dreamy multicolor pastel aurora strictly matching the original 72pt
	// bottomMistHeight while hovering the bottom zone (0 idle frames at rest).
	ui.Show(func() bool { return auroraOp.Get() > 0.01 }, func() {
		auroraBox := ui.Box().Key("playbar-aurora-mist").Style(
			style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(0),
			style.Height(bottomMistHeight),
		).PassThrough(true).Material(glass.Blur{
			Radius: 12,
			Mask:   bottomMistMask,
		}).Draw(func(p *ui.Painter, r ui.Rect) {
			paintPastelAuroraMist(p, r, &aurora, auroraOp.Peek())
		})
		ui.Effect(func() {
			auroraOp.Get()
			auroraBox.Repaint()
		})
	})

	// Bottom-center hover reveal zone + frameless cascading double chevrons (︽).
	// No capsule background: two clean stacked chevrons breathe upward in a
	// staggered wave over the 72pt pastel aurora mist; clicking blooms the Playbar.
	ui.Show(func() bool { return hasTrack.Get() && !dockShown.Get() }, func() {
		ui.Row().Key("playbar-reveal-wrap").Style(
			style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(0),
			style.Height(bottomMistHeight), style.Justify(style.Center), style.Align(style.End),
		).PassThrough(true).Children(func() {
			zone := ui.Row().Key("playbar-reveal-zone").Style(
				style.Width(func() style.Length {
					w := winSize.Get().Width
					if w > 0 {
						return style.Length(min(float32(440), w*0.48))
					}
					return 380
				}),
				style.Height(bottomMistHeight),
				style.Padding(0, 0, 14, 0),
				style.Justify(style.Center), style.Align(style.End),
			)
			zone.OnHover(func(in bool) {
				zoneHover.Set(in)
			})
			zone.Children(func() {
				ui.Show(func() bool { return orbIn.Get() > 0.01 }, func() {
					chevHovered := ui.NewSignal(false)
					chevStart := c.Now()
					chevInk := style.LightDark(style.RGB(24, 24, 28), style.RGB(255, 255, 255))

					chevBtn := ui.ButtonBase().Key("playbar-peek-chevrons").Style(
						style.Width(56), style.Height(36), style.Radius(18),
						style.Background(style.Transparent),
						style.Align(style.Center), style.Justify(style.Center),
						style.Cursor(style.CursorPointer),
						ui.LiveOpacity(func() float32 { return clamp01(orbIn.Get()) }),
						ui.LivePose(func() style.Transform {
							v := orbIn.Get()
							return style.Transform{
								Y:     20 * (1 - v),
								Scale: 0.78 + 0.22*v,
							}
						}),
						withIconMotion(style.Hover(style.Scale(1.12)), style.Pressed(style.Scale(0.92)), playbarAddTransition),
					).FocusRing(false).Label(T("Show Playbar"))

					chevBtn.OnHover(func(in bool) {
						chevHovered.Set(in)
					})

					chevBtn.Children(func() {
						chevGlyph := ui.Box().Key("peek-chevrons-glyph").Style(
							style.Width(22), style.Height(20),
						).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) {
							ink := p.Theme().Resolve(chevInk)
							elapsed := 0.0
							if !p.ReduceMotion() {
								speed := 4.2 // ~1.5s cycle at rest, faster when directly hovered
								if chevHovered.Peek() {
									speed = 6.4
								}
								elapsed = p.Now().Sub(chevStart).Seconds() * speed
							}
							// Bottom chevron leads (phase 0), top chevron follows (+0.95 rad lag)
							// creating an unmistakable bottom-to-top cascading lift cue.
							baseYs := [2]float32{r.Y + 14.5, r.Y + 8.5}
							lags := [2]float64{0, 0.95}
							for i := range 2 {
								op := float32(0.55)
								dy := float32(0)
								if p.ReduceMotion() {
									if i == 1 {
										op = 0.92
									}
								} else {
									wave := float32(0.5 + 0.5*math.Sin(elapsed-lags[i]))
									op = 0.28 + 0.68*wave
									dy = 1.8 - 3.6*wave
								}
								if chevHovered.Peek() {
									dy -= 1.2
								}
								y := baseYs[i] + dy
								var path ui.Path
								path.MoveTo(r.X+4.5, y)
								path.LineTo(r.X+r.W/2, y-5.2)
								path.LineTo(r.X+r.W-4.5, y)
								path.Cap(ui.RoundCap).Join(ui.RoundJoin)
								col := ink
								col.A = uint8(min(255, float32(ink.A)*op))
								p.StrokePath(&path, 2.1, col)
							}
							if !p.ReduceMotion() && orbIn.Peek() > 0.01 {
								p.RepaintAfter(33 * time.Millisecond)
							}
						})
						ui.Effect(func() {
							chevHovered.Get()
							chevGlyph.Repaint()
						})
					})
					chevBtn.OnClick(func() {
						zoneHover.Set(false)
						a.playbarVisible.Set(true)
					})
				})
			})
		})
	})

	// Single morph value driving the 340ms centered width transition (900pt <-> 328pt).
	morph := ui.AnimateTo(func() float32 {
		if a.playbarExpanded.Get() {
			return 1
		}
		return 0
	}, ui.Animation{Duration: 340 * time.Millisecond, Ease: ui.EaseInOut})

	idleIn := ui.AnimateTo(func() float32 {
		if idleAddVisible.Get() {
			return 1
		}
		return 0
	}, ui.Animation{Duration: 260 * time.Millisecond, Ease: ui.EaseOut})

	// Idle centered "+ Add" dark frosted pill (Local Music when nothing is playing).
	ui.Show(func() bool { return idleIn.Get() > 0.01 }, func() {
		ui.Box().Key("idle-add-layer").Style(
			style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(playbarBottomInset+4),
			style.Align(style.Center),
			ui.LiveOpacity(idleIn),
			ui.LivePose(func() style.Transform {
				v := idleIn.Get()
				return style.Transform{Y: 10 * (1 - v), Scale: 0.86 + 0.14*v}
			}),
		).PassThrough(true).Children(func() {
			addPill := ui.ButtonBase().Key("bottom-add").Style(
				style.Height(50), style.Padding(0, 28), style.Radius(25),
				style.Align(style.Center), style.Justify(style.Center), style.Gap(8),
				style.Shadow(style.BoxShadow{X: 0, Y: 8, Blur: 22, Color: playbarSurfaceShadow}),
				withIconMotion(style.Hover(style.Scale(1.03)), style.Pressed(style.Scale(0.96)), playbarAddTransition),
			).Material(glass.Blur{Radius: 24}).Draw(func(p *ui.Painter, r ui.Rect) {
				paintFrostedCapsule(p, r, 25, playbarSurfaceFill, playbarSurfaceBorder, 0.09, 0.01)
			}).FocusRing(false).Label(T("Add a Music Folder"))
			addPill.Children(func() {
				buttonGlyph(addPill, iconPlus, 16, style.TextColor(white))
				ui.Text(T("Add")).Style(style.FontSize(14.5), style.FontWeight(600), style.TextColor(white), style.SingleLine(true))
			})
			addPill.OnClick(a.addMusicFolder)
		})
	})

	// Liquid surface-tension metaball neck bridging the bottom edge and the
	// emerging/retracting droplet (mounted strictly during the transition).
	ui.Show(func() bool {
		l := dropLift.Get()
		e := dropExpand.Get()
		return l > 0.02 && l < 0.96 && e < 0.58
	}, func() {
		neck := ui.Box().Key("playbar-liquid-neck").Style(
			style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(0),
			style.Height(playbarBottomInset+playbarPillHeight),
		).PassThrough(true).Draw(func(p *ui.Painter, r ui.Rect) {
			paintLiquidDropletNeck(p, r, dropLift.Peek(), dropExpand.Peek())
		})
		ui.Effect(func() {
			dropLift.Get()
			dropExpand.Get()
			neck.Repaint()
		})
	})

	// Active floating Playbar dock (centered liquid-morphing pill + optional Local Music "+" circle).
	ui.Show(func() bool { return dropLift.Get() > 0.01 || dockShown.Get() }, func() {
		ui.Row().Key("playbar-dock").Style(
			style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(0),
			style.Padding(0, 24, 0, 24),
			style.Justify(style.Center), style.Align(style.End),
			ui.LiveOpacity(func() float32 {
				return smoothstep(0.0, 0.18, dropLift.Get())
			}),
			ui.LivePose(func() style.Transform {
				l := dropLift.Get()
				if math.Abs(float64(l-1)) < 0.001 {
					return style.Transform{}
				}
				return style.Transform{Y: 54 * (1 - l)}
			}),
		).PassThrough(true).Children(func() {
			ui.Show(hasTrack, func() {
				expandedW := func() float32 {
					w := winSize.Get().Width
					maxW := float32(playbarMaxW)
					if w > 0 {
						avail := w - 56
						if isLocal.Get() {
							avail = w - 128
						}
						maxW = min(maxW, max(float32(playbarCompactW), avail))
					}
					return maxW
				}

				// Hover bridge extending cleanly from the pill down to the bottom edge
				// so moving between the bottom edge and the pill never drops hover.
				hoverWrap := ui.Row().Key("playbar-hover-wrap").Style(
					style.Align(style.Center),
					style.Padding(0, 0, playbarBottomInset, 0),
				)
				hoverWrap.OnHover(func(in bool) {
					a.playbarHover.Set(in)
				})

				hoverWrap.Children(func() {
					// Single physical frosted dark capsule morphing from a 48x44 liquid
					// droplet into the full 900x60 (or 328x60) Playbar.
					pill := ui.Row().Key("playbar-surface").Style(
						style.Height(func() style.Length {
							e := clamp01(dropExpand.Get())
							return style.Length(lerp(44, playbarPillHeight, e))
						}),
						style.Width(func() style.Length {
							m := morph.Get()
							settledW := lerp(playbarCompactW, expandedW(), m)
							e := max(float32(0), dropExpand.Get())
							return style.Length(max(float32(46), lerp(48, settledW, e)))
						}),
						style.Radius(func() float32 {
							e := clamp01(dropExpand.Get())
							return lerp(22, playbarPillRadius, e)
						}),
						style.Padding(0, 14, 0, 8), style.Gap(12), style.Align(style.Center),
						style.Shadow(style.BoxShadow{X: 0, Y: 10, Blur: 26, Color: playbarSurfaceShadow}),
						style.Dynamic(func() style.Attr {
							if dropExpand.Get() < 0.985 {
								return style.Overflow(style.Clip)
							}
							return style.Attr{}
						}),
					).Material(glass.Blur{Radius: 24}).Draw(func(p *ui.Painter, r ui.Rect) {
						rad := min(r.H/2, float32(playbarPillRadius))
						paintFrostedCapsule(p, r, rad, playbarSurfaceFill, playbarSurfaceBorder, 0.09, 0.01)
					})

					pill.Children(func() {
						// Inner content fades and settles gently after the liquid capsule blooms.
						ui.Show(func() bool { return dropContent.Get() > 0.01 }, func() {
							inner := ui.Row().Key("playbar-content").Style(
								style.Width(style.Fill), style.Height(style.Fill),
								style.Gap(12), style.Align(style.Center),
								ui.LiveOpacity(dropContent),
								ui.LivePose(func() style.Transform {
									v := dropContent.Get()
									if v >= 0.999 {
										return style.Transform{}
									}
									return style.Transform{Scale: 0.95 + 0.05*v}
								}),
							).PassThrough(func() bool { return dropContent.Get() < 0.5 })
							inner.Children(func() {
								ui.DynamicOn(a.ps.track.Get, func(tr *music.Track) {
									if tr == nil {
										return
									}
									a.playbarTrackInfo(tr, npCovered, morph, dropLift, dropExpand)
								})

								// Expanded body: waveform scrubber + full controls, smoothly fading out on collapse.
								ui.Show(func() bool { return morph.Get() > 0.01 }, func() {
									expandedBody := ui.Row().Key("playbar-expanded").Style(
										style.Grow(1), style.Shrink(1), style.MinWidth(0),
										style.Gap(12), style.Align(style.Center),
										style.Dynamic(func() style.Attr {
											if !a.playbarExpanded.Get() || morph.Get() < 0.999 {
												return style.Overflow(style.Clip)
											}
											return style.Attr{}
										}),
										ui.LiveOpacity(func() float32 {
											return clamp01((morph.Get() - 0.2) / 0.6)
										}),
									).PassThrough(func() bool { return !a.playbarExpanded.Get() })
									expandedBody.Children(func() {
										a.playbarWaveform(&a.barScrub, npCovered, a.playbarExpanded)
										ui.DynamicOn(a.ps.track.Get, func(tr *music.Track) {
											a.playbarControls(tr)
										})
									})
								})

								// Compact right controls anchored to the right edge of the same 60pt pill.
								ui.Show(func() bool { return morph.Get() < 0.99 }, func() {
									compactRight := ui.Box().Key("playbar-compact").Style(
										style.Position(style.Absolute), style.Right(12), style.Top(0), style.Bottom(0),
										style.Justify(style.Center),
										ui.LiveOpacity(func() float32 {
											return 1 - clamp01((morph.Get()-0.2)/0.6)
										}),
										ui.LivePose(func() style.Transform {
											return style.Transform{X: clamp01((morph.Get()-0.2)/0.6) * 8}
										}),
									).PassThrough(func() bool { return a.playbarExpanded.Get() })
									compactRight.Children(func() {
										a.playbarCompactRight(npCovered, a.playbarExpanded)
									})
								})
							})
						})
					})

					// Right circular 60x60 "+" button for Local Music, smoothly blooming with the pill.
					ui.Show(func() bool { return isLocal.Get() && morph.Get() > 0.01 && dropExpand.Get() > 0.35 }, func() {
						ui.Box().Key("playbar-add-wrap").Style(
							style.Height(playbarPillHeight),
							style.Width(func() style.Length {
								e := clamp01((dropExpand.Get() - 0.35) / 0.65)
								return style.Length(playbarPillHeight * morph.Get() * e)
							}),
							style.MarginLeft(func() float32 {
								e := clamp01((dropExpand.Get() - 0.35) / 0.65)
								return 10 * morph.Get() * e
							}),
							style.Align(style.Center), style.Justify(style.Center),
							ui.LiveOpacity(func() float32 {
								e := clamp01((dropExpand.Get() - 0.35) / 0.65)
								return morph.Get() * e
							}),
							ui.LivePose(func() style.Transform {
								m := morph.Get() * clamp01((dropExpand.Get()-0.35)/0.65)
								return style.Transform{Scale: 0.85 + 0.15*m}
							}),
						).PassThrough(func() bool { return !a.playbarExpanded.Get() }).Children(func() {
							addCircle := ui.ButtonBase().Key("playbar-add").Style(
								style.Width(playbarPillHeight), style.Height(playbarPillHeight),
								style.Radius(playbarPillRadius),
								style.Align(style.Center), style.Justify(style.Center),
								style.Shadow(style.BoxShadow{X: 0, Y: 10, Blur: 26, Color: playbarSurfaceShadow}),
								withIconMotion(style.Hover(style.Scale(1.05)), style.Pressed(style.Scale(0.94)), playbarAddTransition),
							).Material(glass.Blur{Radius: 24}).Draw(func(p *ui.Painter, r ui.Rect) {
								paintFrostedCapsule(p, r, playbarPillRadius, playbarSurfaceFill, playbarSurfaceBorder, 0.09, 0.01)
							}).FocusRing(false).Label(T("Add a Music Folder"))
							addCircle.Children(func() {
								buttonGlyph(addCircle, iconPlus, 21, style.TextColor(white))
							})
							addCircle.OnClick(a.addMusicFolder)
						})
					})
				})
			})
		})
	})
}
