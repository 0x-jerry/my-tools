package icons

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var TextCursor = strokeIcon(`<path d="M17 22h-1a4 4 0 0 1-4-4V6a4 4 0 0 1 4-4h1"/><path d="M7 22h1a4 4 0 0 0 4-4v-1"/><path d="M7 2h1a4 4 0 0 1 4 4v1"/>`)

func TextCursorIcon() *ui.SVG { return TextCursor }

func textCursorFrames() []ui.Keyframe {
	return []ui.Keyframe{
		{At: 0, Value: 0},
		{At: 120 * time.Millisecond, Value: -3, Ease: ui.EaseInOut},
		{At: 280 * time.Millisecond, Value: -3},
		{At: 380 * time.Millisecond, Value: 3, Ease: ui.EaseInOut},
		{At: 480 * time.Millisecond, Value: -3, Ease: ui.EaseInOut},
		{At: 640 * time.Millisecond, Value: -3},
		{At: 780 * time.Millisecond, Value: 0, Ease: ui.EaseInOut},
	}
}

func textCursorAnimated(p CustomAnimationProps) ui.Element {
	size := p.Size
	if size <= 0 {
		size = 20
	}
	motion := ui.NewAnimated(0, ui.Animation{})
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
		motion.Jump(0)
		motion.Play(textCursorFrames())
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
		ui.Icon(TextCursor).Style(style.Of(
			style.Width(size),
			style.Height(size),
			style.Dynamic(func() style.Attr {
				return style.Pose(style.Transform{X: motion.Get()})
			}),
		))
	})
}

func init() {
	registerCustomAnimation(TextCursor, textCursorAnimated)
}
