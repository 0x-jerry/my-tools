package icons

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const messageSquareMoreShape = `<path d="M22 17a2 2 0 0 1-2 2H6.828a2 2 0 0 0-1.414.586l-2.202 2.202A.71.71 0 0 1 2 21.286V5a2 2 0 0 1 2-2h16a2 2 0 0 1 2 2z"/>`
const messageSquareMoreDots = `<path d="M12 11h.01"/><path d="M16 11h.01"/><path d="M8 11h.01"/>`

var MessageSquareMore = strokeIcon(messageSquareMoreShape + messageSquareMoreDots)
var messageSquareMoreBubble = strokeIcon(messageSquareMoreShape)

func MessageSquareMoreIcon() *ui.SVG { return MessageSquareMore }

func messageSquareDotSVG(cx, cy float64) *ui.SVG {
	return ui.MustParseSVG(fmt.Appendf(nil,
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="%g %g 4 4" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M%g %gh.01"/></svg>`,
		cx-2, cy-2, cx, cy,
	))
}

var messageSquareMoreDotParts = []struct {
	icon   *ui.SVG
	cx, cy float32
}{
	{messageSquareDotSVG(8, 11), 8, 11},
	{messageSquareDotSVG(12, 11), 12, 11},
	{messageSquareDotSVG(16, 11), 16, 11},
}

func messageSquareMoreDotFrames(i int) []ui.Keyframe {
	stagger := 80 * time.Millisecond
	fade := 120 * time.Millisecond
	disappearStart := time.Duration(i) * stagger
	disappearEnd := disappearStart + fade
	appearStart := 3*stagger + 80*time.Millisecond + time.Duration(i)*stagger
	appearEnd := appearStart + fade
	frames := []ui.Keyframe{{At: 0, Value: 1}}
	if disappearStart > 0 {
		frames = append(frames, ui.Keyframe{At: disappearStart, Value: 1})
	}
	return append(frames,
		ui.Keyframe{At: disappearEnd, Value: 0, Ease: ui.EaseInOut},
		ui.Keyframe{At: appearStart, Value: 0},
		ui.Keyframe{At: appearEnd, Value: 1, Ease: ui.EaseInOut},
	)
}

func messageSquareMoreAnimated(p CustomAnimationProps) ui.Element {
	size := p.Size
	if size <= 0 {
		size = 20
	}
	motions := make([]*ui.Animated, len(messageSquareMoreDotParts))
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
			m.Play(messageSquareMoreDotFrames(i))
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
		ui.Icon(messageSquareMoreBubble).Style(style.Of(
			style.Width(size),
			style.Height(size),
		))
		for i, part := range messageSquareMoreDotParts {
			m := motions[i]
			dotSize := size * 4 / 24
			ui.Icon(part.icon).Style(style.Of(
				style.Position(style.Absolute),
				style.Width(dotSize),
				style.Height(dotSize),
				style.Left(size*part.cx/24-dotSize/2),
				style.Top(size*part.cy/24-dotSize/2),
				style.Dynamic(func() style.Attr {
					return style.Opacity(m.Get())
				}),
			))
		}
	})
}

func init() {
	registerCustomAnimation(MessageSquareMore, messageSquareMoreAnimated)
}
