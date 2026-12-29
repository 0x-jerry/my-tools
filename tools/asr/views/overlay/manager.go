package overlay

import (
	"sync/atomic"
	"time"

	"my-tools/tools/asr/controller"
)

const closeDelay = time.Second

// Manager follows controller phases and drives the floating overlay window.
type Manager struct {
	ctrl     *controller.Controller
	platform Platform
	state    *State
	after    func(time.Duration, func()) func()

	win         Window
	active      bool
	busy        bool
	done        bool
	text        string
	gen         uint64
	closeCancel func()
	unwatch     func()
	stopped     atomic.Bool
}

// Activate starts the overlay with the real UI platform.
func Activate(ctrl *controller.Controller) func() {
	_, stop := ActivateWith(ctrl, mygoPlatform{})
	return stop
}

// ActivateWith starts the overlay with injected platform dependencies.
func ActivateWith(ctrl *controller.Controller, platform Platform) (*Manager, func()) {
	m := &Manager{
		ctrl:     ctrl,
		platform: platform,
		state:    NewState(),
		after: func(d time.Duration, fn func()) func() {
			t := time.AfterFunc(d, fn)
			return func() { t.Stop() }
		},
	}
	m.unwatch = ctrl.Subscribe(func() {
		platform.Post(m.sync)
	})
	m.sync()
	return m, m.Stop
}

// Stop removes the overlay and releases its window.
func (m *Manager) Stop() {
	if !m.stopped.CompareAndSwap(false, true) {
		return
	}
	if m.unwatch != nil {
		m.unwatch()
		m.unwatch = nil
	}
	m.cancelClose()
	m.active = false
	m.busy = false
	m.done = false
	m.text = ""
	m.state.Clear()
	m.destroyWindow()
}

func (m *Manager) sync() {
	if m.stopped.Load() {
		return
	}
	st := m.ctrl.Snapshot()
	switch st.Phase {
	case controller.PhaseLoading:
		m.showBusy(StageLoading, "")
	case controller.PhaseRecording:
		m.showBusy(StageRecording, st.PartialText)
	case controller.PhaseTranscribing:
		m.showBusy(StageTranscribing, st.PartialText)
	case controller.PhaseInjecting:
		m.showBusy(StageInjecting, st.LastText)
	case controller.PhaseReady, controller.PhaseError:
		m.complete(st)
	}
}

func (m *Manager) showBusy(stage Stage, text string) {
	if !m.active || m.done {
		m.cancelClose()
		m.gen++
		m.active = true
		m.busy = true
		m.done = false
		m.text = ""
	}
	if stage == StageInjecting {
		m.text = text
	}
	m.render(ViewState{Stage: stage, Text: text})
}

func (m *Manager) complete(st controller.State) {
	if !m.active || !m.busy || m.done {
		return
	}
	m.busy = false
	m.done = true
	view := ViewState{Text: m.text}
	if st.Phase == controller.PhaseError {
		view.Stage = StageError
		view.Message = st.Error
	} else if m.text == "" {
		view.Stage = StageNoSpeech
		view.Text = ""
	} else {
		view.Stage = StageResult
		view.Message = st.Notice
	}
	m.render(view)
	m.scheduleClose(m.gen)
}

func (m *Manager) render(view ViewState) {
	m.state.Set(view)
	m.drawWindow(view)
}

func (m *Manager) drawWindow(view ViewState) {
	if m.win == nil {
		m.win = m.platform.NewWindow(func() { View(m.state) })
		if m.win == nil {
			return
		}
	}
	area := m.platform.WorkArea()
	width, height := overlayWindowSize(view, area.Width)
	m.win.SetContentSize(width, height)
	x := area.X + (area.Width-width)/2
	y := area.Y + area.Height - height - overlayBottomMargin
	if area.Width <= 0 || area.Height <= 0 {
		x, y = 0, 0
	}
	m.win.SetPosition(x, y)
	m.win.ShowInactive()
	m.win.Invalidate()
}

func (m *Manager) scheduleClose(gen uint64) {
	m.cancelClose()
	if m.stopped.Load() {
		return
	}
	after := m.after
	if after == nil {
		after = func(d time.Duration, fn func()) func() {
			t := time.AfterFunc(d, fn)
			return func() { t.Stop() }
		}
	}
	m.closeCancel = after(closeDelay, func() {
		m.platform.Post(func() { m.closeSession(gen) })
	})
}

func (m *Manager) closeSession(gen uint64) {
	if m.stopped.Load() || gen != m.gen {
		return
	}
	m.cancelClose()
	m.active = false
	m.busy = false
	m.done = false
	m.text = ""
	m.state.Clear()
	m.destroyWindow()
}

func (m *Manager) cancelClose() {
	if m.closeCancel != nil {
		m.closeCancel()
		m.closeCancel = nil
	}
}

func (m *Manager) destroyWindow() {
	if m.win == nil {
		return
	}
	win := m.win
	m.win = nil
	win.Destroy()
}
