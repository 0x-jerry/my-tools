package window

import (
	"my-tools/internal/components"
	"my-tools/internal/components/floatingwindow"
	"my-tools/internal/tool"
	"my-tools/tools/llm/controller"
	"my-tools/tools/llm/locales"
)

const (
	WindowWidth  = 440
	WindowHeight = 640
)

type Runtime struct {
	ctrl   *controller.Controller
	host   tool.Host
	window *floatingwindow.Manager
}

func New(ctrl *controller.Controller, host tool.Host) *Runtime {
	return NewWithPlatform(ctrl, host, floatingwindow.DefaultPlatform())
}

func NewWithPlatform(ctrl *controller.Controller, host tool.Host, platform floatingwindow.Platform) *Runtime {
	r := &Runtime{ctrl: ctrl, host: host}
	r.window = floatingwindow.New(floatingwindow.Config{
		Platform: platform,
		Title: func() string {
			return locales.In(components.CurrentLocale()).LlmWindowTitle()
		},
		Width:   WindowWidth,
		Height:  WindowHeight,
		Content: func() { View(r) },
		Pinned:  r.pinned,
		OnClose: func() { r.Close() },
		OnStop: func() {
			if r.ctrl != nil {
				r.ctrl.Stop()
			}
		},
	})
	return r
}

func (r *Runtime) pinned() bool {
	return r != nil && r.ctrl != nil && r.ctrl.Settings().PinChat
}

func (r *Runtime) HasAgent(agent string) bool {
	if r == nil || r.ctrl == nil {
		return false
	}
	_, ok := r.ctrl.FindAgent(agent)
	return ok
}

func (r *Runtime) OpenAgent(agent, text string) {
	if r == nil || r.ctrl == nil {
		return
	}
	r.window.Post(func() {
		if r.window.Stopped() {
			return
		}
		if _, err := r.ctrl.OpenAgent(agent, text); err != nil {
			if err == controller.ErrAgentUnknown {
				r.openPrompts("unknown-agent", agent)
			}
			return
		}
		r.window.ShowNow()
	})
}

func (r *Runtime) Show() {
	if r == nil {
		return
	}
	r.window.Show()
}

func (r *Runtime) Close() {
	if r == nil {
		return
	}
	r.window.Post(func() { r.hideOnUI(true) })
}

func (r *Runtime) OpenMain(chatID int64) {
	if r == nil {
		return
	}
	r.window.Post(func() {
		if r.window.Stopped() {
			return
		}
		if r.host != nil {
			r.host.OpenTool(controller.ToolID, func(tc tool.Controller) {
				if c, ok := tc.(*controller.Controller); ok {
					c.RequestChats(chatID)
				}
			})
		}
		r.window.HideNow()
	})
}

func (r *Runtime) OpenMainProviders() {
	if r == nil {
		return
	}
	r.window.Post(func() {
		if r.window.Stopped() {
			return
		}
		if r.host != nil {
			r.host.OpenTool(controller.ToolID, func(tc tool.Controller) {
				if c, ok := tc.(*controller.Controller); ok {
					c.RequestProviders()
				}
			})
		}
		r.window.HideNow()
	})
}

func (r *Runtime) Stop() {
	if r == nil {
		return
	}
	r.window.Stop()
}

func (r *Runtime) ApplyPin() {
	if r == nil {
		return
	}
	r.window.ApplyPin()
}

func (r *Runtime) hideOnUI(dismiss bool) {
	r.window.HideNow()
	if !dismiss || r.ctrl == nil {
		return
	}
	snap := r.ctrl.Snapshot()
	if snap.Chat.ID != 0 {
		r.ctrl.DismissFloating(snap.Chat.ID)
	}
}

func (r *Runtime) openPrompts(kind, detail string) {
	notice := controller.Notice{Kind: kind, Detail: detail}
	if r.host != nil {
		r.host.OpenTool(controller.ToolID, func(tc tool.Controller) {
			if c, ok := tc.(*controller.Controller); ok {
				c.RequestPrompts(notice)
			}
		})
		return
	}
	r.ctrl.RequestPrompts(notice)
}
