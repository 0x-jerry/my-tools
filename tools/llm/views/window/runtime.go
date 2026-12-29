package window

import (
	"sync"

	"my-tools/internal/tool"
	"my-tools/tools/llm/controller"
)

const (
	WindowWidth  = 440
	WindowHeight = 640
)

type Runtime struct {
	ctrl     *controller.Controller
	host     tool.Host
	platform Platform

	mu      sync.Mutex
	win     Window
	stopped bool
}

func New(ctrl *controller.Controller, host tool.Host) *Runtime {
	return NewWithPlatform(ctrl, host, mygoPlatform{})
}

func NewWithPlatform(ctrl *controller.Controller, host tool.Host, platform Platform) *Runtime {
	return &Runtime{ctrl: ctrl, host: host, platform: platform}
}

func (r *Runtime) HasAgent(agent string) bool {
	if r == nil || r.ctrl == nil {
		return false
	}
	_, ok := r.ctrl.FindAgent(agent)
	return ok
}

func (r *Runtime) OpenAgent(agent, text string) {
	if r == nil {
		return
	}
	r.platform.Post(func() {
		r.mu.Lock()
		stopped := r.stopped
		r.mu.Unlock()
		if stopped {
			return
		}
		if _, err := r.ctrl.OpenAgent(agent, text); err != nil {
			if err == controller.ErrAgentUnknown {
				r.openPrompts("unknown-agent", agent)
			}
			return
		}
		r.showOnUI()
	})
}

func (r *Runtime) Show() {
	if r == nil {
		return
	}
	r.platform.Post(func() {
		r.mu.Lock()
		stopped := r.stopped
		r.mu.Unlock()
		if !stopped {
			r.showOnUI()
		}
	})
}

func (r *Runtime) Close() {
	if r == nil {
		return
	}
	r.platform.Post(func() { r.hideOnUI(true) })
}

func (r *Runtime) OpenMain(chatID int64) {
	if r == nil {
		return
	}
	r.platform.Post(func() {
		if r.host != nil {
			r.host.OpenTool(controller.ToolID, func(tc tool.Controller) {
				if c, ok := tc.(*controller.Controller); ok {
					c.RequestChats(chatID)
				}
			})
		}
		r.hideOnUI(false)
	})
}

func (r *Runtime) OpenMainProviders() {
	if r == nil {
		return
	}
	r.platform.Post(func() {
		if r.host != nil {
			r.host.OpenTool(controller.ToolID, func(tc tool.Controller) {
				if c, ok := tc.(*controller.Controller); ok {
					c.RequestProviders()
				}
			})
		}
		r.hideOnUI(false)
	})
}

func (r *Runtime) Stop() {
	if r == nil {
		return
	}
	r.mu.Lock()
	if r.stopped {
		r.mu.Unlock()
		return
	}
	r.stopped = true
	win := r.win
	r.win = nil
	r.mu.Unlock()
	r.platform.Post(func() {
		if win != nil {
			win.Hide()
			win.Destroy()
		}
		if r.ctrl != nil {
			r.ctrl.Stop()
		}
	})
}

func (r *Runtime) ApplyPin() {
	if r == nil || r.ctrl == nil {
		return
	}
	r.mu.Lock()
	win := r.win
	r.mu.Unlock()
	if win != nil {
		win.SetAlwaysOnTop(r.ctrl.Settings().PinChat)
	}
}

func (r *Runtime) showOnUI() {
	if !r.ensureWindowOnUI() {
		return
	}
	r.mu.Lock()
	win := r.win
	r.mu.Unlock()
	if win == nil {
		return
	}
	win.SetAlwaysOnTop(r.ctrl.Settings().PinChat)
	cx, cy := r.platform.Cursor()
	area := r.platform.WorkArea(cx, cy)
	x, y := Place(cx, cy, area, WindowWidth, WindowHeight)
	win.SetPosition(x, y)
	win.Show()
}

func (r *Runtime) ensureWindowOnUI() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.stopped {
		return false
	}
	if r.win != nil {
		return true
	}
	win := r.platform.NewWindow(func() { View(r) })
	win.OnClose(func() { r.Close() })
	r.win = win
	return true
}

func (r *Runtime) hideOnUI(dismiss bool) {
	r.mu.Lock()
	win := r.win
	r.mu.Unlock()
	if win != nil {
		win.Hide()
	}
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

func Place(cursorX, cursorY int, area Rect, width, height int) (int, int) {
	offset := 12
	x := cursorX + offset
	y := cursorY + offset
	if x+width > area.X+area.Width {
		x = cursorX - width - offset
	}
	if y+height > area.Y+area.Height {
		y = cursorY - height - offset
	}
	x = clamp(x, area.X, area.X+max(area.Width-width, 0))
	y = clamp(y, area.Y, area.Y+max(area.Height-height, 0))
	return x, y
}

func clamp(v, low, high int) int {
	if v < low {
		return low
	}
	if v > high {
		return high
	}
	return v
}
