package icons

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const videoCameraShape = `<path d="m16 13 5.223 3.482a.5.5 0 0 0 .777-.416V7.87a.5.5 0 0 0-.752-.432L16 10.5"/><rect x="2" y="6" width="14" height="12" rx="2"/>`

var Video = strokeIcon(videoCameraShape)
var videoRecordDot = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="7" cy="12" r="2" fill="currentColor"/></svg>`))

func VideoIcon() *ui.SVG { return Video }

func videoRecordFrames() []ui.Keyframe {
	return []ui.Keyframe{
		{At: 0, Value: 0},
		{At: 100 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
		{At: 220 * time.Millisecond, Value: 0.15, Ease: ui.EaseInOut},
		{At: 340 * time.Millisecond, Value: 1, Ease: ui.EaseInOut},
		{At: 460 * time.Millisecond, Value: 0.15, Ease: ui.EaseInOut},
		{At: 580 * time.Millisecond, Value: 1, Ease: ui.EaseInOut},
		{At: 700 * time.Millisecond, Value: 0, Ease: ui.EaseInOut},
	}
}

func videoAnimated(p CustomAnimationProps) ui.Element {
	size := p.Size
	if size <= 0 {
		size = 20
	}
	blink := ui.NewAnimated(0, ui.Animation{})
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
		blink.Jump(0)
		blink.Play(videoRecordFrames())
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
		ui.Icon(Video).Style(style.Of(
			style.Width(size),
			style.Height(size),
		))
		ui.Icon(videoRecordDot).Style(style.Of(
			style.Position(style.Absolute),
			style.Width(size),
			style.Height(size),
			style.Dynamic(func() style.Attr {
				return style.Opacity(blink.Get())
			}),
		))
	})
}

func init() {
	registerCustomAnimation(Video, videoAnimated)
}
