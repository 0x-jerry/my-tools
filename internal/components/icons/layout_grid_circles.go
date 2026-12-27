package icons

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var LayoutGridCircles = strokeIcon(`<circle cx="17.5" cy="17.5" r="3.5"/><circle cx="17.5" cy="6.5" r="3.5"/><circle cx="6.5" cy="17.5" r="3.5"/><circle cx="6.5" cy="6.5" r="3.5"/>`)

func LayoutGridCirclesIcon() *ui.SVG { return LayoutGridCircles }

func circleSVG(cx, cy float64) *ui.SVG {
	return ui.MustParseSVG(fmt.Appendf(nil,
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="%g %g 9 9" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="%g" cy="%g" r="3.5"/></svg>`,
		cx-4.5, cy-4.5, cx, cy,
	))
}

var layoutGridCircleParts = []struct {
	icon   *ui.SVG
	cx, cy float32
}{
	{circleSVG(6.5, 6.5), 6.5, 6.5},
	{circleSVG(17.5, 6.5), 17.5, 6.5},
	{circleSVG(17.5, 17.5), 17.5, 17.5},
	{circleSVG(6.5, 17.5), 6.5, 17.5},
}

func layoutGridCircleFrames(i int) []ui.Keyframe {
	delay := time.Duration(i) * 40 * time.Millisecond
	shrinkEnd := delay + 120*time.Millisecond
	restoreStart := time.Duration(i+1)*40*time.Millisecond + 120*time.Millisecond
	restoreEnd := restoreStart + 120*time.Millisecond
	frames := []ui.Keyframe{{At: 0, Value: 1}}
	if delay > 0 {
		frames = append(frames, ui.Keyframe{At: delay, Value: 1})
	}
	return append(frames,
		ui.Keyframe{At: shrinkEnd, Value: 0, Ease: ui.EaseInOut},
		ui.Keyframe{At: restoreStart, Value: 0},
		ui.Keyframe{At: restoreEnd, Value: 1, Ease: ui.EaseInOut},
	)
}

func layoutGridCirclesAnimated(p CustomAnimationProps) ui.Element {
	size := p.Size
	if size <= 0 {
		size = 20
	}
	motions := make([]*ui.Animated, len(layoutGridCircleParts))
	for i := range motions {
		motions[i] = ui.NewAnimated(1, ui.Animation{})
	}
	state := p.Hovered
	var ownHover *ui.Signal[bool]
	if state == nil {
		ownHover = ui.NewSignal(false)
		state = ownHover.Get
	}
	ui.Watch(state, func(on, prev bool) {
		if !on || prev {
			return
		}
		for i, m := range motions {
			m.Jump(1)
			m.Play(layoutGridCircleFrames(i))
		}
	})
	slot := ui.Box().Style(style.Of(
		style.Width(size),
		style.Height(size),
		style.NoShrink(true),
	))
	if p.Label != "" {
		slot = slot.Role(ui.RoleImage).Label(p.Label)
	}
	if ownHover != nil {
		slot = slot.OnHover(ownHover.Set)
	}
	return slot.Children(func() {
		for i, part := range layoutGridCircleParts {
			m := motions[i]
			base := size * 9 / 24
			ui.Icon(part.icon).Style(style.Of(
				style.Position(style.Absolute),
				style.Dynamic(func() style.Attr {
					v := m.Get()
					w := base * v
					return style.Of(
						style.Width(w),
						style.Height(w),
						style.Left(size*part.cx/24-w/2),
						style.Top(size*part.cy/24-w/2),
						style.Opacity(v),
					)
				}),
			))
		}
	})
}

func init() {
	registerCustomAnimation(LayoutGridCircles, layoutGridCirclesAnimated)
}
