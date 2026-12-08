package app

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

var carouselSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 460 * time.Millisecond, Bounce: 0.14}}

// modIdx wraps an unwrapped index into [0, n).
func modIdx(idx, n int) int {
	if n <= 0 {
		return 0
	}
	r := idx % n
	if r < 0 {
		r += n
	}
	return r
}

// wrapDelta returns the shortest signed offset from pos to index i on a ring of n items.
func wrapDelta(i int, pos float32, n int) float32 {
	if n <= 0 {
		return 0
	}
	nf := float32(n)
	rem := float32(math.Mod(float64(pos), float64(nf)))
	if rem < 0 {
		rem += nf
	}
	d := float32(i) - rem
	for d > nf/2 {
		d -= nf
	}
	for d < -nf/2 {
		d += nf
	}
	return d
}

// carouselMotion holds the position and input callbacks for one mounted carousel.
// The view uses the position for its own card layout.
type carouselMotion struct {
	position         *ui.Animated
	focus            func(int)
	pointer          func(ui.PointerEvent)
	scroll           func(ui.ScrollEvent) bool
	consumeDragClick func() bool
}

// newCarouselMotion uses step points of horizontal travel per card and limits
// a pointer fling to maxFling cards. The active index is shared with any other
// controls that can select a card.
func newCarouselMotion(active *ui.Signal[int], count int, step float32, maxFling int) carouselMotion {
	c := ui.Current()
	position := ui.NewAnimated(float32(active.Peek()), carouselSpring)
	animateTo := func(next int) {
		if c.Preferences().ReduceMotion {
			position.Jump(float32(next))
		} else {
			position.Set(float32(next))
		}
	}
	selectIndex := func(next int) {
		active.Set(next)
		animateTo(next)
	}
	focus := func(idx int) {
		current := active.Peek()
		delta := int(math.Round(float64(wrapDelta(idx, float32(current), count))))
		if delta != 0 {
			selectIndex(current + delta)
		}
	}
	ui.Watch(active.Get, func(next, _ int) {
		if abs32(position.Peek()-float32(next)) > 0.001 {
			animateTo(next)
		}
	})

	var (
		down, dragging, suppressClick bool
		startX, startPos, lastX       float32
		lastAt                        time.Time
		velocity                      float32 // Points per second.

		swiping              bool
		swipeBase, swipeDist float32
		cancelSwipe          func()
	)
	stopSwipeTimer := func() {
		if cancelSwipe != nil {
			cancelSwipe()
			cancelSwipe = nil
		}
	}
	ui.OnCleanup(stopSwipeTimer)
	finishSwipe := func() {
		stopSwipeTimer()
		if swiping {
			swiping = false
			selectIndex(int(math.Round(float64(position.Peek()))))
		}
	}

	handlePointer := func(ev ui.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			finishSwipe()
			down, dragging, suppressClick = true, false, false
			startX, lastX, lastAt = ev.Window.X, ev.Window.X, c.Now()
			startPos, velocity = position.Peek(), 0
		case ui.PointerMove:
			if !down {
				return
			}
			dx := ev.Window.X - startX
			if !dragging && abs32(dx) > 6 {
				dragging, suppressClick = true, true
			}
			if dragging {
				now := c.Now()
				if dt := now.Sub(lastAt).Seconds(); dt > 0.001 {
					instant := (ev.Window.X - lastX) / float32(dt)
					velocity = velocity*0.4 + instant*0.6
					lastX, lastAt = ev.Window.X, now
				}
				position.Jump(startPos - dx/step)
			}
		case ui.PointerRelease, ui.PointerCancel:
			if !down {
				return
			}
			down = false
			if dragging {
				dragging = false
				projected := position.Peek() - velocity*0.14/step
				delta := int(math.Round(float64(projected - startPos)))
				selectIndex(int(math.Round(float64(startPos))) + min(max(delta, -maxFling), maxFling))
			}
		}
	}
	handleScroll := func(ev ui.ScrollEvent) bool {
		if abs32(ev.DX) <= abs32(ev.DY) {
			return false
		}
		if ev.Momentum {
			wasSwiping := swiping
			finishSwipe()
			return wasSwiping
		}
		if !swiping {
			swiping = true
			swipeBase, swipeDist = position.Peek(), 0
		}
		swipeDist += ev.DX
		position.Jump(swipeBase + swipeDist/step)
		stopSwipeTimer()
		cancelSwipe = c.After(120*time.Millisecond, finishSwipe)
		return true
	}
	return carouselMotion{
		position: position,
		focus:    focus,
		pointer:  handlePointer,
		scroll:   handleScroll,
		consumeDragClick: func() bool {
			wasDragging := suppressClick
			suppressClick = false
			return wasDragging
		},
	}
}
