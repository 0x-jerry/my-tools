package runtime

import (
	"time"

	"my-tools/tools/input-visualizer/controller"
	"my-tools/tools/input-visualizer/input"
	"my-tools/tools/input-visualizer/presentation"
	"my-tools/tools/input-visualizer/views/overlay"
)

type config struct {
	showKeyboard   bool
	showMouse      bool
	position       string
	highlightColor string
	retry          int
}

func (c config) sameSession(o config) bool {
	return c.showKeyboard == o.showKeyboard && c.showMouse == o.showMouse && c.position == o.position && c.retry == o.retry
}

// Runtime turns settings and input events into overlay updates.
type Runtime struct {
	ctrl     *controller.Controller
	platform Platform
	machine  *presentation.Machine

	session    input.Session
	surface    Surface
	generation int
	active     bool
	activeCfg  config

	timerCancel func()
	closed      bool
	unwatchCtrl func()
	unwatchDisp func()
}

// Activate starts the runtime with the real platform.
func Activate(ctrl *controller.Controller) func() {
	return ActivateWith(ctrl, osPlatform{})
}

// ActivateWith starts the runtime with injected dependencies.
func ActivateWith(ctrl *controller.Controller, platform Platform) func() {
	r := &Runtime{
		ctrl:     ctrl,
		platform: platform,
		machine:  presentation.New(),
	}
	r.unwatchCtrl = ctrl.WatchSettings(func() {
		platform.Post(r.reconcile)
	})
	r.unwatchDisp = platform.OnDisplaysChanged(func() {
		platform.Post(r.displaysChanged)
	})
	platform.Post(r.reconcile)
	return r.Stop
}

// Stop cancels timers, capture and windows. It is safe to call more than once.
func (r *Runtime) Stop() {
	if r.closed {
		return
	}
	r.closed = true
	if r.unwatchCtrl != nil {
		r.unwatchCtrl()
		r.unwatchCtrl = nil
	}
	if r.unwatchDisp != nil {
		r.unwatchDisp()
		r.unwatchDisp = nil
	}
	r.stopSession()
}

func (r *Runtime) reconcile() {
	if r.closed {
		return
	}
	settings := r.ctrl.Settings()
	if !r.platform.Supported() {
		r.stopSession()
		r.ctrl.SetStatus(controller.StatusUnsupported, "")
		return
	}
	if !settings.Enabled {
		r.stopSession()
		r.ctrl.SetStatus(controller.StatusOff, "")
		return
	}
	if !settings.ShowKeyboard && !settings.ShowMouse {
		r.stopSession()
		r.ctrl.SetStatus(controller.StatusNoContent, "")
		return
	}
	next := config{
		showKeyboard:   settings.ShowKeyboard,
		showMouse:      settings.ShowMouse,
		position:       settings.Position,
		highlightColor: settings.HighlightColor,
		retry:          r.ctrl.RetryToken(),
	}
	if r.active && next == r.activeCfg {
		return
	}
	if r.active && next.sameSession(r.activeCfg) {
		r.activeCfg = next
		if r.surface != nil {
			r.surface.SetHighlightColor(next.highlightColor)
		}
		return
	}
	r.stopSession()
	r.startSession(next)
}

func (r *Runtime) startSession(cfg config) {
	r.generation++
	gen := r.generation
	r.machine.Clear()
	opts := overlay.Options{
		ShowKeyboard:   cfg.showKeyboard,
		ShowMouse:      cfg.showMouse,
		Position:       cfg.position,
		HighlightColor: cfg.highlightColor,
	}
	surface := r.platform.NewSurface(opts)
	r.surface = surface
	mask := input.Mask(0)
	if cfg.showKeyboard {
		mask |= input.MaskKeyboard
	}
	if cfg.showMouse {
		mask |= input.MaskMouse
	}
	session, err := r.platform.StartCapture(mask, r.platform.Post, func(ev input.Event) {
		r.onEvent(gen, ev)
	})
	if err != nil {
		r.machine.Clear()
		if r.surface != nil {
			r.surface.Clear()
			r.surface.Close()
			r.surface = nil
		}
		r.session = nil
		r.active = false
		r.ctrl.SetStatus(controller.StatusFailed, err.Error())
		return
	}
	r.session = session
	r.activeCfg = cfg
	r.active = true
	r.ctrl.SetStatus(controller.StatusRunning, "")
	now := r.platform.Now()
	r.render(now)
	r.schedule(gen, now)
}

func (r *Runtime) stopSession() {
	r.generation++
	r.cancelTimer()
	if r.session != nil {
		r.session.Stop()
		r.session = nil
	}
	r.machine.Clear()
	if r.surface != nil {
		r.surface.Clear()
		r.surface.Close()
		r.surface = nil
	}
	r.active = false
}

func (r *Runtime) onEvent(gen int, ev input.Event) {
	if r.closed || !r.active || gen != r.generation || r.session == nil {
		return
	}
	if ev.Kind == input.KeyDown || ev.Kind == input.KeyUp {
		ev.DisplayID = r.platform.ForegroundDisplayID()
	} else {
		ev.DisplayID = r.platform.PointDisplayID(ev.Point.X, ev.Point.Y)
	}
	now := r.platform.Now()
	at := ev.At
	if at.IsZero() {
		at = now
	}
	r.machine.Apply(ev, at)
	r.machine.Advance(now)
	r.render(now)
	r.schedule(gen, now)
}

func (r *Runtime) render(now time.Time) {
	if r.surface != nil {
		r.surface.Render(r.machine.Snapshot(), now)
	}
}

func (r *Runtime) schedule(gen int, now time.Time) {
	r.cancelTimer()
	deadline, ok := r.machine.NextDeadline(now)
	if !ok {
		return
	}
	delay := max(deadline.Sub(now), 0)
	r.timerCancel = r.platform.After(delay, func() {
		r.platform.Post(func() { r.tick(gen) })
	})
}

func (r *Runtime) cancelTimer() {
	if r.timerCancel != nil {
		r.timerCancel()
		r.timerCancel = nil
	}
}

func (r *Runtime) tick(gen int) {
	if r.closed || !r.active || gen != r.generation || r.session == nil {
		return
	}
	now := r.platform.Now()
	r.machine.Advance(now)
	r.render(now)
	r.schedule(gen, now)
}

func (r *Runtime) displaysChanged() {
	if r.closed || !r.active {
		return
	}
	now := r.platform.Now()
	r.machine.ClearMouse()
	r.machine.Advance(now)
	r.render(now)
	r.schedule(r.generation, now)
}
