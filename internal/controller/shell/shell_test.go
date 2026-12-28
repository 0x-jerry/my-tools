package shell

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
)

type fakeController struct {
	dirty  atomic.Bool
	name   string
	closed atomic.Int32
}

func (c *fakeController) Dirty() bool { return c.dirty.Load() }

func (c *fakeController) Close() error {
	c.closed.Add(1)
	return nil
}

func fakeViewBuilder(text string, state func(*fakeController)) func(tool.Controller, tool.Host) (func(), bool) {
	return func(ctrl tool.Controller, _ tool.Host) (func(), bool) {
		c, ok := ctrl.(*fakeController)
		if !ok {
			return nil, false
		}
		if state != nil {
			state(c)
		}
		return func() {
			components.Card(func() {
				components.Text(text, components.TextBody)
				components.Text("名称："+c.name, components.TextMuted)
			})
		}, true
	}
}

func openShellTester(t *testing.T, defs ...tool.Definition) (*Shell, *ui.Tester) {
	t.Helper()
	reg, err := tool.NewRegistry(defs...)
	if err != nil {
		t.Fatal(err)
	}
	s := New(reg, tool.Env{Ctx: context.Background()}, nil, nil)
	s.core.router.Transition = ui.PageNone
	tt := ui.NewTester(s.View(), 1000, 700)
	return s, tt
}

func waitUI(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for range 10000 {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
}

func TestHomeSidebarAndLazyOpen(t *testing.T) {
	var opens atomic.Int32
	var opened *fakeController
	def := tool.Definition{
		ID:      "fake",
		Name:    func() string { return "假工具" },
		Summary: func() string { return "假工具说明" },
		Open: func(tool.Env) (tool.Controller, error) {
			opens.Add(1)
			opened = &fakeController{name: "假"}
			return opened, nil
		},
		ContentView: fakeViewBuilder("假工具页面", nil),
	}
	s, tt := openShellTester(t, def)

	if !tt.HasText("选择下面的工具开始使用。") || !tt.HasText("假工具说明") {
		t.Fatalf("home missing text: %v", tt.Texts())
	}
	if opens.Load() != 0 {
		t.Fatalf("opened before navigation: %d", opens.Load())
	}
	if err := tt.Click("打开"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("假工具页面") {
		t.Fatalf("tool page missing: %v", tt.Texts())
	}
	if opens.Load() != 1 {
		t.Fatalf("opens = %d", opens.Load())
	}
	first := opened
	if err := tt.Click("首页"); err != nil {
		t.Fatal(err)
	}
	for range 5 {
		tt.Frame()
	}
	if !tt.HasText("选择下面的工具开始使用。") {
		t.Fatalf("did not return home: %v", tt.Texts())
	}
	if opens.Load() != 1 || opened.closed.Load() != 1 {
		t.Fatalf("leaving page did not unload clean tool: opens=%d closed=%d", opens.Load(), opened.closed.Load())
	}
	if _, ok := s.core.registry.Loaded("fake"); ok {
		t.Fatal("registry cached clean tool after leaving page")
	}
	if err := tt.Click("假工具"); err != nil {
		t.Fatal(err)
	}
	if opens.Load() != 2 {
		t.Fatalf("re-entering tool did not reopen controller: %d", opens.Load())
	}
	got, ok := s.core.registry.Loaded("fake")
	if !ok || got == first {
		t.Fatal("registry did not open a fresh controller")
	}
}

func TestToolOpenFailureRetries(t *testing.T) {
	var calls atomic.Int32
	def := tool.Definition{
		ID:      "flaky",
		Name:    func() string { return "不稳定工具" },
		Summary: func() string { return "首次打开失败" },
		Open: func(tool.Env) (tool.Controller, error) {
			if calls.Add(1) == 1 {
				return nil, errors.New("数据库不可用")
			}
			return &fakeController{name: "重试成功"}, nil
		},
		ContentView: fakeViewBuilder("不稳定工具页面", nil),
	}
	_, tt := openShellTester(t, def)
	if err := tt.Click("打开"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("打开失败：数据库不可用") {
		t.Fatalf("error page missing: %v", tt.Texts())
	}
	if err := tt.Click("重试"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("不稳定工具页面") {
		t.Fatalf("retry did not open tool: %v", tt.Texts())
	}
	if calls.Load() != 2 {
		t.Fatalf("calls = %d", calls.Load())
	}
}

func TestUnknownRoutesAndNoView(t *testing.T) {
	def := tool.Definition{
		ID:      "noview",
		Name:    func() string { return "无界面工具" },
		Summary: func() string { return "尚未实现页面" },
		Open: func(tool.Env) (tool.Controller, error) {
			t.Error("no-view tool should not open")
			return nil, nil
		},
	}
	s, tt := openShellTester(t, def)
	s.core.router.Push("/does-not-exist")
	tt.Frame()
	if !tt.HasText("页面不存在") || !tt.HasText("没有找到这个页面。") {
		t.Fatalf("not found page missing: %v", tt.Texts())
	}
	if err := tt.Click("回首页"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("选择下面的工具开始使用。") {
		t.Fatalf("did not return home: %v", tt.Texts())
	}
	if err := tt.Click("打开"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("工具没有界面") {
		t.Fatalf("no-view page missing: %v", tt.Texts())
	}
	s.core.router.Push("/tools/unknown")
	tt.Frame()
	if !tt.HasText("工具不存在") {
		t.Fatalf("unknown tool page missing: %v", tt.Texts())
	}
}

func TestDirtyNavigationAndWindowClose(t *testing.T) {
	var ctrl *fakeController
	def := tool.Definition{
		ID:      "dirty",
		Name:    func() string { return "脏工具" },
		Summary: func() string { return "用于测试未保存确认" },
		Open: func(tool.Env) (tool.Controller, error) {
			ctrl = &fakeController{name: "脏"}
			return ctrl, nil
		},
		ContentView: fakeViewBuilder("脏工具页面", nil),
	}
	reg, err := tool.NewRegistry(def)
	if err != nil {
		t.Fatal(err)
	}
	s := New(reg, tool.Env{Ctx: context.Background()}, nil, nil)
	s.core.router.Transition = ui.PageNone
	tt := ui.NewTester(s.View(), 1000, 700)
	if err := tt.Click("打开"); err != nil {
		t.Fatal(err)
	}
	if ctrl == nil {
		t.Fatal("controller not opened")
	}
	ctrl.dirty.Store(true)

	if err := tt.Click("首页"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "left dirty page", func() bool {
		return tt.HasText("选择下面的工具开始使用。") && !tt.HasText("离开工具")
	})
	if !ctrl.Dirty() {
		t.Fatal("leaving cleared the dirty draft")
	}
	if err := tt.Click("脏工具"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "dirty page reopened", func() bool { return tt.HasText("脏工具页面") })

	ev := &mygo.CloseEvent{}
	s.OnWindowClose(ev)
	if !ev.DefaultPrevented() {
		t.Fatal("normal window close was not prevented")
	}
	if tt.HasText("退出应用") {
		t.Fatalf("closing to tray prompted for quit: %v", tt.Texts())
	}
	quitEv := &mygo.CloseEvent{Quitting: true}
	s.OnWindowClose(quitEv)
	if quitEv.DefaultPrevented() {
		t.Fatal("quit window close was prevented")
	}

	quits := 0
	s.life.quit = func() { quits++ }
	qev := &mygo.QuitEvent{}
	s.OnBeforeQuit(qev)
	if !qev.DefaultPrevented() {
		t.Fatal("dirty quit was not prevented")
	}
	waitUI(t, tt, "quit prompt", func() bool { return tt.HasText("退出应用") })
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "quit prompt closed", func() bool { return !tt.HasText("退出应用") })
	if quits != 0 {
		t.Fatalf("canceled quit still ran: %d", quits)
	}

	qev2 := &mygo.QuitEvent{}
	s.OnBeforeQuit(qev2)
	if !qev2.DefaultPrevented() {
		t.Fatal("second dirty quit was not prevented")
	}
	waitUI(t, tt, "second quit prompt", func() bool { return tt.HasText("退出应用") })
	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "quit ran", func() bool { return quits == 1 })
	qev3 := &mygo.QuitEvent{}
	s.OnBeforeQuit(qev3)
	if qev3.DefaultPrevented() {
		t.Fatal("approved quit was prevented")
	}

	ctrl.dirty.Store(true)
	if err := tt.Click("首页"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "left again", func() bool {
		return tt.HasText("选择下面的工具开始使用。") && !tt.HasText("离开工具")
	})
}

func TestToolIDFromLocation(t *testing.T) {
	for _, tc := range []struct {
		in string
		id string
		ok bool
	}{
		{"/", "", false},
		{"/tools/", "", false},
		{"/tools/vocab", "vocab", true},
		{"/tools/vocab?tab=1", "vocab", true},
		{"/tools/a%2Db", "a-b", true},
		{"/tools/a/b", "", false},
	} {
		id, ok := toolIDFromLocation(tc.in)
		if id != tc.id || ok != tc.ok {
			t.Errorf("toolIDFromLocation(%q) = (%q,%v), want (%q,%v)", tc.in, id, ok, tc.id, tc.ok)
		}
	}
}

func rectsNear(a, b ui.Rect) bool {
	return absDiff(a.X, b.X) < 0.5 && absDiff(a.Y, b.Y) < 0.5 && absDiff(a.W, b.W) < 0.5 && absDiff(a.H, b.H) < 0.5
}

func absDiff(a, b float32) float32 {
	if a > b {
		return a - b
	}
	return b - a
}

func TestSidebarSliderMovesToActiveItem(t *testing.T) {
	s, tt := openShellTester(t)
	waitUI(t, tt, "slider on home", func() bool {
		slider, ok1 := tt.Find("导航选中背景")
		home, ok2 := tt.Find("首页")
		return ok1 && ok2 && rectsNear(slider, home)
	})
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "settings route", func() bool { return s.core.router.Path() == "/settings" })
	if !tt.Animating() {
		t.Fatal("slider should animate to the new active item")
	}
	tt.Advance(2 * time.Second)
	slider, ok1 := tt.Find("导航选中背景")
	settings, ok2 := tt.Find("设置")
	if !ok1 || !ok2 || !rectsNear(slider, settings) {
		t.Fatalf("slider did not settle on settings: slider=%+v settings=%+v ok=%v/%v", slider, settings, ok1, ok2)
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("slider should settle")
	}
}

func TestSidebarIconAnimatesOnHover(t *testing.T) {
	_, tt := openShellTester(t)
	before, ok := tt.Find("首页")
	if !ok {
		t.Fatal("sidebar item not found")
	}
	if err := tt.Hover("首页"); err != nil {
		t.Fatal(err)
	}
	if !tt.Animating() {
		t.Fatal("hovering the menu item should animate its icon")
	}
	tt.Advance(2 * time.Second)
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("menu icon scale should settle")
	}
	after, _ := tt.Find("首页")
	if before != after {
		t.Fatalf("sidebar item moved: %+v -> %+v", before, after)
	}
	tt.MoveTo(ui.Point{X: 900, Y: 650})
	if tt.Animating() {
		t.Fatal("leaving the menu item should not animate again")
	}
}
