package icons

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const toolbarFrame = `<rect x="2" y="5" width="20" height="14" rx="2"/>`

var Toolbar = strokeIcon(toolbarFrame + toolbarSquarePaths())
var toolbarFrameIcon = strokeIcon(toolbarFrame)

func toolbarSquarePaths() string {
	var paths []byte
	for _, x := range toolbarSquareXs {
		paths = fmt.Appendf(paths, `<rect x="%g" y="%g" width="%g" height="%g" fill="currentColor" stroke="none"/>`, x, toolbarSquareY, toolbarSquareSide, toolbarSquareSide)
	}
	return string(paths)
}

const (
	toolbarSquareY    = 10.5
	toolbarSquareSide = 3.0
)

var toolbarSquareXs = []float64{6, 10.5, 15}

func ToolbarIcon() *ui.SVG { return Toolbar }

func toolbarSquareSVG(x float64) *ui.SVG {
	return ui.MustParseSVG(fmt.Appendf(nil,
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="%g %g %g %g"><rect x="%g" y="%g" width="%g" height="%g" fill="currentColor"/></svg>`,
		x, toolbarSquareY, toolbarSquareSide, toolbarSquareSide,
		x, toolbarSquareY, toolbarSquareSide, toolbarSquareSide,
	))
}

var toolbarSquareParts = func() []struct {
	icon *ui.SVG
	x    float32
} {
	parts := make([]struct {
		icon *ui.SVG
		x    float32
	}, len(toolbarSquareXs))
	for i, x := range toolbarSquareXs {
		parts[i].icon = toolbarSquareSVG(x)
		parts[i].x = float32(x)
	}
	return parts
}()

func toolbarSquareFrames(i int) []ui.Keyframe {
	delay := time.Duration(i) * 60 * time.Millisecond
	upEnd := delay + 140*time.Millisecond
	downStart := upEnd + 40*time.Millisecond
	downEnd := downStart + 160*time.Millisecond
	frames := []ui.Keyframe{{At: 0, Value: 0}}
	if delay > 0 {
		frames = append(frames, ui.Keyframe{At: delay, Value: 0})
	}
	return append(frames,
		ui.Keyframe{At: upEnd, Value: 1, Ease: ui.EaseOut},
		ui.Keyframe{At: downStart, Value: 1},
		ui.Keyframe{At: downEnd, Value: 0, Ease: ui.EaseInOut},
	)
}

func toolbarAnimated(p CustomAnimationProps) ui.Element {
	size := p.Size
	if size <= 0 {
		size = 20
	}
	motions := make([]*ui.Animated, len(toolbarSquareParts))
	for i := range motions {
		motions[i] = ui.NewAnimated(0, ui.Animation{})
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
			m.Jump(0)
			m.Play(toolbarSquareFrames(i))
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
	square := size * toolbarSquareSide / 24
	lift := size * 2 / 24
	return slot.Children(func() {
		ui.Icon(toolbarFrameIcon).Style(style.Of(
			style.Width(size),
			style.Height(size),
		))
		for i, part := range toolbarSquareParts {
			m := motions[i]
			ui.Icon(part.icon).Style(style.Of(
				style.Position(style.Absolute),
				style.Width(square),
				style.Height(square),
				style.Left(size*part.x/24),
				style.Dynamic(func() style.Attr {
					return style.Top(size*toolbarSquareY/24 - lift*m.Get())
				}),
			))
		}
	})
}

func init() {
	registerCustomAnimation(Toolbar, toolbarAnimated)
}
