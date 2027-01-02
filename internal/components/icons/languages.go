package icons

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var Languages = strokeIcon(`<path d="m5 8 6 6"/><path d="m4 14 6-6 2-3"/><path d="M2 5h12"/><path d="M7 2h1"/><path d="m22 22-5-10-5 10"/><path d="M14 18h6"/>`)

func LanguagesIcon() *ui.SVG { return Languages }

func languagesAnimated(p CustomAnimationProps) ui.Element {
	size := p.Size
	if size <= 0 {
		size = 20
	}
	turn := ui.NewAnimated(0, ui.Animation{})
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
		turn.Jump(0)
		turn.Play([]ui.Keyframe{
			{At: 0, Value: 0},
			{At: 480 * time.Millisecond, Value: 360, Ease: ui.EaseInOut},
		})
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
		ui.Icon(Languages).Style(style.Of(
			style.Width(size),
			style.Height(size),
			style.Dynamic(func() style.Attr {
				return style.Pose(style.Transform{
					RotateY:     turn.Get(),
					Perspective: 800,
				})
			}),
		))
	})
}

func init() {
	registerCustomAnimation(Languages, languagesAnimated)
}
