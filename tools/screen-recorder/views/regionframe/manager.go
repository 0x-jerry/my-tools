package regionframe

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/components/nativewindow"
	"my-tools/tools/screen-recorder/controller"
	"my-tools/tools/screen-recorder/locales"
	"my-tools/tools/screen-recorder/region"
)

type Window interface {
	ShowInactive()
	Destroy()
	Invalidate()
	IsVisible() bool
	SetBounds(x, y, width, height int)
	SetInputRegion([]mygo.Rectangle)
}

type Platform struct {
	NewWindow func(content func()) Window
	Post      func(func())
	Cursor    func() (int, int)
	Now       func() time.Time
	After     func(time.Duration, func())
}

type Manager struct {
	ctrl      *controller.Controller
	platform  Platform
	model     *model
	win       Window
	shown     bool
	closed    bool
	closeWait bool
	unwatch   func()

	lastLayout region.Layout
	lastWindow region.Rect
	lastInput  bool
	lastHeader region.Rect
	hasInput   bool
	started    time.Time
	tickGen    int
}

func New(ctrl *controller.Controller) *Manager {
	return NewWith(ctrl, defaultPlatform())
}

func defaultPlatform() Platform {
	return Platform{
		NewWindow: func(content func()) Window {
			return nativewindow.NewWindow(nativewindow.Options{
				Title:             locales.ScrTitle(),
				Width:             480,
				Height:            320,
				Hidden:            true,
				Frameless:         true,
				Transparent:       true,
				AlwaysOnTop:       true,
				SkipTaskbar:       true,
				Panel:             true,
				DisableFocus:      true,
				DisableClose:      true,
				DisableResize:     true,
				DisableShadow:     true,
				DisableFullScreen: true,
			}, content)
		},
		Post:   nativewindow.Post,
		Cursor: nativewindow.Cursor,
		Now:    time.Now,
		After:  func(d time.Duration, fn func()) { time.AfterFunc(d, fn) },
	}
}

func NewWith(ctrl *controller.Controller, platform Platform) *Manager {
	if platform.Now == nil {
		platform.Now = time.Now
	}
	if platform.Post == nil {
		platform.Post = func(fn func()) { fn() }
	}
	if platform.Cursor == nil {
		platform.Cursor = nativewindow.Cursor
	}
	if platform.After == nil {
		platform.After = func(d time.Duration, fn func()) { time.AfterFunc(d, fn) }
	}
	m := &Manager{ctrl: ctrl, platform: platform}
	m.model = newModel(ctrl, platform.Cursor, m.requestClose)
	m.model.beforeStart = m.render
	m.unwatch = ctrl.Watch(func() { platform.Post(m.render) })
	platform.Post(m.render)
	return m
}

func (m *Manager) Stop() {
	if m.closed {
		return
	}
	m.closed = true
	m.tickGen++
	if m.unwatch != nil {
		m.unwatch()
		m.unwatch = nil
	}
	if m.win != nil {
		m.win.Destroy()
		m.win = nil
	}
	m.shown = false
}

func (m *Manager) ensureWindow() Window {
	if m.win != nil {
		return m.win
	}
	m.win = m.platform.NewWindow(func() { m.model.View() })
	return m.win
}

func (m *Manager) requestClose() {
	snap := m.ctrl.Snapshot()
	if snap.Phase.Active() {
		m.closeWait = true
		_ = m.ctrl.Stop()
		return
	}
	_ = m.ctrl.CloseRegion()
}

func (m *Manager) render() {
	if m.closed {
		return
	}
	snap := m.ctrl.Snapshot()
	if m.closeWait && !snap.Phase.Active() {
		m.closeWait = false
		_ = m.ctrl.CloseRegion()
		return
	}
	if !snap.Region.Open {
		if m.win != nil {
			m.win.Destroy()
			m.win = nil
		}
		m.shown = false
		m.hasInput = false
		m.stopTicker()
		return
	}
	layout := snap.Region.Layout
	if layout.Window.Width <= 0 || layout.Window.Height <= 0 {
		layout = region.LayoutFor(snap.Region.Selection.Display, snap.Region.Selection.Rect)
	}
	active := snap.Phase.Active()
	if active && layout.Window == (region.Rect{}) {
		return
	}
	win := m.ensureWindow()
	m.model.ctrl = m.ctrl
	state := viewState{
		Layout:      layout,
		Phase:       snap.Phase,
		Settings:    snap.Settings,
		Output:      snap.Output,
		ErrorKind:   snap.ErrorKind,
		ErrorDetail: snap.ErrorDetail,
		StartedAt:   snap.StartedAt,
	}
	// Update the view before resizing: WM_SIZE paints immediately, and with
	// the old layout its border would be clipped outside the new window.
	components.SetSignal(m.model.state, &state)
	ui.Flush()
	if !m.shown {
		m.lastWindow = layout.Window
		win.SetBounds(layout.Window.X, layout.Window.Y, layout.Window.Width, layout.Window.Height)
		win.ShowInactive()
		m.shown = true
	} else if !active && layout.Window != m.lastWindow {
		m.lastWindow = layout.Window
		win.SetBounds(layout.Window.X, layout.Window.Y, layout.Window.Width, layout.Window.Height)
	}
	m.applyInput(win, active, layout)
	win.Invalidate()
	m.updateTicker(active, snap.StartedAt)
}

func (m *Manager) applyInput(win Window, active bool, layout region.Layout) {
	header := layout.Header
	if m.hasInput && m.lastInput == active && (!active || m.lastHeader == header) {
		return
	}
	m.hasInput = true
	m.lastInput = active
	if !active {
		m.lastHeader = region.Rect{}
		win.SetInputRegion(nil)
		return
	}
	m.lastHeader = header
	win.SetInputRegion([]mygo.Rectangle{{X: header.X, Y: header.Y, Width: header.Width, Height: header.Height}})
}

func (m *Manager) stopTicker() {
	m.tickGen++
	m.started = time.Time{}
}

func (m *Manager) updateTicker(active bool, started time.Time) {
	m.tickGen++
	gen := m.tickGen
	if !active {
		m.started = time.Time{}
		return
	}
	m.started = started
	m.updateElapsed()
	m.platform.After(time.Second, func() {
		m.platform.Post(func() { m.tick(gen) })
	})
}

func (m *Manager) tick(gen int) {
	if m.closed || gen != m.tickGen || m.started.IsZero() {
		return
	}
	m.updateElapsed()
	m.platform.After(time.Second, func() {
		m.platform.Post(func() { m.tick(gen) })
	})
}

func (m *Manager) updateElapsed() {
	components.SetSignal(m.model.elapsed, formatElapsed(m.started, m.platform.Now()))
}
