package icons

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const micCapsule = `M12 2a3 3 0 0 0-3 3v7a3 3 0 0 0 6 0V5a3 3 0 0 0-3-3Z`

var Mic = strokeIcon(`<path d="` + micCapsule + `"/><path d="M19 10v2a7 7 0 0 1-14 0v-2"/><line x1="12" x2="12" y1="19" y2="22"/>`)

var micFill = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="9 2 6 13"><path d="` + micCapsule + `" fill="currentColor"/></svg>`))

func micAnimated(p CustomAnimationProps) ui.Element {
	size := p.Size
	if size <= 0 {
		size = 20
	}
	level := ui.NewAnimated(0, ui.Animation{})
	alpha := ui.NewAnimated(1, ui.Animation{})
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
		opts := ui.KeyframeOptions{Repeat: 1, RepeatDelay: 120 * time.Millisecond}
		level.Jump(0)
		level.Play([]ui.Keyframe{
			{At: 0, Value: 0},
			{At: 280 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
			{At: 440 * time.Millisecond, Value: 1},
		}, opts)
		alpha.Jump(1)
		alpha.Play([]ui.Keyframe{
			{At: 0, Value: 1},
			{At: 280 * time.Millisecond, Value: 1},
			{At: 440 * time.Millisecond, Value: 0, Ease: ui.EaseIn},
		}, opts)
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
	fillW, fillH := size*6/24, size*13/24
	return slot.Children(func() {
		ui.Box().Style(style.Of(
			style.Position(style.Absolute),
			style.Left(size*9/24),
			style.Top(size*2/24),
			style.Width(fillW),
			style.Height(fillH),
			style.Overflow(style.Clip),
		)).Children(func() {
			ui.Icon(micFill).Style(style.Of(
				style.Position(style.Absolute),
				style.Width(fillW),
				style.Height(fillH),
				style.Left(0),
				style.Dynamic(func() style.Attr {
					return style.Of(
						style.Top(fillH*(1-level.Get())),
						style.Opacity(alpha.Get()),
					)
				}),
			))
		})
		ui.Icon(Mic).Style(style.Of(
			style.Width(size),
			style.Height(size),
		))
	})
}

func init() {
	registerCustomAnimation(Mic, micAnimated)
}
