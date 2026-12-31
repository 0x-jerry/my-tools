package floatingwindow

import (
	"sync"
	"testing"

	"my-tools/internal/components/nativewindow"
)

var _ nativewindow.ManagedWindow = (*nativewindow.Window)(nil)
var _ nativewindow.ManagedWindow = (*fakeWindow)(nil)

type fakePlatform struct {
	mu      sync.Mutex
	windows []*fakeWindow
	cursorX int
	cursorY int
	area    nativewindow.Rect
}

func (p *fakePlatform) Post(fn func()) { fn() }
func (p *fakePlatform) NewWindow(_ func() string, _, _ int, content func()) nativewindow.ManagedWindow {
	w := &fakeWindow{platform: p, content: content}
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
	platform     *fakePlatform
	content      func()
	visible      bool
	showCount    int
	hideCount    int
	destroyCount int
	top          bool
	x, y         int
	onClose      func()
	onBlur       func()
}

func (w *fakeWindow) Show()                   { w.visible = true; w.showCount++ }
func (w *fakeWindow) ShowInactive()           { w.visible = true; w.showCount++ }
func (w *fakeWindow) Hide()                   { w.visible = false; w.hideCount++ }
func (w *fakeWindow) Destroy()                { w.destroyCount++ }
func (w *fakeWindow) IsVisible() bool         { return w.visible }
func (w *fakeWindow) SetAlwaysOnTop(on bool)  { w.top = on }
func (w *fakeWindow) SetPosition(x, y int)    { w.x, w.y = x, y }
func (w *fakeWindow) SetContentSize(int, int) {}
func (w *fakeWindow) Invalidate()             {}
func (w *fakeWindow) OnClose(fn func())       { w.onClose = fn }
func (w *fakeWindow) OnBlur(fn func())        { w.onBlur = fn }
func (w *fakeWindow) blur() {
	if w.onBlur != nil {
		w.onBlur()
	}
}

func TestPlaceClampsToWorkArea(t *testing.T) {
	area := nativewindow.Rect{X: 0, Y: 0, Width: 1000, Height: 700}
	x, y := Place(990, 690, area, 400, 500)
	if x < 0 || y < 0 || x+400 > 1000 || y+500 > 700 {
		t.Fatalf("place = %d,%d", x, y)
	}
	x, y = Place(-50, -50, area, 400, 500)
	if x != 0 || y != 0 {
		t.Fatalf("negative clamp = %d,%d", x, y)
	}
}

func TestManagerLazyCreateReuseAndStopIdempotent(t *testing.T) {
	p := &fakePlatform{area: nativewindow.Rect{Width: 1200, Height: 800}}
	m := New(Config{
		Platform: p,
		Title:    func() string { return "title" },
		Width:    400,
		Height:   500,
		Content:  func() {},
	})
	if p.count() != 0 {
		t.Fatal("window created before show")
	}
	m.Show()
	m.Show()
	if p.count() != 1 || !p.windows[0].visible {
		t.Fatalf("windows = %d", p.count())
	}
	w := p.windows[0]
	if w.content == nil {
		t.Fatal("content not passed")
	}
	if w.x <= 0 || w.y <= 0 {
		t.Fatalf("position = %d,%d", w.x, w.y)
	}
	m.Stop()
	m.Stop()
	if w.destroyCount != 1 {
		t.Fatalf("destroy count = %d", w.destroyCount)
	}
	m.Show()
	if p.count() != 1 {
		t.Fatal("stopped manager created a window")
	}
}

func TestManagerDestroyOnBlur(t *testing.T) {
	p := &fakePlatform{area: nativewindow.Rect{Width: 1200, Height: 800}}
	pinned := false
	m := New(Config{
		Platform:      p,
		Width:         400,
		Height:        500,
		Content:       func() {},
		Pinned:        func() bool { return pinned },
		DestroyOnBlur: func() bool { return !pinned },
	})
	m.Show()
	w := p.windows[0]
	w.blur()
	if w.destroyCount != 1 {
		t.Fatalf("destroy count = %d", w.destroyCount)
	}
	pinned = true
	m.Show()
	if p.count() != 2 || !p.windows[1].visible {
		t.Fatalf("window count = %d", p.count())
	}
	p.windows[1].blur()
	if p.windows[1].destroyCount != 0 || !p.windows[1].visible {
		t.Fatal("pinned window destroyed on blur")
	}
}

func TestManagerPin(t *testing.T) {
	p := &fakePlatform{area: nativewindow.Rect{Width: 1200, Height: 800}}
	pinned := false
	m := New(Config{
		Platform: p,
		Width:    400,
		Height:   500,
		Content:  func() {},
		Pinned:   func() bool { return pinned },
	})
	pinned = true
	m.Show()
	w := p.windows[0]
	if !w.top {
		t.Fatal("initial pin not applied")
	}
	pinned = false
	m.ApplyPin()
	if w.top {
		t.Fatal("pin not cleared")
	}
	m.Stop()
	pinned = true
	m.ApplyPin()
	if w.top {
		t.Fatal("stopped manager applied pin")
	}
}
