package window

import (
	"context"
	"database/sql"
	"sync"
	"testing"
	"time"

	"my-tools/internal/components/floatingwindow"
	"my-tools/internal/components/nativewindow"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/database"
	"my-tools/internal/tool"
	"my-tools/tools/llm/ai"
	"my-tools/tools/llm/controller"
	"my-tools/tools/llm/store"
)

type Window = floatingwindow.Window
type Options = floatingwindow.Options

type fakePlatform struct {
	mu      sync.Mutex
	windows []*fakeWindow
	content func()
	cursorX int
	cursorY int
	area    nativewindow.Rect
	postCnt int
}

func (p *fakePlatform) Post(fn func()) {
	p.mu.Lock()
	p.postCnt++
	p.mu.Unlock()
	fn()
}
func (p *fakePlatform) NewWindow(_ Options, content func()) Window {
	p.mu.Lock()
	defer p.mu.Unlock()
	w := &fakeWindow{platform: p}
	p.windows = append(p.windows, w)
	p.content = content
	return w
}
func (p *fakePlatform) Cursor() (int, int) { return p.cursorX, p.cursorY }
func (p *fakePlatform) WorkArea(int, int) nativewindow.Rect {
	return p.area
}
func (p *fakePlatform) count() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.windows)
}

type fakeWindow struct {
	platform     *fakePlatform
	visible      bool
	showCount    int
	hideCount    int
	destroyCount int
	top          bool
	x, y         int
	onClose      func()
}

func (w *fakeWindow) Show()                  { w.visible = true; w.showCount++ }
func (w *fakeWindow) Hide()                  { w.visible = false; w.hideCount++ }
func (w *fakeWindow) Destroy()               { w.destroyCount++ }
func (w *fakeWindow) IsVisible() bool        { return w.visible }
func (w *fakeWindow) SetAlwaysOnTop(on bool) { w.top = on }
func (w *fakeWindow) SetPosition(x, y int)   { w.x, w.y = x, y }
func (w *fakeWindow) OnClose(fn func())      { w.onClose = fn }
func (w *fakeWindow) OnBlur(func())          {}

type fakeHost struct {
	mu     sync.Mutex
	opened []string
	apply  []func(tool.Controller)
	target tool.Controller
}

func (h *fakeHost) Confirm(tool.ConfirmRequest, func()) {}
func (h *fakeHost) OpenTool(id string, apply func(tool.Controller)) {
	h.mu.Lock()
	h.opened = append(h.opened, id)
	h.apply = append(h.apply, apply)
	target := h.target
	h.mu.Unlock()
	if target != nil && apply != nil {
		apply(target)
	}
}
func (h *fakeHost) Activate()                         {}
func (h *fakeHost) CloseTray()                        {}
func (h *fakeHost) Audio() tool.AudioPlayer           { return nil }
func (h *fakeHost) OpenLink(string) bool              { return false }
func (h *fakeHost) OpenExternal(string) error         { return nil }
func (h *fakeHost) ActionCatalog() tool.ActionCatalog { return nil }
func (h *fakeHost) Settings() tool.Settings           { return nil }
func (h *fakeHost) OpenSettings(string)               {}
func (h *fakeHost) openedCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.opened)
}

type fakeStreamer struct{}

func (fakeStreamer) Stream(context.Context, ai.Request, func(ai.Delta)) error {
	return nil
}
func (fakeStreamer) Models(context.Context, string, string) ([]string, error) { return nil, nil }
func (fakeStreamer) CloseIdleConnections()                                    {}

type scriptedStreamer struct {
	steps chan ai.Delta
	acks  chan struct{}
}

func newScriptedStreamer() *scriptedStreamer {
	return &scriptedStreamer{steps: make(chan ai.Delta), acks: make(chan struct{})}
}

func (s *scriptedStreamer) Stream(ctx context.Context, _ ai.Request, onDelta func(ai.Delta)) error {
	for {
		select {
		case delta, ok := <-s.steps:
			if !ok {
				return nil
			}
			onDelta(delta)
			s.acks <- struct{}{}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (s *scriptedStreamer) push(t *testing.T, chunk string) {
	t.Helper()
	s.pushDelta(t, ai.Delta{Content: chunk})
}

func (s *scriptedStreamer) pushReasoning(t *testing.T, text string) {
	t.Helper()
	s.pushDelta(t, ai.Delta{Reasoning: text})
}

func (s *scriptedStreamer) pushDelta(t *testing.T, delta ai.Delta) {
	t.Helper()
	s.steps <- delta
	select {
	case <-s.acks:
	case <-time.After(time.Second):
		t.Fatal("streamer did not accept chunk")
	}
}

func (s *scriptedStreamer) finish() { close(s.steps) }

func (s *scriptedStreamer) Models(context.Context, string, string) ([]string, error) {
	return nil, nil
}

func (s *scriptedStreamer) CloseIdleConnections() {}

func newTestRuntime(t *testing.T, host tool.Host, platform floatingwindow.Platform) (*Runtime, *controller.Controller) {
	t.Helper()
	rt, ctrl, _ := newTestRuntimeWithSettings(t, host, platform, fakeStreamer{})
	return rt, ctrl
}

func newTestRuntimeWithSettings(t *testing.T, host tool.Host, platform floatingwindow.Platform, streamer controller.Streamer) (*Runtime, *controller.Controller, *appsettings.Controller) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := database.Migrate(ctx, db, controller.ToolID); err != nil {
		t.Fatal(err)
	}
	settingsStore := appsettings.NewStore(t.TempDir())
	prefs, err := settingsStore.Load()
	if err != nil {
		t.Fatal(err)
	}
	settingsCtrl := appsettings.NewController(settingsStore, prefs)
	ctrl, err := controller.New(ctx, store.New(db), settingsCtrl, streamer)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ctrl.Close() })
	if fh, ok := host.(*fakeHost); ok {
		fh.target = ctrl
	}
	return NewWithPlatform(ctrl, host, platform), ctrl, settingsCtrl
}

func TestRuntimeLazyWindowReuseAndStopIdempotent(t *testing.T) {
	p := &fakePlatform{area: nativewindow.Rect{Width: 1200, Height: 800}}
	rt, _ := newTestRuntime(t, &fakeHost{}, p)
	if p.count() != 0 {
		t.Fatal("window created before show")
	}
	rt.Show()
	rt.Show()
	if p.count() != 1 || len(p.windows) != 1 || !p.windows[0].visible {
		t.Fatalf("windows = %d", p.count())
	}
	if p.windows[0].x <= 0 || p.windows[0].y <= 0 {
		t.Fatalf("position = %d,%d", p.windows[0].x, p.windows[0].y)
	}
	rt.Stop()
	rt.Stop()
	if p.windows[0].destroyCount != 1 {
		t.Fatalf("destroy count = %d", p.windows[0].destroyCount)
	}
	rt.Show()
	if p.count() != 1 {
		t.Fatal("stopped runtime created a window")
	}
}

func TestRuntimeOpenAgentCloseCleansEmptyChatAndUnknownOpensPrompts(t *testing.T) {
	p := &fakePlatform{area: nativewindow.Rect{Width: 1200, Height: 800}}
	host := &fakeHost{}
	rt, ctrl := newTestRuntime(t, host, p)
	rt.OpenAgent("missing", "text")
	if host.openedCount() != 1 {
		t.Fatalf("opened = %d", host.openedCount())
	}
	nav := ctrl.Snapshot().Nav
	if nav.Page != controller.PagePrompts || nav.Notice.Kind != "unknown-agent" {
		t.Fatalf("nav = %+v", nav)
	}
	rt.OpenAgent("explain", "")
	if len(ctrl.Snapshot().Chats) != 1 {
		t.Fatalf("chats = %+v", ctrl.Snapshot().Chats)
	}
	chatID := ctrl.Snapshot().Chat.ID
	rt.Close()
	if p.windows[0].visible {
		t.Fatal("window still visible after close")
	}
	for _, c := range ctrl.Snapshot().Chats {
		if c.ID == chatID {
			t.Fatal("empty chat not deleted on close")
		}
	}
}

func TestRuntimePinAndOpenMainKeepsSession(t *testing.T) {
	p := &fakePlatform{area: nativewindow.Rect{Width: 1200, Height: 800}}
	host := &fakeHost{}
	rt, ctrl := newTestRuntime(t, host, p)
	if err := ctrl.SetPinChat(true); err != nil {
		t.Fatal(err)
	}
	rt.Show()
	if !p.windows[0].top {
		t.Fatal("pin setting not applied")
	}
	if _, err := ctrl.OpenAgent("explain", ""); err != nil {
		t.Fatal(err)
	}
	chatID := ctrl.Snapshot().Chat.ID
	rt.OpenMain(chatID)
	if host.openedCount() == 0 {
		t.Fatal("OpenMain did not open tool page")
	}
	if p.windows[0].visible {
		t.Fatal("window still visible after OpenMain")
	}
	if ctrl.Snapshot().Chat.ID != chatID {
		t.Fatal("OpenMain cleared active chat")
	}
}

func TestPlaceClampsToWorkArea(t *testing.T) {
	area := nativewindow.Rect{X: 0, Y: 0, Width: 1000, Height: 700}
	x, y := floatingwindow.Place(990, 690, area, 400, 500)
	if x < 0 || y < 0 || x+400 > 1000 || y+500 > 700 {
		t.Fatalf("place = %d,%d", x, y)
	}
	x, y = floatingwindow.Place(-50, -50, area, 400, 500)
	if x != 0 || y != 0 {
		t.Fatalf("negative clamp = %d,%d", x, y)
	}
}
