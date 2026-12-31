package window

import (
	"errors"
	"strings"

	"my-tools/internal/components"
	"my-tools/internal/components/floatingwindow"
	"my-tools/internal/tool"
	"my-tools/tools/translate/controller"
	"my-tools/tools/translate/locales"
)

const (
	WindowWidth  = 480
	WindowHeight = 406
)

var ErrUnavailable = errors.New("translate: floating window is unavailable")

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
			return locales.In(components.CurrentLocale()).TranslateFloatingTitle()
		},
		Width:   WindowWidth,
		Height:  WindowHeight,
		Content: func() { View(r) },
		Pinned:  r.pinned,
		DestroyOnBlur: func() bool {
			return !r.pinned()
		},
		OnClose: func() { r.Close() },
	})
	return r
}

func (r *Runtime) pinned() bool {
	return r != nil && r.ctrl != nil && r.ctrl.Snapshot().Settings.PinFloating
}

func (r *Runtime) Open(text string) error {
	if r == nil || r.ctrl == nil || r.window.Stopped() {
		return ErrUnavailable
	}
	r.window.Post(func() {
		if r.window.Stopped() {
			return
		}
		if strings.TrimSpace(text) != "" {
			_ = r.ctrl.TranslateFloating(text)
		}
		r.window.ShowNow()
	})
	return nil
}

func (r *Runtime) Close() {
	if r == nil {
		return
	}
	r.window.Post(r.window.HideNow)
}

func (r *Runtime) OpenMain() {
	if r == nil {
		return
	}
	r.window.Post(func() {
		if r.window.Stopped() {
			return
		}
		if r.host != nil {
			r.host.OpenTool(controller.ToolID, nil)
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
