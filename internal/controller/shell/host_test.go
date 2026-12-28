package shell

import (
	"context"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
	"net/url"
	"sync/atomic"
	"testing"
)

type leaveController struct {
	*fakeController
	req tool.ConfirmRequest
}

func (c *leaveController) LeaveConfirm() tool.ConfirmRequest { return c.req }

func TestOpenLinkRoutesByToolID(t *testing.T) {
	var firstCalls, linkCalls atomic.Int32
	var got url.Values
	first := tool.Definition{
		ID:      "first",
		Name:    func() string { return "第一个工具" },
		Summary: func() string { return "测试深链" },
		Open:    func(tool.Env) (tool.Controller, error) { return &fakeController{}, nil },
		DeepLink: func(tool.LinkRequest, tool.Host) {
			firstCalls.Add(1)
		},
	}
	link := tool.Definition{
		ID:      "link",
		Name:    func() string { return "链接工具" },
		Summary: func() string { return "测试深链" },
		Open:    func(tool.Env) (tool.Controller, error) { return &fakeController{}, nil },
		DeepLink: func(req tool.LinkRequest, _ tool.Host) {
			linkCalls.Add(1)
			got = req.Query
		},
	}
	s, _ := openShellTester(t, first, link)
	for _, raw := range []string{
		"https://example.test/",
		"mytools://other/link?action=add",
		"mytools://tool",
		"mytools://tool/",
		"mytools://tool/link/extra?action=add",
		"mytools://tool/link/?action=add",
		"mytools://tool:80/link?action=add",
		"mytools://user@tool/link?action=add",
		"mytools:tool/link?action=add",
		"mytools://tool/link?word=%zz",
		"mytools://tool/link#fragment",
		"mytools://tool/unknown?action=add",
	} {
		s.OpenLink(raw)
	}
	if firstCalls.Load() != 0 || linkCalls.Load() != 0 {
		t.Fatalf("unexpected dispatch: first=%d link=%d", firstCalls.Load(), linkCalls.Load())
	}
	s.OpenLink("MYTOOLS://TOOL/link?action=add&word=apple")
	if firstCalls.Load() != 0 || linkCalls.Load() != 1 {
		t.Fatalf("dispatch: first=%d link=%d", firstCalls.Load(), linkCalls.Load())
	}
	if got.Get("action") != "add" || got.Get("word") != "apple" {
		t.Fatalf("query = %v", got)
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
		DeepLink: func(tool.LinkRequest, tool.Host) {
			calls.Add(1)
		},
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
	s.core.host.OpenTool("a", nil)
	tt.Frame()
	if s.core.router.Path() != "/tools/a" {
		t.Fatalf("path = %q", s.core.router.Path())
	}
	a.dirty.Store(true)
	var applied atomic.Int32
	s.core.host.OpenTool("b", func(tool.Controller) { applied.Add(1) })
	tt.Frame()
	waitUI(t, tt, "leave prompt", func() bool { return tt.HasText("自定义离开") })
	if s.core.router.Path() != "/tools/a" {
		t.Fatalf("left before confirm: %q", s.core.router.Path())
	}
	if err := tt.Click("确定"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "tool b", func() bool { return s.core.router.Path() == "/tools/b" && applied.Load() == 1 })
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
	s.showConfirm(tool.ConfirmRequest{Title: "已有确认"}, nil)
	tt.Frame()
	var first, second atomic.Int32
	s.core.host.OpenTool("b", func(tool.Controller) { first.Add(1) })
	s.core.host.OpenTool("b", func(tool.Controller) { second.Add(1) })
	tt.Frame()
	if s.core.router.Path() == "/tools/b" {
		t.Fatal("opened while confirm was open")
	}
	s.confirm.open.Set(false)
	tt.Frame()
	waitUI(t, tt, "queued open", func() bool {
		return s.core.router.Path() == "/tools/b" && second.Load() == 1
	})
	if first.Load() != 0 {
		t.Fatalf("stale queued action ran: %d", first.Load())
	}
}
