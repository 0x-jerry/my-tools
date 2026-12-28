package shell

import (
	"testing"

	"github.com/egoist/mygo"
	"my-tools/internal/tool"
)

type fakeMainWindow struct {
	visible   bool
	minimized bool
	focused   bool
	destroyed bool
	restored  int
	onClose   func(*mygo.CloseEvent)
	onClosed  func()
}

func (w *fakeMainWindow) Show()             { w.visible = true }
func (w *fakeMainWindow) Hide()             { w.visible = false }
func (w *fakeMainWindow) Focus()            { w.focused = true }
func (w *fakeMainWindow) IsMinimized() bool { return w.minimized }
func (w *fakeMainWindow) Restore()          { w.minimized = false; w.restored++ }
func (w *fakeMainWindow) Destroy() {
	w.destroyed = true
	w.visible = false
	if w.onClosed != nil {
		w.onClosed()
	}
}
func (w *fakeMainWindow) OnClose(fn func(*mygo.CloseEvent)) func() {
	w.onClose = fn
	return func() {}
}
func (w *fakeMainWindow) OnClosed(fn func()) func() {
	w.onClosed = fn
	return func() {}
}

func TestCloseToTrayDestroysWindowAndReleasesCleanTool(t *testing.T) {
	var ctrl *fakeController
	def := tool.Definition{
		ID:      "clean",
		Name:    func() string { return "干净工具" },
		Summary: func() string { return "干净工具说明" },
		Open: func(tool.Env) (tool.Controller, error) {
			ctrl = &fakeController{name: "干净"}
			return ctrl, nil
		},
		ContentView: fakeViewBuilder("干净页面", nil),
	}
	s, tt := openShellTester(t, def)
	s.window.postMain = func(fn func()) { fn() }
	first := &fakeMainWindow{}
	s.attachMainWindow(first)
	s.tray.icon = new(mygo.Tray)
	if err := tt.Click("打开"); err != nil {
		t.Fatal(err)
	}
	if ctrl == nil {
		t.Fatal("tool did not open")
	}

	ev := &mygo.CloseEvent{}
	s.OnWindowClose(ev)
	if !ev.DefaultPrevented() {
		t.Fatal("close was not prevented")
	}
	if !first.destroyed || s.window.current != nil {
		t.Fatal("close-to-tray did not destroy the main window")
	}
	if ctrl.closed.Load() != 1 {
		t.Fatalf("clean tool was not closed: %d", ctrl.closed.Load())
	}
	if _, ok := s.core.registry.Loaded("clean"); ok {
		t.Fatal("clean tool stayed loaded after window destroy")
	}

	second := &fakeMainWindow{minimized: true}
	s.window.factory = func() mainWindow { return second }
	s.showMain()
	if s.window.current != second || !second.visible || !second.focused || second.restored != 1 {
		t.Fatalf("show did not rebuild window: %+v", second)
	}
}

func TestCloseToTrayKeepsDirtyTool(t *testing.T) {
	var ctrl *fakeController
	def := tool.Definition{
		ID:      "dirty",
		Name:    func() string { return "脏工具" },
		Summary: func() string { return "脏工具说明" },
		Open: func(tool.Env) (tool.Controller, error) {
			ctrl = &fakeController{name: "脏"}
			ctrl.dirty.Store(true)
			return ctrl, nil
		},
		ContentView: fakeViewBuilder("脏页面", nil),
	}
	s, tt := openShellTester(t, def)
	s.window.postMain = func(fn func()) { fn() }
	s.attachMainWindow(&fakeMainWindow{})
	s.tray.icon = new(mygo.Tray)
	if err := tt.Click("打开"); err != nil {
		t.Fatal(err)
	}
	s.OnWindowClose(&mygo.CloseEvent{})
	if ctrl.closed.Load() != 0 {
		t.Fatal("dirty tool was closed")
	}
	if _, ok := s.core.registry.Loaded("dirty"); !ok {
		t.Fatal("dirty tool was unloaded")
	}
}
