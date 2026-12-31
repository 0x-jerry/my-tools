package regionframe

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/screen-recorder/controller"
	"my-tools/tools/screen-recorder/region"
)

type fakeWindow struct {
	mu        sync.Mutex
	shown     bool
	destroyed bool
	pos       [][2]int
	sizes     [][2]int
	inputs    [][]mygo.Rectangle
	onBounds  func(x, y, width, height int)
}

func (w *fakeWindow) ShowInactive() {
	w.mu.Lock()
	w.shown = true
	w.mu.Unlock()
}
func (w *fakeWindow) Destroy() {
	w.mu.Lock()
	w.destroyed = true
	w.mu.Unlock()
}
func (w *fakeWindow) Invalidate()     {}
func (w *fakeWindow) IsVisible() bool { w.mu.Lock(); defer w.mu.Unlock(); return w.shown }
func (w *fakeWindow) SetBounds(x, y, width, height int) {
	w.mu.Lock()
	onBounds := w.onBounds
	w.mu.Unlock()
	if onBounds != nil {
		onBounds(x, y, width, height)
	}
	w.mu.Lock()
	w.pos = append(w.pos, [2]int{x, y})
	w.sizes = append(w.sizes, [2]int{width, height})
	w.mu.Unlock()
}
func (w *fakeWindow) SetInputRegion(rects []mygo.Rectangle) {
	w.mu.Lock()
	w.inputs = append(w.inputs, append([]mygo.Rectangle(nil), rects...))
	w.mu.Unlock()
}
func (w *fakeWindow) snapshot() (int, int, [][]mygo.Rectangle, bool, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.pos), len(w.sizes), append([][]mygo.Rectangle(nil), w.inputs...), w.shown, w.destroyed
}

type harness struct {
	ctrl    *controller.Controller
	cmds    <-chan controller.Command
	win     *fakeWindow
	mgr     *Manager
	posts   chan func()
	content func()
	curX    int
	curY    int
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	ctrl, err := controller.New(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	cmds, detach := ctrl.AttachRuntime()
	ctrl.SetSources([]region.Display{{
		ID:     1,
		Bounds: region.Rect{X: 0, Y: 0, Width: 1920, Height: 1080},
		Work:   region.Rect{X: 0, Y: 0, Width: 1920, Height: 1040},
		Scale:  1,
	}}, nil)
	h := &harness{ctrl: ctrl, cmds: cmds, win: &fakeWindow{}, posts: make(chan func(), 64)}
	platform := Platform{
		NewWindow: func(content func()) Window { h.content = content; return h.win },
		Post:      func(fn func()) { h.posts <- fn },
		Cursor:    func() (int, int) { return h.curX, h.curY },
		Now:       func() time.Time { return time.Unix(100, 0) },
		After:     func(time.Duration, func()) {},
	}
	h.mgr = NewWith(ctrl, platform)
	t.Cleanup(func() {
		h.mgr.Stop()
		detach()
		_ = ctrl.Close()
	})
	return h
}

func (h *harness) pump() int {
	count := 0
	for {
		select {
		case fn := <-h.posts:
			fn()
			count++
		default:
			return count
		}
	}
}

func (h *harness) wait(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		h.pump()
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	pos, sizes, inputs, shown, destroyed := h.win.snapshot()
	t.Fatalf("timed out waiting for %s; phase=%s region=%+v pos=%d sizes=%d inputs=%v shown=%v destroyed=%v", what, h.ctrl.Snapshot().Phase, h.ctrl.Snapshot().Region, pos, sizes, inputs, shown, destroyed)
}

func TestRegionFrameEditAndLockGeometry(t *testing.T) {
	h := newHarness(t)
	h.pump()
	if err := h.ctrl.OpenRegion(1); err != nil {
		t.Fatal(err)
	}
	h.wait(t, "window shown", func() bool {
		pos, sizes, inputs, shown, destroyed := h.win.snapshot()
		return shown && !destroyed && pos == 1 && sizes == 1 && len(inputs) == 1 && len(inputs[0]) == 0
	})
	pos, sizes, _, _, _ := h.win.snapshot()
	before := h.ctrl.Snapshot().Region.Selection.Rect
	h.curX, h.curY = 500, 400
	handler := h.mgr.model.pointer(region.HandleNone)
	handler(ui.PointerEvent{Kind: ui.PointerPress})
	h.curX, h.curY = 520, 410
	handler(ui.PointerEvent{Kind: ui.PointerMove})
	handler(ui.PointerEvent{Kind: ui.PointerRelease})
	h.wait(t, "moved", func() bool {
		h.pump()
		r := h.ctrl.Snapshot().Region.Selection.Rect
		p, s, _, _, _ := h.win.snapshot()
		return r.X == before.X+20 && r.Y == before.Y+10 && p > pos && s > sizes
	})
	resizeHandler := h.mgr.model.pointer(region.HandleSE)
	cur := h.ctrl.Snapshot().Region.Selection.Rect
	h.curX, h.curY = cur.Right()+region.Chrome, cur.Bottom()+region.Chrome
	resizeHandler(ui.PointerEvent{Kind: ui.PointerPress})
	h.curX, h.curY = cur.Right()-10+region.Chrome, cur.Bottom()-10+region.Chrome
	resizeHandler(ui.PointerEvent{Kind: ui.PointerMove})
	resizeHandler(ui.PointerEvent{Kind: ui.PointerRelease})
	h.wait(t, "resized", func() bool {
		h.pump()
		r := h.ctrl.Snapshot().Region.Selection.Rect
		return r.Width == before.Width-10 && r.Height == before.Height-10
	})
	locked := h.ctrl.Snapshot().Region.Selection.Rect
	h.wait(t, "resized render", func() bool {
		s := h.win.lastSize()
		return s[0] == h.ctrl.Snapshot().Region.Layout.Window.Width && s[1] == h.ctrl.Snapshot().Region.Layout.Window.Height
	})

	if err := h.ctrl.Start(controller.Source{Kind: controller.SourceRegion}); err != nil {
		t.Fatal(err)
	}
	h.wait(t, "header input region", func() bool {
		_, _, inputs, _, _ := h.win.snapshot()
		n := len(inputs)
		return n > 0 && len(inputs[n-1]) == 1 && inputs[n-1][0] == (mygo.Rectangle{
			X:      h.ctrl.Snapshot().Region.Layout.Header.X,
			Y:      h.ctrl.Snapshot().Region.Layout.Header.Y,
			Width:  h.ctrl.Snapshot().Region.Layout.Header.Width,
			Height: h.ctrl.Snapshot().Region.Layout.Header.Height,
		})
	})
	cmd := <-h.cmds
	h.ctrl.MarkRecording(cmd.Request.Gen, "out.mp4")
	h.wait(t, "recording rendered", func() bool {
		return h.mgr.model.state.Get().Phase == controller.PhaseRecording
	})
	pos, sizes, _, _, _ = h.win.snapshot()
	if _, ok := h.mgr.model.state.Get().Layout.Handles[region.HandleSE]; !ok {
		t.Fatal("layout missing handles")
	}
	if got := h.mgr.model.state.Get(); got.Layout.Capture != (region.Rect{
		X:     h.ctrl.Snapshot().Region.Selection.Display.Bounds.X + locked.X,
		Y:     h.ctrl.Snapshot().Region.Selection.Display.Bounds.Y + locked.Y,
		Width: locked.Width, Height: locked.Height,
	}) {
		t.Fatalf("layout capture = %+v", got.Layout.Capture)
	}
	h.curX, h.curY = 900, 700
	handler = h.mgr.model.pointer(region.HandleNone)
	handler(ui.PointerEvent{Kind: ui.PointerPress})
	h.curX, h.curY = 950, 750
	handler(ui.PointerEvent{Kind: ui.PointerMove})
	handler(ui.PointerEvent{Kind: ui.PointerRelease})
	if err := h.ctrl.MoveRegion(10, 10); err != nil {
		if err != controller.ErrRegionLocked {
			t.Fatalf("move error = %v", err)
		}
	} else {
		t.Fatal("move during recording succeeded")
	}
	if err := h.ctrl.ResizeRegion(region.HandleSE, 10, 10); err != controller.ErrRegionLocked {
		t.Fatalf("resize during recording = %v", err)
	}
	h.pump()
	pos2, sizes2, _, _, _ := h.win.snapshot()
	if pos2 != pos || sizes2 != sizes {
		t.Fatalf("recording changed geometry: pos %d->%d sizes %d->%d", pos, pos2, sizes, sizes2)
	}
	if got := h.ctrl.Snapshot().Region.Selection.Rect; got != locked {
		t.Fatalf("locked region changed to %+v", got)
	}
	h.mgr.requestClose()
	if got := h.ctrl.Snapshot().Phase; got != controller.PhaseFinalizing {
		t.Fatalf("close during recording phase = %s", got)
	}
	if cmd := <-h.cmds; cmd.Kind != controller.CommandStop {
		t.Fatalf("close command = %+v", cmd)
	}
	h.ctrl.Finish(1, "out.mp4", controller.ErrorNone, "")
	h.wait(t, "window destroyed", func() bool {
		_, _, _, _, destroyed := h.win.snapshot()
		return destroyed && !h.ctrl.Snapshot().Region.Open
	})
}

func TestRegionFrameUpdatesViewBeforeResizing(t *testing.T) {
	h := newHarness(t)
	var mismatch string
	h.win.onBounds = func(x, y, width, height int) {
		got := h.mgr.model.state.Peek().Layout.Window
		if got != (region.Rect{X: x, Y: y, Width: width, Height: height}) {
			mismatch = fmt.Sprintf("bounds %+v, view layout %+v", region.Rect{X: x, Y: y, Width: width, Height: height}, got)
		}
	}
	h.pump()
	if err := h.ctrl.OpenRegion(1); err != nil {
		t.Fatal(err)
	}
	h.wait(t, "shown", func() bool { _, _, _, shown, _ := h.win.snapshot(); return shown })
	if err := h.ctrl.ResizeRegion(region.HandleSE, 120, 80); err != nil {
		t.Fatal(err)
	}
	h.wait(t, "resized", func() bool {
		_, sizes, _, _, _ := h.win.snapshot()
		return sizes == 2
	})
	if mismatch != "" {
		t.Fatalf("window resized before view updated: %s", mismatch)
	}
}

func TestRegionFrameCloseWhenIdle(t *testing.T) {
	h := newHarness(t)
	h.pump()
	if err := h.ctrl.OpenRegion(1); err != nil {
		t.Fatal(err)
	}
	h.wait(t, "shown", func() bool { _, _, _, shown, _ := h.win.snapshot(); return shown })
	h.mgr.requestClose()
	h.wait(t, "closed", func() bool {
		_, _, _, _, destroyed := h.win.snapshot()
		return destroyed && !h.ctrl.Snapshot().Region.Open
	})
}

func (w *fakeWindow) lastSize() [2]int {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.sizes) == 0 {
		return [2]int{}
	}
	return w.sizes[len(w.sizes)-1]
}

func TestRegionFrameHeaderDragAndHandleResize(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	h := newHarness(t)
	h.pump()
	if err := h.ctrl.OpenRegion(1); err != nil {
		t.Fatal(err)
	}
	h.wait(t, "shown", func() bool { _, _, _, shown, _ := h.win.snapshot(); return shown })
	layout := h.ctrl.Snapshot().Region.Layout
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			h.content()
		})
	}
	tt := ui.NewTester(view, float32(layout.Window.Width), float32(layout.Window.Height))
	tt.Frame()

	before := h.ctrl.Snapshot().Region.Selection.Rect
	headerPoint := ui.Point{X: float32(layout.Header.X + layout.Header.Width*3/5), Y: float32(layout.Header.Y + layout.Header.Height/2)}
	h.curX, h.curY = 500, 400
	tt.PressButton(headerPoint, 0, 1)
	h.curX, h.curY = 510, 405
	tt.MoveTo(ui.Point{X: headerPoint.X + 10, Y: headerPoint.Y + 5})
	h.wait(t, "header moved region", func() bool {
		r := h.ctrl.Snapshot().Region.Selection.Rect
		return r.X == before.X+10 && r.Y == before.Y+5
	})
	h.pump()
	tt.Frame()
	h.curX, h.curY = 520, 410
	tt.MoveTo(ui.Point{X: headerPoint.X + 20, Y: headerPoint.Y + 10})
	h.wait(t, "header moved region again", func() bool {
		r := h.ctrl.Snapshot().Region.Selection.Rect
		return r.X == before.X+20 && r.Y == before.Y+10
	})
	h.pump()
	tt.Frame()
	tt.ReleaseButton(ui.Point{X: headerPoint.X + 20, Y: headerPoint.Y + 10}, 0)

	layout = h.ctrl.Snapshot().Region.Layout
	handle := layout.Handles[region.HandleSE]
	handlePoint := ui.Point{X: float32(handle.X + handle.Width/2), Y: float32(handle.Y + handle.Height/2)}
	before = h.ctrl.Snapshot().Region.Selection.Rect
	h.curX = layout.Window.X + int(handlePoint.X)
	h.curY = layout.Window.Y + int(handlePoint.Y)
	tt.PressButton(handlePoint, 0, 1)
	h.curX, h.curY = before.Right()+6+region.Chrome, before.Bottom()+4+region.Chrome
	tt.MoveTo(ui.Point{X: handlePoint.X + 6, Y: handlePoint.Y + 4})
	h.wait(t, "handle resized region", func() bool {
		r := h.ctrl.Snapshot().Region.Selection.Rect
		return r.Width == before.Width+6 && r.Height == before.Height+4
	})
	h.pump()
	tt.Frame()
	h.curX, h.curY = before.Right()+12+region.Chrome, before.Bottom()+8+region.Chrome
	tt.MoveTo(ui.Point{X: handlePoint.X + 12, Y: handlePoint.Y + 8})
	h.wait(t, "handle resized region again", func() bool {
		r := h.ctrl.Snapshot().Region.Selection.Rect
		return r.Width == before.Width+12 && r.Height == before.Height+8
	})
	h.pump()
	tt.Frame()
	tt.ReleaseButton(ui.Point{X: handlePoint.X + 12, Y: handlePoint.Y + 8}, 0)
	if w := tt.OwnedWrites(); len(w) > 0 {
		t.Fatalf("owned writes: %v", w)
	}
}
