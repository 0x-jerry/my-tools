package tool

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
)

func TestRegistryDynamicToolbarActionsRequireLoadedEnabledController(t *testing.T) {
	var opens atomic.Int32
	var got ActionRequest
	ctl := &fakeController{}
	def := Definition{
		ID: "dyn", Name: func() string { return "Dyn" }, Summary: func() string { return "dyn" },
		Open: func(Env) (Controller, error) {
			opens.Add(1)
			return ctl, nil
		},
		ToolbarActions: func(c Controller) []ToolbarAction {
			if c == nil {
				return nil
			}
			if c != ctl {
				t.Errorf("unexpected controller")
			}
			return []ToolbarAction{{
				ID: "agent-one", Name: func() string { return "One" }, Description: func() string { return "First" },
				Run: func(req ActionRequest, _ Host) error { got = req; return nil },
			}}
		},
	}
	r, err := NewRegistry(def)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Actions()) != 0 {
		t.Fatal("unloaded tool contributed dynamic actions")
	}
	if err := r.InvokeAction("tool/dyn/agent-one", ActionRequest{Selection: "x"}, nil); !errors.Is(err, ErrActionUnavailable) {
		t.Fatalf("unloaded invoke = %v", err)
	}
	if opens.Load() != 0 {
		t.Fatalf("listing/invoking opened tool %d times", opens.Load())
	}
	if _, err := r.Load(context.Background(), "dyn", Env{}); err != nil {
		t.Fatal(err)
	}
	actions := r.Actions()
	if len(actions) != 1 || actions[0].ID != "tool/dyn/agent-one" || actions[0].Name() != "One" || actions[0].Description() != "First" {
		t.Fatalf("actions = %+v", actions)
	}
	if err := r.InvokeAction("tool/dyn/agent-one", ActionRequest{Selection: "hello"}, nil); err != nil || got.Selection != "hello" {
		t.Fatalf("invoke err=%v got=%+v", err, got)
	}
	if err := r.SetEnabled("dyn", false); err != nil {
		t.Fatal(err)
	}
	if len(r.Actions()) != 0 {
		t.Fatal("disabled tool contributed dynamic actions")
	}
	if err := r.InvokeAction("tool/dyn/agent-one", ActionRequest{}, nil); !errors.Is(err, ErrActionUnavailable) {
		t.Fatalf("disabled invoke = %v", err)
	}
}

func TestRegistryToolbarActionsValidateAndDedupe(t *testing.T) {
	ctl := &fakeController{}
	def := Definition{
		ID: "dyn", Name: func() string { return "Dyn" }, Summary: func() string { return "dyn" },
		Open: func(Env) (Controller, error) { return ctl, nil },
		ToolbarActions: func(Controller) []ToolbarAction {
			return []ToolbarAction{
				{ID: "Bad", Name: func() string { return "bad" }, Run: func(ActionRequest, Host) error { return nil }},
				{ID: "same", Name: func() string { return "First" }, Run: func(ActionRequest, Host) error { return nil }},
				{ID: "same", Name: func() string { return "Second" }, Run: func(ActionRequest, Host) error { return nil }},
				{ID: "good", Name: func() string { return "Good" }, Run: func(ActionRequest, Host) error { return nil }},
			}
		},
	}
	r, err := NewRegistry(def)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Load(context.Background(), "dyn", Env{}); err != nil {
		t.Fatal(err)
	}
	actions := r.Actions()
	if len(actions) != 2 {
		t.Fatalf("actions = %+v", actions)
	}
	if actions[0].ID != "tool/dyn/same" || actions[0].Name() != "First" {
		t.Fatalf("duplicate action = %+v", actions[0])
	}
	if actions[1].ID != "tool/dyn/good" || actions[1].Name() != "Good" {
		t.Fatalf("action = %+v", actions[1])
	}
}
