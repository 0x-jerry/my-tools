package tool

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
)

type fakeController struct {
	dirty  bool
	closed atomic.Int32
}

func (f *fakeController) Dirty() bool { return f.dirty }
func (f *fakeController) Close() error {
	f.closed.Add(1)
	return nil
}

func TestNewRegistryValidation(t *testing.T) {
	okOpen := func(Env) (Controller, error) { return &fakeController{}, nil }
	cases := []struct {
		name string
		def  Definition
	}{
		{"bad id", Definition{ID: "Bad_ID", Name: func() string { return "x" }, Summary: func() string { return "s" }, Open: okOpen}},
		{"nil name", Definition{ID: "ok", Summary: func() string { return "s" }, Open: okOpen}},
		{"empty name", Definition{ID: "ok", Name: func() string { return "" }, Summary: func() string { return "s" }, Open: okOpen}},
		{"nil summary", Definition{ID: "ok", Name: func() string { return "x" }, Open: okOpen}},
		{"empty summary", Definition{ID: "ok", Name: func() string { return "x" }, Summary: func() string { return "" }, Open: okOpen}},
		{"nil open", Definition{ID: "ok", Name: func() string { return "x" }, Summary: func() string { return "s" }}},
	}
	for _, tc := range cases {
		if _, err := NewRegistry(tc.def); err == nil {
			t.Errorf("%s: expected error", tc.name)
		}
	}
	def := Definition{ID: "ok", Name: func() string { return "x" }, Summary: func() string { return "s" }, Open: okOpen}
	if _, err := NewRegistry(def, def); err == nil {
		t.Fatal("duplicate accepted")
	}
}

func TestRegistryListLookupDoNotLoad(t *testing.T) {
	var opens atomic.Int32
	defs := []Definition{
		{ID: "a", Name: func() string { return "A" }, Summary: func() string { return "first" }, Open: func(Env) (Controller, error) {
			opens.Add(1)
			return &fakeController{}, nil
		}},
		{ID: "b", Name: func() string { return "B" }, Summary: func() string { return "second" }, Open: func(Env) (Controller, error) {
			opens.Add(1)
			return &fakeController{}, nil
		}},
	}
	r, err := NewRegistry(defs...)
	if err != nil {
		t.Fatal(err)
	}
	list := r.List()
	if len(list) != 2 || list[0].ID != "a" || list[1].ID != "b" {
		t.Fatalf("list = %#v", list)
	}
	list[0].Name = func() string { return "changed" }
	if r.List()[0].Name() != "A" {
		t.Fatal("List did not return a copy")
	}
	if _, ok := r.Lookup("b"); !ok {
		t.Fatal("Lookup b failed")
	}
	if opens.Load() != 0 {
		t.Fatalf("metadata calls opened %d tools", opens.Load())
	}
}

func TestRegistryLoadCachesSuccessAndRetriesFailure(t *testing.T) {
	var opens atomic.Int32
	fail := true
	def := Definition{
		ID: "tool", Name: func() string { return "Tool" }, Summary: func() string { return "sum" },
		Open: func(env Env) (Controller, error) {
			n := opens.Add(1)
			if env.Ctx == nil {
				t.Error("Env.Ctx not set")
			}
			if fail {
				return nil, errors.New("boom")
			}
			return &fakeController{dirty: n > 0}, nil
		},
	}
	r, err := NewRegistry(def)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := r.Load(ctx, "tool", Env{}); err == nil {
		t.Fatal("expected first failure")
	}
	if _, err := r.Load(ctx, "tool", Env{}); err == nil {
		t.Fatal("expected second failure")
	}
	if opens.Load() != 2 {
		t.Fatalf("opens after failures = %d", opens.Load())
	}
	fail = false
	c1, err := r.Load(ctx, "tool", Env{})
	if err != nil {
		t.Fatal(err)
	}
	c2, err := r.Load(ctx, "tool", Env{})
	if err != nil {
		t.Fatal(err)
	}
	if c1 != c2 {
		t.Fatal("successful controller was not cached")
	}
	if opens.Load() != 3 {
		t.Fatalf("opens after success = %d", opens.Load())
	}
	if _, err := r.Load(ctx, "missing", Env{}); err == nil {
		t.Fatal("unknown tool opened")
	}
}

func TestRegistryConcurrentLoadRunsOnce(t *testing.T) {
	var opens atomic.Int32
	release := make(chan struct{})
	entered := make(chan struct{}, 1)
	def := Definition{
		ID: "slow", Name: func() string { return "Slow" }, Summary: func() string { return "sum" },
		Open: func(Env) (Controller, error) {
			opens.Add(1)
			entered <- struct{}{}
			<-release
			return &fakeController{}, nil
		},
	}
	r, err := NewRegistry(def)
	if err != nil {
		t.Fatal(err)
	}
	const n = 8
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for range n {
		wg.Go(func() {
			if _, err := r.Load(context.Background(), "slow", Env{}); err != nil {
				errs <- err
			}
		})
	}
	<-entered
	close(release)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	if opens.Load() != 1 {
		t.Fatalf("factory ran %d times", opens.Load())
	}
}

func TestRegistryEnabledUnloadAndCloseOnce(t *testing.T) {
	var opens atomic.Int32
	var last *fakeController
	def := Definition{
		ID: "tool", Name: func() string { return "Tool" }, Summary: func() string { return "sum" },
		Open: func(Env) (Controller, error) {
			opens.Add(1)
			last = &fakeController{}
			return last, nil
		},
	}
	r, err := NewRegistry(def)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := r.SetEnabled("tool", false); err != nil {
		t.Fatal(err)
	}
	if len(r.Enabled()) != 0 {
		t.Fatal("disabled tool still listed as enabled")
	}
	if _, err := r.Load(ctx, "tool", Env{}); !errors.Is(err, ErrDisabled) {
		t.Fatalf("load disabled err = %v", err)
	}
	if err := r.SetEnabled("tool", true); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Load(ctx, "tool", Env{}); err != nil {
		t.Fatal(err)
	}
	if err := r.Unload("tool"); err != nil {
		t.Fatal(err)
	}
	if last.closed.Load() != 1 {
		t.Fatalf("closed = %d", last.closed.Load())
	}
	if err := r.Unload("tool"); err != nil {
		t.Fatal(err)
	}
	if last.closed.Load() != 1 {
		t.Fatal("unload closed twice")
	}
	if _, err := r.Load(ctx, "tool", Env{}); err != nil {
		t.Fatal(err)
	}
	if opens.Load() != 2 {
		t.Fatalf("opens = %d", opens.Load())
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if last.closed.Load() != 1 {
		t.Fatalf("new controller closed = %d", last.closed.Load())
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRegistryDispatchLinkRoutesByID(t *testing.T) {
	var aCalls, bCalls atomic.Int32
	var got url.Values
	mk := func(id string, calls *atomic.Int32, handle func(LinkRequest)) Definition {
		return Definition{
			ID: id, Name: func() string { return id }, Summary: func() string { return "sum" },
			Open: func(Env) (Controller, error) { return &fakeController{}, nil },
			DeepLink: func(req LinkRequest, _ Host) {
				calls.Add(1)
				if handle != nil {
					handle(req)
				}
			},
		}
	}
	r, err := NewRegistry(
		mk("a", &aCalls, func(req LinkRequest) { got = req.Query }),
		mk("b", &bCalls, nil),
		Definition{
			ID: "none", Name: func() string { return "None" }, Summary: func() string { return "sum" },
			Open: func(Env) (Controller, error) { return &fakeController{}, nil },
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	req := LinkRequest{Query: url.Values{"action": {"add"}, "word": {"apple"}}}
	if !r.DispatchLink("a", req, nil) || aCalls.Load() != 1 || got.Get("action") != "add" || got.Get("word") != "apple" {
		t.Fatalf("a dispatch = %d, query = %v", aCalls.Load(), got)
	}
	if !r.DispatchLink("b", req, nil) || bCalls.Load() != 1 || aCalls.Load() != 1 {
		t.Fatalf("b dispatch = %d, a calls = %d", bCalls.Load(), aCalls.Load())
	}
	if r.DispatchLink("missing", req, nil) || r.DispatchLink("none", req, nil) {
		t.Fatal("unknown or handlerless tool accepted link")
	}
	if err := r.SetEnabled("a", false); err != nil {
		t.Fatal(err)
	}
	if r.DispatchLink("a", req, nil) || aCalls.Load() != 1 {
		t.Fatal("disabled tool handled link")
	}
}

func TestRegistryNativeLinkDispatch(t *testing.T) {
	def := Definition{
		ID: "native", Name: func() string { return "Native" }, Summary: func() string { return "sum" },
		Open: func(Env) (Controller, error) { return &fakeController{}, nil },
		NativeLink: func(data json.RawMessage) (string, error) {
			return "mytools://tool/native?" + string(data), nil
		},
	}
	r, err := NewRegistry(def)
	if err != nil {
		t.Fatal(err)
	}
	link, err := r.NativeLink("native", []byte(`{"action":"add"}`))
	if err != nil || link != "mytools://tool/native?{\"action\":\"add\"}" {
		t.Fatalf("link=%q err=%v", link, err)
	}
	if _, err := r.NativeLink("missing", nil); err == nil {
		t.Fatal("unknown tool accepted")
	}
}

func TestRegistryToolbarActionsFollowEnabledTools(t *testing.T) {
	var got ActionRequest
	def := Definition{
		ID: "demo", Name: func() string { return "Demo" }, Summary: func() string { return "demo" },
		Open: func(Env) (Controller, error) { return &fakeController{}, nil },
		ToolbarActions: func(Controller) []ToolbarAction {
			return []ToolbarAction{{
				ID: "run", Name: func() string { return "Run" }, Description: func() string { return "Run it" },
				Run: func(req ActionRequest, _ Host) error { got = req; return nil },
			}}
		},
	}
	r, err := NewRegistry(def)
	if err != nil {
		t.Fatal(err)
	}
	actions := r.Actions()
	if len(actions) != 1 || actions[0].ID != "tool/demo/run" || actions[0].Name() != "Run" || actions[0].Description() != "Run it" {
		t.Fatalf("actions = %+v", actions)
	}
	req := ActionRequest{Selection: "x", Config: json.RawMessage(`{"k":1}`)}
	if err := r.InvokeAction("tool/demo/run", req, nil); err != nil || string(got.Config) != `{"k":1}` || got.Selection != "x" {
		t.Fatalf("invoke err=%v req=%+v", err, got)
	}
	if err := r.SetEnabled("demo", false); err != nil {
		t.Fatal(err)
	}
	if len(r.Actions()) != 0 {
		t.Fatal("disabled action listed")
	}
	if err := r.InvokeAction("tool/demo/run", req, nil); !errors.Is(err, ErrActionUnavailable) {
		t.Fatalf("disabled invoke = %v", err)
	}
}

func TestRegistrySkipsInvalidAndDuplicateToolbarActions(t *testing.T) {
	def := Definition{
		ID: "demo", Name: func() string { return "Demo" }, Summary: func() string { return "demo" },
		Open: func(Env) (Controller, error) { return &fakeController{}, nil },
		ToolbarActions: func(Controller) []ToolbarAction {
			return []ToolbarAction{
				{ID: "Bad", Name: func() string { return "x" }, Run: func(ActionRequest, Host) error { return nil }},
				{ID: "missing-run", Name: func() string { return "x" }},
				{ID: "same", Name: func() string { return "a" }, Run: func(ActionRequest, Host) error { return nil }},
				{ID: "same", Name: func() string { return "b" }, Run: func(ActionRequest, Host) error { return nil }},
			}
		},
	}
	r, err := NewRegistry(def)
	if err != nil {
		t.Fatal(err)
	}
	actions := r.Actions()
	if len(actions) != 1 || actions[0].ID != "tool/demo/same" || actions[0].Name() != "a" {
		t.Fatalf("actions = %+v", actions)
	}
	if err := r.InvokeAction("tool/demo/Bad", ActionRequest{}, nil); !errors.Is(err, ErrActionUnavailable) {
		t.Fatalf("invalid action invoke = %v", err)
	}
}
