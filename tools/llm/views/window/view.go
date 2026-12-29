package window

import (
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/llm/locales"
	"my-tools/tools/llm/views/content/chat"
)

func View(r *Runtime) {
	c := ui.Current()
	pin := ui.NewSignal(r.ctrl.Settings().PinChat)
	hasChat := ui.NewSignal(r.ctrl.Snapshot().Chat.ID != 0)
	var disposed atomic.Bool
	refresh := func() {
		if disposed.Load() {
			return
		}
		value := r.ctrl.Settings().PinChat
		if pin.Peek() != value {
			pin.Set(value)
			r.ApplyPin()
		}
		active := r.ctrl.Snapshot().Chat.ID != 0
		if hasChat.Peek() != active {
			hasChat.Set(active)
		}
	}
	unwatch := r.ctrl.Subscribe(func() { c.Post(refresh) })
	ui.OnCleanup(func() {
		disposed.Store(true)
		unwatch()
	})
	c.Post(refresh)

	components.Row(components.Layout{FillWidth: true, FillHeight: true}, func() {
		components.CardFill(func() {
			ui.DynamicOn(components.SelectedLanguage, func(string) {
				m := locales.In(components.CurrentLocale())
				components.FramelessTitleBar(func() {
					components.IconBadge(components.IconByName("chat"), 22)
					components.Text(m.LlmWindowTitle(), components.TextStrong)
					components.Spacer()
					ui.DynamicOn(pin.Get, func(pinned bool) {
						label := m.LlmWindowPin()
						icon := components.IconByName("pin")
						if pinned {
							label = m.LlmWindowUnpin()
							icon = components.IconByName("pin-off")
						}
						components.IconButton(components.IconButtonProps{
							Label: label, Icon: icon,
							OnClick: func() {
								next := !pin.Peek()
								pin.Set(next)
								_ = r.ctrl.SetPinChat(next)
								r.ApplyPin()
							},
						})
					})
					components.IconButton(components.IconButtonProps{
						Label: m.LlmWindowOpenMain(), Icon: components.IconByName("open-in-window"),
						Disabled: func() bool { return !hasChat.Get() },
						OnClick: func() {
							r.OpenMain(r.ctrl.Snapshot().Chat.ID)
						},
					})
					components.IconButton(components.IconButtonProps{
						Label: m.LlmWindowClose(), Icon: components.IconByName("x"),
						OnClick: func() { r.Close() },
					})
				})
				components.Divider()
				chat.Body(chat.Props{
					Ctrl: r.ctrl, Host: r.host,
					OnOpenProviders: r.OpenMainProviders,
				})()
			})
		})
	})
}
