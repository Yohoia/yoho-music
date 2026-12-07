package app

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/app/icon"
)

// iconButtonFeedback lets the button's hover colors snap when reduced motion
// is on, along with suppressing the button's own pressed scale.
func iconButtonFeedback(transition style.Attr, pressedScale float32) style.Attr {
	return withIconMotion(style.Pressed(style.Scale(pressedScale)), transition)
}

func withIconMotion(attrs ...style.Attr) style.Attr {
	c := ui.Current()
	return style.When(func() bool { return !c.Preferences().ReduceMotion }, attrs...)
}

// buttonGlyph draws the icon inside a button, so the full button is the
// hover target and its hit area stays still as the artwork moves.
func buttonGlyph(b ui.Element, glyph *ui.SVG, size float32, attrs ...style.Attr) ui.Element {
	return buttonGlyphDyn(b, func() *ui.SVG { return glyph }, size, attrs...)
}

func buttonGlyphWithHover(b ui.Element, glyph *ui.SVG, size float32, hover func(bool), attrs ...style.Attr) ui.Element {
	frame := buttonIconMotion(b, func() *ui.SVG { return glyph }, hover)
	return ui.Icon(func() *ui.SVG { return frame(glyph) }).
		Style(style.Width(size), style.Height(size)).Style(attrs...)
}

func buttonGlyphDyn(b ui.Element, glyph func() *ui.SVG, size float32, attrs ...style.Attr) ui.Element {
	frame := buttonIconMotion(b, glyph, nil)
	return ui.Icon(func() *ui.SVG { return frame(glyph()) }).
		Style(style.Width(size), style.Height(size)).Style(attrs...)
}

func buttonIconMotion(b ui.Element, glyph func() *ui.SVG, hover func(bool)) func(*ui.SVG) *ui.SVG {
	c := ui.Current()
	clock := ui.NewAnimated(0, ui.Animation{})
	var end time.Duration
	ms := func(d time.Duration) float32 { return float32(d) / float32(time.Millisecond) }
	elapsed := func() time.Duration { return time.Duration(float64(clock.Get()) * float64(time.Millisecond)) }
	duration := func(svg *ui.SVG) time.Duration {
		if motion := icon.MotionOf(svg); motion != nil {
			return motion.Duration()
		}
		return 0
	}
	run := func(from, to time.Duration) {
		end = to
		clock.Jump(ms(from))
		if to > from {
			clock.Animate(ms(to), ui.Animation{Duration: to - from, Ease: ui.Linear})
		}
	}
	play := func(enter bool) {
		if c.Preferences().ReduceMotion || !enter && !clock.Settled() {
			return
		}
		if to := duration(glyph()); to > 0 {
			run(0, to)
		}
	}
	b.OnHover(func(in bool) {
		if hover != nil {
			hover(in)
		}
		if in {
			play(true)
		}
	}).OnPress(func(down bool) {
		if down {
			play(false)
		}
	}).OnKey(func(k ui.KeyEvent) bool {
		if k.Key == ui.KeyEnter && k.Mods == 0 && !k.Repeat {
			play(false)
		}
		return false
	})
	type motionInput struct {
		glyph   *ui.SVG
		reduced bool
	}
	ui.Watch(func() motionInput {
		return motionInput{glyph(), c.Preferences().ReduceMotion}
	}, func(input, _ motionInput) {
		if input.reduced {
			clock.Jump(0)
			return
		}
		if !clock.Settled() {
			// Toggling transport state can change the icon during feedback.
			// Keep the current phase and use the new glyph's own duration.
			if to := duration(input.glyph); to != end {
				run(elapsed(), to)
			}
		}
	})
	return func(svg *ui.SVG) *ui.SVG {
		if !clock.Settled() {
			if motion := icon.MotionOf(svg); motion != nil {
				return motion.Frame(elapsed())
			}
		}
		return svg
	}
}
