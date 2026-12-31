package window

import (
	"errors"
	"strings"
	"sync"

	"my-tools/internal/tool"
	"my-tools/tools/translate/controller"
)

const (
	WindowWidth  = 480
	WindowHeight = 406
)

var ErrUnavailable = errors.New("translate: floating window is unavailable")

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

func (r *Runtime) Open(text string) error {
	if r == nil || r.ctrl == nil {
		return ErrUnavailable
	}
	r.mu.Lock()
	stopped := r.stopped
	r.mu.Unlock()
	if stopped {
		return ErrUnavailable
	}
	r.platform.Post(func() {
		r.mu.Lock()
		stopped := r.stopped
		r.mu.Unlock()
		if stopped {
			return
		}
		if strings.TrimSpace(text) != "" {
			_ = r.ctrl.TranslateFloating(text)
		}
		r.showOnUI()
	})
	return nil
}

func (r *Runtime) Close() {
	if r == nil {
		return
	}
	r.platform.Post(func() { r.hideOnUI() })
}

func (r *Runtime) OpenMain() {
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
		if r.host != nil {
			r.host.OpenTool(controller.ToolID, nil)
		}
		r.hideOnUI()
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
	})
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
	cx, cy := r.platform.Cursor()
	area := r.platform.WorkArea(cx, cy)
	x, y := Place(cx, cy, area, WindowWidth, WindowHeight)
	win.SetPosition(x, y)
	win.SetAlwaysOnTop(r.ctrl.Snapshot().Settings.PinFloating)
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
	win.OnBlur(func() { r.platform.Post(r.destroyOnUI) })
	win.SetAlwaysOnTop(r.ctrl.Snapshot().Settings.PinFloating)
	r.win = win
	return true
}

func (r *Runtime) destroyOnUI() {
	if r.ctrl != nil && r.ctrl.Snapshot().Settings.PinFloating {
		return
	}
	r.mu.Lock()
	win := r.win
	r.win = nil
	r.mu.Unlock()
	if win != nil {
		win.Hide()
		win.Destroy()
	}
}

func (r *Runtime) ApplyPin() {
	if r == nil || r.ctrl == nil {
		return
	}
	pinned := r.ctrl.Snapshot().Settings.PinFloating
	r.mu.Lock()
	win := r.win
	stopped := r.stopped
	r.mu.Unlock()
	if win != nil && !stopped {
		win.SetAlwaysOnTop(pinned)
	}
}

func (r *Runtime) hideOnUI() {
	r.mu.Lock()
	win := r.win
	r.mu.Unlock()
	if win != nil {
		win.Hide()
	}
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
