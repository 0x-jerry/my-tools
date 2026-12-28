package shell

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
)

func TestShellStartActivatesOnceAndClosesInReverse(t *testing.T) {
	var mu sync.Mutex
	var events []string
	record := func(v string) {
		mu.Lock()
		events = append(events, v)
		mu.Unlock()
	}
	makeDef := func(id string, fail bool) tool.Definition {
		return tool.Definition{
			ID:      id,
			Name:    func() string { return id },
			Summary: func() string { return id },
			Open: func(tool.Env) (tool.Controller, error) {
				record("open:" + id)
				return &fakeController{}, nil
			},
			Activate: func(tool.Controller, tool.Host) (func(), error) {
				record("activate:" + id)
				if fail {
					return nil, errors.New("boom")
				}
				return func() { record("stop:" + id) }, nil
			},
		}
	}
	reg, err := tool.NewRegistry(makeDef("a", false), makeDef("b", false), makeDef("c", true))
	if err != nil {
		t.Fatal(err)
	}
	s := New(reg, tool.Env{Ctx: context.Background()}, nil, nil)
	s.Start()
	s.Start()
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	want := []string{"open:a", "activate:a", "open:b", "activate:b", "open:c", "activate:c", "stop:b", "stop:a"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestShellStartSkipsDisabledTools(t *testing.T) {
	dir := t.TempDir()
	prefs := appsettings.DefaultPreferences()
	prefs.DisabledTools = []string{"off"}
	store := appsettings.NewStore(dir)
	ctrl := appsettings.NewController(store, prefs)
	var activated bool
	def := tool.Definition{
		ID:      "off",
		Name:    func() string { return "off" },
		Summary: func() string { return "off" },
		Open:    func(tool.Env) (tool.Controller, error) { return &fakeController{}, nil },
		Activate: func(tool.Controller, tool.Host) (func(), error) {
			activated = true
			return nil, nil
		},
	}
	reg, err := tool.NewRegistry(def)
	if err != nil {
		t.Fatal(err)
	}
	s := New(reg, tool.Env{Ctx: context.Background()}, ctrl, nil)
	s.Start()
	_ = s.Close()
	if activated {
		t.Fatal("disabled tool was activated")
	}
	if _, ok := reg.Loaded("off"); ok {
		t.Fatal("disabled tool was loaded")
	}
}

func TestHostOpenLinkReportsHandledLinks(t *testing.T) {
	var calls int
	def := tool.Definition{
		ID:      "target",
		Name:    func() string { return "target" },
		Summary: func() string { return "target" },
		Open:    func(tool.Env) (tool.Controller, error) { return &fakeController{}, nil },
		DeepLink: func(tool.LinkRequest, tool.Host) {
			calls++
		},
	}
	noLink := tool.Definition{
		ID:      "nolink",
		Name:    func() string { return "nolink" },
		Summary: func() string { return "nolink" },
		Open:    func(tool.Env) (tool.Controller, error) { return &fakeController{}, nil },
	}
	prefs := appsettings.DefaultPreferences()
	prefs.DisabledTools = []string{"target-disabled"}
	disabled := tool.Definition{
		ID:      "target-disabled",
		Name:    func() string { return "disabled" },
		Summary: func() string { return "disabled" },
		Open:    func(tool.Env) (tool.Controller, error) { return &fakeController{}, nil },
		DeepLink: func(tool.LinkRequest, tool.Host) {
			calls++
		},
	}
	reg, err := tool.NewRegistry(def, noLink, disabled)
	if err != nil {
		t.Fatal(err)
	}
	ctrl := appsettings.NewController(appsettings.NewStore(t.TempDir()), prefs)
	s := New(reg, tool.Env{Ctx: context.Background()}, ctrl, nil)
	for _, raw := range []string{
		"https://example.test/",
		"mytools://tool/unknown",
		"mytools://tool/target#frag",
		"mytools://tool/target?word=%zz",
		"mytools://user@tool/target",
		"mytools://tool:80/target",
		"mytools://tool/nolink",
		"mytools://tool/target-disabled",
	} {
		if s.core.host.OpenLink(raw) {
			t.Fatalf("OpenLink(%q) reported handled", raw)
		}
	}
	if calls != 0 {
		t.Fatalf("handled calls = %d", calls)
	}
	if !s.core.host.OpenLink("mytools://tool/target?action=add") || calls != 1 {
		t.Fatalf("valid link not handled: calls=%d", calls)
	}
}
