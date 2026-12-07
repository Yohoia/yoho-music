package app

import (
	"math"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var iconEaseOut = ui.CubicBezier(0.22, 1, 0.36, 1)

// iconButtonFeedback lets the button's hover colors snap when reduced motion
// is on, along with suppressing the button's own pressed scale.
func iconButtonFeedback(transition style.Attr, pressedScale float32) style.Attr {
	return withIconMotion(style.Pressed(style.Scale(pressedScale)), transition)
}

func withIconMotion(attrs ...style.Attr) style.Attr {
	c := ui.Current()
	return style.When(func() bool { return !c.Preferences().ReduceMotion }, attrs...)
}

// buttonIconPose adds feedback to the glyph while the button keeps its hit area.
func buttonIconPose(b ui.Element, icon *ui.SVG) style.Attr {
	var press style.Transform
	switch icon {
	case iconSettings:
		press.Rotate = 18
	case iconSearch:
		press = style.Transform{X: 0.8, Y: 0.8, Scale: 0.95}
	case iconBack, iconPrev:
		press.X = -1.5
	case iconNext:
		press.X = 1.5
	case iconDown:
		press.Y = 1.3
	case iconPlus, iconMinimize2:
		press.Scale = 0.88
	case iconMaximize2:
		press.Scale = 1.12
	default:
		return style.Attr{}
	}

	c := ui.Current()
	tap := ui.NewAnimated(0, ui.Animation{Duration: 85 * time.Millisecond, Ease: iconEaseOut})
	ui.Watch(func() bool { return c.Preferences().ReduceMotion }, func(reduced, _ bool) {
		if reduced {
			tap.Jump(0)
		}
	})
	b.OnPress(func(down bool) {
		if c.Preferences().ReduceMotion {
			return
		}
		if down {
			tap.Set(1)
			return
		}
		tap.Play([]ui.Keyframe{
			{Value: tap.Peek()},
			{At: 45 * time.Millisecond, Value: max(tap.Peek(), 0.7), Ease: iconEaseOut},
			{At: 160 * time.Millisecond, Value: -0.12, Ease: iconEaseOut},
			{At: 210 * time.Millisecond, Value: 0, Ease: ui.EaseOut},
		})
	})

	var hover *ui.Animated
	if icon == iconSettings {
		pointed := ui.NewSignal(false)
		b.OnHover(func(in bool) { pointed.Set(in) })
		hover = ui.AnimateTo(func() float32 {
			if pointed.Get() && !c.Preferences().ReduceMotion {
				return 13
			}
			return 0
		}, ui.Animation{Duration: 170 * time.Millisecond, Ease: iconEaseOut})
	}

	return ui.LivePose(func() style.Transform {
		p := tap.Get()
		pose := style.Transform{X: press.X * p, Y: press.Y * p, Rotate: press.Rotate * p}
		if press.Scale != 0 {
			pose.Scale = 1 + (press.Scale-1)*p
		}
		if hover != nil {
			pose.Rotate += hover.Get()
		}
		return pose
	})
}

func refreshButton(label string, action func()) ui.Element {
	c := ui.Current()
	spin := ui.NewAnimated(0, ui.Animation{Duration: 380 * time.Millisecond, Ease: iconEaseOut})
	b := ui.Button("").Label(label)
	b.Children(func() {
		ui.Icon(iconRefresh).Style(style.Width(14), style.Height(14),
			ui.LivePose(ui.AnimatedPose{Rotate: spin}))
		ui.Text(label).Style(style.NoWrap(true), style.MaxLines(1))
	})
	return b.OnClick(func() {
		if !c.Preferences().ReduceMotion {
			// Normalize whole turns so repeated clicks can pick up the visible angle.
			angle := float32(math.Mod(float64(spin.Peek()), 360))
			spin.Jump(angle)
			if angle > 180 {
				spin.Set(720)
			} else {
				spin.Set(360)
			}
		}
		action()
	})
}
