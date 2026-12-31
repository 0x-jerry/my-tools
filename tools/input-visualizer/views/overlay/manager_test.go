package overlay

import (
	"testing"
	"time"

	"my-tools/internal/components/inputvisual"
	"my-tools/internal/components/nativewindow"
	"my-tools/tools/input-visualizer/controller"
	"my-tools/tools/input-visualizer/input"
	"my-tools/tools/input-visualizer/presentation"
)

type fakeWindow struct {
	shown      bool
	showCalls  int
	destroyed  bool
	invalidate int
	sizeCalls  int
	posCalls   int
	x, y       int
	width      int
	height     int
}

func (w *fakeWindow) Show()                       { w.shown = true }
func (w *fakeWindow) ShowInactive()               { w.shown = true; w.showCalls++ }
func (w *fakeWindow) Hide()                       { w.shown = false }
func (w *fakeWindow) Destroy()                    { w.destroyed = true; w.shown = false }
func (w *fakeWindow) IsVisible() bool             { return w.shown }
func (w *fakeWindow) SetAlwaysOnTop(bool)         {}
func (w *fakeWindow) SetContentSize(width, h int) { w.width, w.height = width, h; w.sizeCalls++ }
func (w *fakeWindow) SetPosition(x, y int)        { w.x, w.y = x, y; w.posCalls++ }
func (w *fakeWindow) Invalidate()                 { w.invalidate++ }
func (w *fakeWindow) OnClose(func())              {}
func (w *fakeWindow) OnBlur(func())               {}

type fakePlatform struct {
	displays []nativewindow.Display
	windows  []*fakeWindow
}

func (p *fakePlatform) NewWindow(content func()) nativewindow.ManagedWindow {
	w := &fakeWindow{}
	p.windows = append(p.windows, w)
	return w
}

func (p *fakePlatform) Displays() []nativewindow.Display { return p.displays }

func (p *fakePlatform) Now() time.Time { return time.Unix(1000, 0) }

func newTestManager(p *fakePlatform, opts Options) *Manager {
	return newManager(p.Displays, p.NewWindow, opts)
}

func newFakePlatform() *fakePlatform {
	return &fakePlatform{
		displays: []nativewindow.Display{
			{ID: 1, Work: nativewindow.Rect{X: 0, Y: 0, Width: 1920, Height: 1080}},
			{ID: 2, Work: nativewindow.Rect{X: 1920, Y: 0, Width: 1280, Height: 720}},
		},
	}
}

func sampleSnapshot() presentation.Snapshot {
	return presentation.Snapshot{
		DisplayID: 1,
		Keyboard: presentation.KeyboardView{
			DisplayID: 1,
			Current:   []input.KeyLabel{{Special: input.SpecialCtrlLeft}, {Text: "A"}},
		},
		Effects: []presentation.MouseEffect{{
			ID: 1, DisplayID: 1, Button: input.ButtonLeft, Pressed: true,
		}},
		Scroll: &presentation.ScrollHint{DisplayID: 1, Axis: presentation.AxisVertical, Direction: 1},
	}
}

func TestWindowOptionsAreClickThroughAndFocusless(t *testing.T) {
	opts := windowOptions()
	if !opts.IgnoreMouseEvents || !opts.DisableFocus || !opts.Transparent || !opts.Panel ||
		!opts.AlwaysOnTop || !opts.SkipTaskbar || !opts.Hidden {
		t.Fatalf("window options = %+v", opts)
	}
	if opts.Width != overlayWidth || opts.Height != overlayHeight {
		t.Fatalf("window size = %dx%d", opts.Width, opts.Height)
	}
	if opts.DisableMove {
		t.Fatal("DisableMove must stay false so SetPosition works")
	}
}

func TestSingleWindowCombinedRenderReuseAndEmptyContent(t *testing.T) {
	p := newFakePlatform()
	m := newTestManager(p, Options{ShowKeyboard: true, ShowMouse: true, Position: controller.PositionBottom})
	defer m.Close()
	if len(p.windows) != 1 {
		t.Fatalf("prewarmed windows = %d", len(p.windows))
	}
	snap := sampleSnapshot()
	m.Render(snap, p.Now())
	win := p.windows[0]
	if !win.shown || win.width != overlayWidth || win.height != overlayHeight {
		t.Fatalf("overlay window = %+v", win)
	}
	if win.x != (1920-overlayWidth)/2 || win.y != 1080-overlayHeight-overlayMargin {
		t.Fatalf("bottom position = %d,%d size=%dx%d", win.x, win.y, win.width, win.height)
	}
	m.Render(snap, p.Now())
	if len(p.windows) != 1 || win.showCalls != 1 || win.sizeCalls != 1 || win.posCalls != 1 {
		t.Fatalf("duplicate render adjusted window: windows=%d show=%d size=%d pos=%d",
			len(p.windows), win.showCalls, win.sizeCalls, win.posCalls)
	}
	m.Render(presentation.Snapshot{}, p.Now())
	if !win.shown || win.showCalls != 1 {
		t.Fatalf("empty snapshot hid window: shown=%v showCalls=%d", win.shown, win.showCalls)
	}
	empty := m.window.state.Snapshot()
	if empty.Mouse == nil || *empty.Mouse != (inputvisual.MouseIconState{}) || len(empty.Keys) != 0 {
		t.Fatalf("idle snapshot content = %+v", empty)
	}
	m.Render(snap, p.Now())
	if m.window.state.Snapshot().Empty() {
		t.Fatal("content did not return after empty render")
	}
	m.Clear()
	if !win.shown || win.showCalls != 1 || !m.window.state.Snapshot().Empty() {
		t.Fatal("Clear hid the window or kept content")
	}
	m.Close()
	if !win.destroyed {
		t.Fatal("Close did not destroy window")
	}
}

func TestFixedWindowAcrossContentSizeChanges(t *testing.T) {
	p := newFakePlatform()
	m := newTestManager(p, Options{ShowKeyboard: true, ShowMouse: true, Position: controller.PositionBottom})
	defer m.Close()
	m.Render(sampleSnapshot(), p.Now())
	win := p.windows[0]
	x, y := win.x, win.y
	m.Render(presentation.Snapshot{
		DisplayID: 1,
		Effects:   []presentation.MouseEffect{{ID: 1, DisplayID: 1, Button: input.ButtonRight, Pressed: true}},
	}, p.Now())
	if win.width != overlayWidth || win.height != overlayHeight || win.x != x || win.y != y {
		t.Fatalf("window moved or resized: %+v", win)
	}
	if win.sizeCalls != 1 || win.posCalls != 1 {
		t.Fatalf("window adjusted again: size=%d pos=%d", win.sizeCalls, win.posCalls)
	}
}

func TestPlacementAllPositions(t *testing.T) {
	work := nativewindow.Rect{X: 0, Y: 0, Width: 1920, Height: 1080}
	cases := []struct {
		position string
		x, y     int
	}{
		{controller.PositionTop, 860, 24},
		{controller.PositionTopRight, 1696, 24},
		{controller.PositionRight, 1696, 490},
		{controller.PositionBottomRight, 1696, 956},
		{controller.PositionBottom, 860, 956},
		{controller.PositionBottomLeft, 24, 956},
		{controller.PositionLeft, 24, 490},
		{controller.PositionTopLeft, 24, 24},
	}
	for _, tc := range cases {
		x, y := placeInWork(work, 200, 100, tc.position)
		if x != tc.x || y != tc.y {
			t.Errorf("%s = %d,%d want %d,%d", tc.position, x, y, tc.x, tc.y)
		}
	}
	cx, cy := clampPos(work, 200, 100, -500, 2000)
	if cx != 0 || cy != 1080-100 {
		t.Fatalf("clamp = %d,%d", cx, cy)
	}
	smallX, smallY := placeInWork(nativewindow.Rect{X: 100, Y: 50, Width: 100, Height: 80}, 200, 100, controller.PositionTopLeft)
	if smallX != 100 || smallY != 50 {
		t.Fatalf("oversized clamp = %d,%d", smallX, smallY)
	}
}

func TestCombinedRenderUsesLatestDisplayAndContentFlags(t *testing.T) {
	p := newFakePlatform()
	m := newTestManager(p, Options{ShowKeyboard: true, ShowMouse: true, Position: controller.PositionTopRight})
	defer m.Close()
	snap := sampleSnapshot()
	snap.DisplayID = 2
	m.Render(snap, p.Now())
	win := p.windows[0]
	if win.x != 1920+1280-overlayWidth-overlayMargin || win.y != overlayMargin {
		t.Fatalf("top-right on display 2 = %d,%d size=%dx%d", win.x, win.y, win.width, win.height)
	}
	if fallback, ok := findDisplay(p.displays, 999); !ok || fallback.ID != 1 {
		t.Fatalf("fallback display = %+v %v", fallback, ok)
	}

	keyboardOnly := newTestManager(p, Options{ShowKeyboard: true, ShowMouse: false})
	defer keyboardOnly.Close()
	keyboardOnly.Render(presentation.Snapshot{
		DisplayID: 1,
		Keyboard:  presentation.KeyboardView{DisplayID: 1, Current: []input.KeyLabel{{Text: "A"}}},
	}, p.Now())
	keyboardWin := p.windows[1]
	if !keyboardWin.shown || keyboardWin.width != overlayWidth || keyboardWin.height != overlayHeight {
		t.Fatalf("keyboard-only window = %+v", keyboardWin)
	}

	mouseOnly := newTestManager(p, Options{ShowKeyboard: false, ShowMouse: true})
	defer mouseOnly.Close()
	mouseOnly.Render(presentation.Snapshot{
		DisplayID: 1,
		Effects:   []presentation.MouseEffect{{ID: 1, DisplayID: 1, Button: input.ButtonLeft, Pressed: true}},
	}, p.Now())
	mouseWin := p.windows[2]
	if !mouseWin.shown || mouseWin.width != overlayWidth || mouseWin.height != overlayHeight {
		t.Fatalf("mouse-only window = %+v", mouseWin)
	}

	none := newTestManager(p, Options{ShowKeyboard: false, ShowMouse: false})
	defer none.Close()
	if len(p.windows) != 3 {
		t.Fatalf("disabled manager should not prewarm: %d", len(p.windows))
	}
	none.Render(snap, p.Now())
	if len(p.windows) != 3 {
		t.Fatal("disabled manager created window")
	}
}
