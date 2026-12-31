package overlay

import (
	"context"
	"testing"
	"time"

	"my-tools/internal/components/nativewindow"
	"my-tools/tools/asr/controller"
)

type fakeWindow struct {
	visible     bool
	destroyed   bool
	shows       int
	invalidates int
	width       int
	height      int
	x           int
	y           int
}

func (w *fakeWindow) Show() { w.visible = true }
func (w *fakeWindow) ShowInactive() {
	w.visible = true
	w.shows++
}
func (w *fakeWindow) Hide() { w.visible = false }
func (w *fakeWindow) Destroy() {
	w.visible = false
	w.destroyed = true
}
func (w *fakeWindow) IsVisible() bool     { return w.visible }
func (w *fakeWindow) SetAlwaysOnTop(bool) {}
func (w *fakeWindow) SetContentSize(width, height int) {
	w.width = width
	w.height = height
}
func (w *fakeWindow) SetPosition(x, y int) {
	w.x = x
	w.y = y
}
func (w *fakeWindow) Invalidate()    { w.invalidates++ }
func (w *fakeWindow) OnClose(func()) {}
func (w *fakeWindow) OnBlur(func())  {}

type fakePlatform struct {
	area    nativewindow.Rect
	windows []*fakeWindow
	content []func()
}

func (p *fakePlatform) Post(fn func()) { fn() }
func (p *fakePlatform) NewWindow(content func()) nativewindow.ManagedWindow {
	w := &fakeWindow{}
	p.windows = append(p.windows, w)
	p.content = append(p.content, content)
	return w
}
func (p *fakePlatform) WorkArea() nativewindow.Rect { return p.area }

type scheduledCall struct {
	delay   time.Duration
	fn      func()
	stopped bool
}

type fakeAfter struct {
	calls []*scheduledCall
}

func (a *fakeAfter) schedule(d time.Duration, fn func()) func() {
	call := &scheduledCall{delay: d, fn: fn}
	a.calls = append(a.calls, call)
	return func() { call.stopped = true }
}

func (a *fakeAfter) last() *scheduledCall {
	if len(a.calls) == 0 {
		return nil
	}
	return a.calls[len(a.calls)-1]
}

func newOverlayTest(t *testing.T) (*controller.Controller, *fakePlatform, *fakeAfter, *Manager, func()) {
	t.Helper()
	ctrl := controller.New(context.Background(), nil, nil)
	p := &fakePlatform{area: nativewindow.Rect{X: 0, Y: 0, Width: 1920, Height: 1040}}
	after := &fakeAfter{}
	m, stop := activateWith(ctrl, p.Post, p.NewWindow, p.WorkArea)
	m.after = after.schedule
	t.Cleanup(func() {
		stop()
		_ = ctrl.Close()
	})
	return ctrl, p, after, m, stop
}

func TestOverlayShowsProgressAndClosesAfterResult(t *testing.T) {
	ctrl, p, after, m, _ := newOverlayTest(t)
	if len(p.windows) != 0 {
		t.Fatalf("idle overlay created %d windows", len(p.windows))
	}

	ctrl.SetRuntimeState(controller.PhaseLoading, "", "")
	if len(p.windows) != 1 {
		t.Fatalf("loading created %d windows", len(p.windows))
	}
	win := p.windows[0]
	if !win.visible {
		t.Fatal("overlay not visible while loading")
	}
	if m.state.Snapshot().Stage != StageLoading {
		t.Fatalf("stage = %v", m.state.Snapshot().Stage)
	}
	_, height := overlayWindowSize(ViewState{Stage: StageLoading}, 1920)
	if win.width != overlayCompactWidth || win.height != height {
		t.Fatalf("size = %dx%d, want %dx%d", win.width, win.height, overlayCompactWidth, height)
	}
	if win.x != (1920-overlayCompactWidth)/2 || win.y != 1040-height-overlayBottomMargin {
		t.Fatalf("position = (%d,%d)", win.x, win.y)
	}

	ctrl.SetRuntimeState(controller.PhaseRecording, "", "")
	if m.state.Snapshot().Stage != StageRecording || len(p.windows) != 1 {
		t.Fatalf("recording stage=%v windows=%d", m.state.Snapshot().Stage, len(p.windows))
	}
	ctrl.SetPartialText("live partial")
	if st := m.state.Snapshot(); st.Stage != StageRecording || st.Text != "live partial" {
		t.Fatalf("recording partial = %+v", st)
	}
	if win.width != overlayWideWidth {
		t.Fatalf("recording partial width = %d, want %d", win.width, overlayWideWidth)
	}
	ctrl.SetPartialText("")
	ctrl.SetRuntimeState(controller.PhaseTranscribing, "", "")
	if m.state.Snapshot().Stage != StageTranscribing {
		t.Fatalf("transcribing stage = %v", m.state.Snapshot().Stage)
	}
	ctrl.SetLastText("hello world")
	ctrl.SetRuntimeState(controller.PhaseInjecting, "", "")
	if st := m.state.Snapshot(); st.Stage != StageInjecting || st.Text != "hello world" {
		t.Fatalf("injecting state = %+v", st)
	}
	ctrl.SetRuntimeState(controller.PhaseReady, "", "")
	if st := m.state.Snapshot(); st.Stage != StageResult || st.Text != "hello world" || st.Message != "" {
		t.Fatalf("result state = %+v", st)
	}
	if !win.visible || len(p.windows) != 1 {
		t.Fatal("result did not keep the same visible window")
	}
	if win.width != overlayWideWidth {
		t.Fatalf("result width = %d, want %d", win.width, overlayWideWidth)
	}
	_, resultHeight := overlayWindowSize(ViewState{Stage: StageResult, Text: "hello world"}, 1920)
	if win.height != resultHeight || win.x != (1920-overlayWideWidth)/2 || win.y != 1040-resultHeight-overlayBottomMargin {
		t.Fatalf("result bounds = %dx%d at (%d,%d)", win.width, win.height, win.x, win.y)
	}
	call := after.last()
	if call == nil || call.delay != time.Second || call.stopped {
		t.Fatalf("close call = %+v", call)
	}
	call.fn()
	if !win.destroyed || m.win != nil || m.state.Snapshot().Stage != StageNone {
		t.Fatalf("close did not destroy overlay: destroyed=%v win=%v stage=%v", win.destroyed, m.win, m.state.Snapshot().Stage)
	}
}

func TestOverlayNoSpeechErrorAndTargetChanged(t *testing.T) {
	ctrl, p, after, m, _ := newOverlayTest(t)

	ctrl.SetRuntimeState(controller.PhaseLoading, "", "")
	ctrl.SetRuntimeState(controller.PhaseTranscribing, "", "")
	ctrl.SetRuntimeState(controller.PhaseReady, "", "")
	if st := m.state.Snapshot(); st.Stage != StageNoSpeech {
		t.Fatalf("no speech state = %+v", st)
	}
	after.last().fn()
	if !p.windows[0].destroyed {
		t.Fatal("no speech overlay did not close")
	}

	ctrl.SetRuntimeState(controller.PhaseLoading, "", "")
	ctrl.SetRuntimeState(controller.PhaseError, "", "load failed")
	if st := m.state.Snapshot(); st.Stage != StageError || st.Message != "load failed" {
		t.Fatalf("error state = %+v", st)
	}
	after.last().fn()

	ctrl.SetRuntimeState(controller.PhaseLoading, "", "")
	ctrl.SetLastText("kept")
	ctrl.SetRuntimeState(controller.PhaseInjecting, "", "")
	ctrl.SetRuntimeState(controller.PhaseError, "", "inject failed")
	if st := m.state.Snapshot(); st.Stage != StageError || st.Text != "kept" || st.Message != "inject failed" {
		t.Fatalf("inject error state = %+v", st)
	}
	after.last().fn()

	ctrl.SetRuntimeState(controller.PhaseLoading, "", "")
	ctrl.SetLastText("new text")
	ctrl.SetRuntimeState(controller.PhaseInjecting, "", "")
	ctrl.SetRuntimeState(controller.PhaseReady, "target-changed", "")
	if st := m.state.Snapshot(); st.Stage != StageResult || st.Text != "new text" || st.Message != "target-changed" {
		t.Fatalf("target changed state = %+v", st)
	}
}

func TestOverlayNewUtteranceCancelsCloseAndReusesWindow(t *testing.T) {
	ctrl, p, after, m, _ := newOverlayTest(t)
	ctrl.SetRuntimeState(controller.PhaseLoading, "", "")
	ctrl.SetLastText("first")
	ctrl.SetRuntimeState(controller.PhaseInjecting, "", "")
	ctrl.SetRuntimeState(controller.PhaseReady, "", "")
	win := p.windows[0]
	firstCall := after.last()

	ctrl.SetRuntimeState(controller.PhaseLoading, "", "")
	if !firstCall.stopped {
		t.Fatal("new utterance did not cancel previous close timer")
	}
	if len(p.windows) != 1 || win.destroyed {
		t.Fatal("new utterance did not reuse the overlay window")
	}
	if m.state.Snapshot().Stage != StageLoading || m.state.Snapshot().Text != "" {
		t.Fatalf("new utterance state = %+v", m.state.Snapshot())
	}
	firstCall.fn()
	if win.destroyed || m.win != win {
		t.Fatal("stale timer closed the new utterance")
	}

	ctrl.SetLastText("second")
	ctrl.SetRuntimeState(controller.PhaseInjecting, "", "")
	ctrl.SetRuntimeState(controller.PhaseReady, "", "")
	secondCall := after.last()
	if secondCall == firstCall {
		t.Fatal("second result did not schedule a new close")
	}
	secondCall.fn()
	if !win.destroyed || m.win != nil {
		t.Fatal("second close did not destroy window")
	}
}

func TestOverlayStopClosesWindowAndIgnoresLaterStates(t *testing.T) {
	ctrl, p, _, m, stop := newOverlayTest(t)
	ctrl.SetRuntimeState(controller.PhaseLoading, "", "")
	win := p.windows[0]
	stop()
	if !win.destroyed || m.win != nil || m.state.Snapshot().Stage != StageNone {
		t.Fatal("stop did not close overlay")
	}
	ctrl.SetRuntimeState(controller.PhaseRecording, "", "")
	if len(p.windows) != 1 {
		t.Fatal("overlay kept listening after stop")
	}
	stop()
}

func TestOverlayAdaptsWidthToNarrowWorkArea(t *testing.T) {
	ctrl, p, _, _, _ := newOverlayTest(t)
	p.area = nativewindow.Rect{X: 100, Y: 40, Width: 360, Height: 400}
	ctrl.SetRuntimeState(controller.PhaseLoading, "", "")
	win := p.windows[0]
	if win.width != 312 {
		t.Fatalf("width = %d, want 312", win.width)
	}
	if win.x != 124 {
		t.Fatalf("x = %d, want 124", win.x)
	}
}
