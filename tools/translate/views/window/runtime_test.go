package window

import (
	"context"
	"sync"
	"testing"

	"my-tools/internal/components/floatingwindow"
	"my-tools/internal/components/nativewindow"
	"my-tools/internal/tool"
	"my-tools/tools/translate/adapter"
	"my-tools/tools/translate/controller"
)

type Window = floatingwindow.Window
type Options = floatingwindow.Options

type fakePlatform struct {
	mu      sync.Mutex
	windows []*fakeWindow
	cursorX int
	cursorY int
	area    nativewindow.Rect
}

func (p *fakePlatform) Post(fn func()) { fn() }
func (p *fakePlatform) NewWindow(_ Options, content func()) Window {
	w := &fakeWindow{}
	p.mu.Lock()
	p.windows = append(p.windows, w)
	p.mu.Unlock()
	return w
}
func (p *fakePlatform) Cursor() (int, int)                  { return p.cursorX, p.cursorY }
func (p *fakePlatform) WorkArea(int, int) nativewindow.Rect { return p.area }
func (p *fakePlatform) count() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.windows)
}

type fakeWindow struct {
	mu           sync.Mutex
	visible      bool
	focused      bool
	showCount    int
	hideCount    int
	destroyCount int
	x, y         int
	onClose      func()
	onBlur       func()
	top          bool
}

func (w *fakeWindow) Show() {
	w.mu.Lock()
	w.visible = true
	w.focused = true
	w.showCount++
	w.mu.Unlock()
}
func (w *fakeWindow) Hide() {
	w.mu.Lock()
	w.visible = false
	w.focused = false
	w.hideCount++
	w.mu.Unlock()
}
func (w *fakeWindow) Destroy() {
	w.mu.Lock()
	w.destroyCount++
	w.mu.Unlock()
}
func (w *fakeWindow) SetPosition(x, y int) {
	w.mu.Lock()
	w.x, w.y = x, y
	w.mu.Unlock()
}
func (w *fakeWindow) OnClose(fn func()) { w.mu.Lock(); w.onClose = fn; w.mu.Unlock() }
func (w *fakeWindow) OnBlur(fn func())  { w.mu.Lock(); w.onBlur = fn; w.mu.Unlock() }
func (w *fakeWindow) IsVisible() bool   { return w.isVisible() }
func (w *fakeWindow) SetAlwaysOnTop(on bool) {
	w.mu.Lock()
	w.top = on
	w.mu.Unlock()
}
func (w *fakeWindow) blur() {
	w.mu.Lock()
	fn := w.onBlur
	w.mu.Unlock()
	if fn != nil {
		fn()
	}
}
func (w *fakeWindow) isTop() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.top
}
func (w *fakeWindow) isFocused() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.focused
}
func (w *fakeWindow) isVisible() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.visible
}
func (w *fakeWindow) stats() (show, hide, destroy, x, y int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.showCount, w.hideCount, w.destroyCount, w.x, w.y
}

type fakeCatalog struct {
	mu   sync.Mutex
	id   string
	text string
}

func (c *fakeCatalog) Actions() []tool.ActionInfo { return nil }
func (c *fakeCatalog) Invoke(id string, req tool.ActionRequest) error {
	c.mu.Lock()
	c.id, c.text = id, req.Selection
	c.mu.Unlock()
	return nil
}

type fakeHost struct {
	mu      sync.Mutex
	opened  []string
	catalog *fakeCatalog
}

func (h *fakeHost) Confirm(tool.ConfirmRequest, func()) {}
func (h *fakeHost) OpenTool(id string, _ func(tool.Controller)) {
	h.mu.Lock()
	h.opened = append(h.opened, id)
	h.mu.Unlock()
}
func (h *fakeHost) Activate()                         {}
func (h *fakeHost) CloseTray()                        {}
func (h *fakeHost) Audio() tool.AudioPlayer           { return nil }
func (h *fakeHost) OpenLink(string) bool              { return false }
func (h *fakeHost) OpenExternal(string) error         { return nil }
func (h *fakeHost) OpenSettings(string)               {}
func (h *fakeHost) Settings() tool.Settings           { return nil }
func (h *fakeHost) ActionCatalog() tool.ActionCatalog { return h.catalog }
func (h *fakeHost) openedCount() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.opened)
}

type testEngine struct{}

func (testEngine) Translate(_ context.Context, text string) (string, error) {
	return "translated:" + text, nil
}
func (testEngine) Close() error { return nil }

type testAdapter struct{}

func (testAdapter) Spec() adapter.Spec {
	return adapter.Spec{ID: "fake", Name: "Fake", Languages: []adapter.Language{{Code: "en", Name: "English"}, {Code: "zh", Name: "中文"}}}
}
func (testAdapter) Supports(from, to string) bool             { return from != "" && to != "" && from != to }
func (testAdapter) Plan(string, string) (adapter.Plan, error) { return adapter.Plan{}, nil }
func (testAdapter) Install(context.Context, string, string, func(adapter.Progress)) error {
	return nil
}
func (testAdapter) NewEngine(string, string) (adapter.Engine, error) { return testEngine{}, nil }
func (testAdapter) DeleteAll() error                                 { return nil }

type testFactory struct{}

func (testFactory) Spec() adapter.Spec                   { return testAdapter{}.Spec() }
func (testFactory) Supports(a, b string) bool            { return testAdapter{}.Supports(a, b) }
func (testFactory) Open(string) (adapter.Adapter, error) { return testAdapter{}, nil }

func newRuntime(t *testing.T, host tool.Host, p floatingwindow.Platform) (*Runtime, *controller.Controller) {
	t.Helper()
	reg, err := adapter.NewRegistry(testFactory{})
	if err != nil {
		t.Fatal(err)
	}
	ctrl, err := controller.New(context.Background(), nil, reg, "data", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ctrl.Close() })
	return NewWithPlatform(ctrl, host, p), ctrl
}

func TestRuntimeLazyReuseCloseAndStop(t *testing.T) {
	p := &fakePlatform{area: nativewindow.Rect{X: 100, Y: 50, Width: 1000, Height: 700}, cursorX: 900, cursorY: 600}
	host := &fakeHost{catalog: &fakeCatalog{}}
	rt, _ := newRuntime(t, host, p)
	if p.count() != 0 {
		t.Fatal("window created eagerly")
	}
	if err := rt.Open("hello"); err != nil {
		t.Fatal(err)
	}
	if p.count() != 1 || !p.windows[0].isVisible() {
		t.Fatalf("window count = %d", p.count())
	}
	_, _, _, x, y := p.windows[0].stats()
	if x < 100 || y < 50 || x+WindowWidth > 1100 || y+WindowHeight > 750 {
		t.Fatalf("position = %d,%d", x, y)
	}
	if err := rt.Open("again"); err != nil {
		t.Fatal(err)
	}
	if p.count() != 1 {
		t.Fatal("window not reused")
	}
	rt.Close()
	if p.windows[0].isVisible() {
		t.Fatal("close did not hide")
	}
	if _, _, destroy, _, _ := p.windows[0].stats(); destroy != 0 {
		t.Fatal("close destroyed window")
	}
	rt.OpenMain()
	if host.openedCount() != 1 || p.windows[0].isVisible() {
		t.Fatalf("open main: opened=%d visible=%v", host.openedCount(), p.windows[0].isVisible())
	}
	rt.Stop()
	rt.Stop()
	if _, _, destroy, _, _ := p.windows[0].stats(); destroy != 1 {
		t.Fatalf("destroy count = %d", destroy)
	}
	if err := rt.Open("after stop"); err == nil {
		t.Fatal("opened stopped runtime")
	}
}

func TestPlaceClampsToWorkAreaAndDisplays(t *testing.T) {
	area := nativewindow.Rect{X: 100, Y: 50, Width: 1000, Height: 700}
	x, y := floatingwindow.Place(900, 600, area, WindowWidth, WindowHeight)
	if x+WindowWidth > 1100 || y+WindowHeight > 750 || x < 100 || y < 50 {
		t.Fatalf("place = %d,%d", x, y)
	}
	x, y = floatingwindow.Place(20, 10, area, WindowWidth, WindowHeight)
	if x != 100 || y != 50 {
		t.Fatalf("clamp = %d,%d", x, y)
	}
}

func TestRuntimeBlurDestroysWindow(t *testing.T) {
	p := &fakePlatform{area: nativewindow.Rect{X: 100, Y: 50, Width: 1000, Height: 700}}
	rt, _ := newRuntime(t, &fakeHost{catalog: &fakeCatalog{}}, p)
	if err := rt.Open("hello"); err != nil {
		t.Fatal(err)
	}
	p.windows[0].blur()
	if _, _, destroy, _, _ := p.windows[0].stats(); destroy != 1 {
		t.Fatalf("destroy count = %d", destroy)
	}
	if err := rt.Open("again"); err != nil {
		t.Fatal(err)
	}
	if p.count() != 2 || !p.windows[1].isVisible() {
		t.Fatalf("window count = %d", p.count())
	}
}

func TestRuntimeAppliesPinSetting(t *testing.T) {
	p := &fakePlatform{area: nativewindow.Rect{Width: 1200, Height: 800}}
	rt, ctrl := newRuntime(t, &fakeHost{catalog: &fakeCatalog{}}, p)
	if err := ctrl.SetPinFloating(true); err != nil {
		t.Fatal(err)
	}
	if err := rt.Open("hello"); err != nil {
		t.Fatal(err)
	}
	if !p.windows[0].isTop() {
		t.Fatal("pin setting not applied")
	}
	if err := ctrl.SetPinFloating(false); err != nil {
		t.Fatal(err)
	}
	rt.ApplyPin()
	if p.windows[0].isTop() {
		t.Fatal("pin setting not cleared")
	}
}

func TestRuntimeOpenEmptyShowsWindow(t *testing.T) {
	p := &fakePlatform{area: nativewindow.Rect{Width: 1200, Height: 800}}
	rt, ctrl := newRuntime(t, &fakeHost{catalog: &fakeCatalog{}}, p)
	if err := rt.Open("   "); err != nil {
		t.Fatal(err)
	}
	if p.count() != 1 || !p.windows[0].isVisible() {
		t.Fatalf("window count = %d", p.count())
	}
	if st := ctrl.Floating(); st.Phase != "" || st.Issue != "" {
		t.Fatalf("floating state = %+v", st)
	}
}

func TestRuntimeBlurKeepsPinnedWindow(t *testing.T) {
	p := &fakePlatform{area: nativewindow.Rect{Width: 1200, Height: 800}}
	rt, ctrl := newRuntime(t, &fakeHost{catalog: &fakeCatalog{}}, p)
	if err := ctrl.SetPinFloating(true); err != nil {
		t.Fatal(err)
	}
	if err := rt.Open("hello"); err != nil {
		t.Fatal(err)
	}
	p.windows[0].blur()
	if _, _, destroy, _, _ := p.windows[0].stats(); destroy != 0 {
		t.Fatalf("pinned window destroyed: %d", destroy)
	}
	if !p.windows[0].isVisible() {
		t.Fatal("pinned window hidden on blur")
	}
	if err := ctrl.SetPinFloating(false); err != nil {
		t.Fatal(err)
	}
	p.windows[0].blur()
	if _, _, destroy, _, _ := p.windows[0].stats(); destroy != 1 {
		t.Fatalf("unpinned window destroy count = %d", destroy)
	}
}

func TestRuntimeOpenFocusesWindow(t *testing.T) {
	p := &fakePlatform{area: nativewindow.Rect{Width: 1200, Height: 800}}
	rt, _ := newRuntime(t, &fakeHost{catalog: &fakeCatalog{}}, p)
	if err := rt.Open("hello"); err != nil {
		t.Fatal(err)
	}
	if !p.windows[0].isFocused() {
		t.Fatal("opened window not focused")
	}
}
