package shell

import (
	"context"
	"sync/atomic"
	"testing"

	"my-tools/internal/components"
	appsettings "my-tools/internal/settings"
	"my-tools/internal/tool"
)

type leaveController struct {
	*fakeController
	req tool.ConfirmRequest
}

func (c *leaveController) LeaveConfirm() tool.ConfirmRequest { return c.req }

func TestOpenLinkDispatchesOnlyAppScheme(t *testing.T) {
	var calls atomic.Int32
	def := tool.Definition{
		ID:      "link",
		Name:    func() string { return "链接工具" },
		Summary: func() string { return "测试深链" },
		Open:    func(tool.Env) (tool.Controller, error) { return &fakeController{}, nil },
		Links: []tool.LinkHandler{{
			Match:  func(raw string) bool { return raw == "mytools://tool/link" },
			Handle: func(string, tool.Host) { calls.Add(1) },
		}},
	}
	s, _ := openShellTester(t, def)
	s.OpenLink("https://example.test/")
	s.OpenLink("mytools://tool/other")
	if calls.Load() != 0 {
		t.Fatalf("unexpected dispatch: %d", calls.Load())
	}
	s.OpenLink("mytools://tool/link")
	if calls.Load() != 1 {
		t.Fatalf("dispatch = %d", calls.Load())
	}
}

func TestDisabledToolLinkIgnoredAtStartup(t *testing.T) {
	prefs := appsettings.DefaultPreferences()
	prefs.DisabledTools = []string{"link"}
	ctrl := appsettings.NewController(appsettings.NewStore(""), prefs)
	var calls atomic.Int32
	def := tool.Definition{
		ID:      "link",
		Name:    func() string { return "链接工具" },
		Summary: func() string { return "测试深链" },
		Open:    func(tool.Env) (tool.Controller, error) { return &fakeController{}, nil },
		Links: []tool.LinkHandler{{
			Match:  func(string) bool { return true },
			Handle: func(string, tool.Host) { calls.Add(1) },
		}},
	}
	reg, err := tool.NewRegistry(def)
	if err != nil {
		t.Fatal(err)
	}
	s := New(reg, tool.Env{Ctx: context.Background()}, ctrl, nil)
	s.OpenLink("mytools://tool/link")
	if calls.Load() != 0 {
		t.Fatalf("disabled tool handled link: %d", calls.Load())
	}
}

func TestHostOpenToolUsesToolLeaveConfirm(t *testing.T) {
	var a *leaveController
	aDef := tool.Definition{
		ID:      "a",
		Name:    func() string { return "工具 A" },
		Summary: func() string { return "有未保存修改" },
		Open: func(tool.Env) (tool.Controller, error) {
			a = &leaveController{fakeController: &fakeController{name: "A"}, req: tool.ConfirmRequest{
				Title: "自定义离开", Message: "A 有修改",
			}}
			return a, nil
		},
		ContentView: fakeViewBuilder("A 页面", nil),
	}
	bDef := tool.Definition{
		ID:          "b",
		Name:        func() string { return "工具 B" },
		Summary:     func() string { return "目标工具" },
		Open:        func(tool.Env) (tool.Controller, error) { return &fakeController{name: "B"}, nil },
		ContentView: fakeViewBuilder("B 页面", nil),
	}
	s, tt := openShellTester(t, aDef, bDef)
	s.host.OpenTool("a", nil)
	tt.Frame()
	if s.router.Path() != "/tools/a" {
		t.Fatalf("path = %q", s.router.Path())
	}
	a.dirty.Store(true)
	var applied atomic.Int32
	s.host.OpenTool("b", func(tool.Controller) { applied.Add(1) })
	tt.Frame()
	waitUI(t, tt, "leave prompt", func() bool { return tt.HasText("自定义离开") })
	if s.router.Path() != "/tools/a" {
		t.Fatalf("left before confirm: %q", s.router.Path())
	}
	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "tool b", func() bool { return s.router.Path() == "/tools/b" && applied.Load() == 1 })
}

func TestHostOpenToolQueuesLatestWhileConfirmOpen(t *testing.T) {
	def := tool.Definition{
		ID:          "b",
		Name:        func() string { return "工具 B" },
		Summary:     func() string { return "目标工具" },
		Open:        func(tool.Env) (tool.Controller, error) { return &fakeController{name: "B"}, nil },
		ContentView: fakeViewBuilder("B 页面", nil),
	}
	s, tt := openShellTester(t, def)
	s.showConfirm(components.ConfirmRequest{Title: "已有确认"}, nil)
	tt.Frame()
	var first, second atomic.Int32
	s.host.OpenTool("b", func(tool.Controller) { first.Add(1) })
	s.host.OpenTool("b", func(tool.Controller) { second.Add(1) })
	tt.Frame()
	if s.router.Path() == "/tools/b" {
		t.Fatal("opened while confirm was open")
	}
	s.confirmOpen.Set(false)
	tt.Frame()
	waitUI(t, tt, "queued open", func() bool {
		return s.router.Path() == "/tools/b" && second.Load() == 1
	})
	if first.Load() != 0 {
		t.Fatalf("stale queued action ran: %d", first.Load())
	}
}
