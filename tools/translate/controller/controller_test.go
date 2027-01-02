package controller

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/tools/translate/adapter"
)

type fakeEngine struct {
	mu      sync.Mutex
	text    string
	calls   int
	block   chan struct{}
	started chan struct{}
	closed  bool
}

func (e *fakeEngine) Translate(ctx context.Context, text string) (string, error) {
	e.mu.Lock()
	e.calls++
	block := e.block
	started := e.started
	e.mu.Unlock()
	if started != nil {
		close(started)
	}
	if block != nil {
		<-block
	}
	return "translated:" + text, nil
}
func (e *fakeEngine) Close() error {
	e.mu.Lock()
	e.closed = true
	e.mu.Unlock()
	return nil
}

type fakeAdapter struct {
	mu           sync.Mutex
	installed    bool
	install      func(context.Context, func(adapter.Progress)) error
	installAsset func(context.Context, string, func(adapter.Progress)) error
	engine       *fakeEngine
	newEngine    func() adapter.Engine
	deleted      bool
}

func (a *fakeAdapter) Spec() adapter.Spec {
	return adapter.Spec{ID: "fake", Name: "Fake", Languages: []adapter.Language{{Code: "en", Name: "English"}, {Code: "zh", Name: "中文"}, {Code: "fr", Name: "Français"}}}
}
func (a *fakeAdapter) Supports(from, to string) bool { return from != to && from != "" && to != "" }
func (a *fakeAdapter) Plan(from, to string) (adapter.Plan, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.Supports(from, to) {
		return adapter.Plan{}, adapter.ErrUnsupported
	}
	if a.installed {
		return adapter.Plan{}, nil
	}
	return adapter.Plan{Missing: []adapter.Asset{{ID: "model", Bytes: 10}}, Bytes: 10}, nil
}
func (a *fakeAdapter) Install(ctx context.Context, from, to string, progress func(adapter.Progress)) error {
	if a.install != nil {
		return a.install(ctx, progress)
	}
	progress(adapter.Progress{Downloaded: 5, Total: 10})
	a.mu.Lock()
	a.installed = true
	a.mu.Unlock()
	progress(adapter.Progress{Downloaded: 10, Total: 10})
	return nil
}
func (a *fakeAdapter) InstallAsset(ctx context.Context, id string, progress func(adapter.Progress)) error {
	a.mu.Lock()
	fn := a.installAsset
	a.mu.Unlock()
	if fn != nil {
		return fn(ctx, id, progress)
	}
	return a.Install(ctx, "", "", progress)
}
func (a *fakeAdapter) NewEngine(from, to string) (adapter.Engine, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.installed {
		return nil, adapter.ErrIncomplete
	}
	if a.newEngine != nil {
		return a.newEngine(), nil
	}
	if a.engine == nil {
		a.engine = &fakeEngine{}
	}
	return a.engine, nil
}
func (a *fakeAdapter) DeleteAll() error {
	a.mu.Lock()
	a.deleted = true
	a.installed = false
	a.mu.Unlock()
	return nil
}

type fakeFactory struct{ ad *fakeAdapter }

func (f fakeFactory) Spec() adapter.Spec                   { return f.ad.Spec() }
func (f fakeFactory) Supports(a, b string) bool            { return f.ad.Supports(a, b) }
func (f fakeFactory) Open(string) (adapter.Adapter, error) { return f.ad, nil }

func newTest(t *testing.T) (*Controller, *fakeAdapter) {
	t.Helper()
	ad := &fakeAdapter{}
	reg, err := adapter.NewRegistry(fakeFactory{ad})
	if err != nil {
		t.Fatal(err)
	}
	c, err := New(context.Background(), nil, reg, "data", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c, ad
}

func wait(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatal("condition not met")
}

func TestSettingsAndLanguages(t *testing.T) {
	c, _ := newTest(t)
	st := c.Snapshot()
	if st.Settings.Engine != "fake" || st.Settings.From != "en" || st.Settings.To != "zh" {
		t.Fatalf("defaults: %+v", st.Settings)
	}
	if err := c.SetTo("en"); err != nil {
		t.Fatal(err)
	}
	if st := c.Snapshot(); st.Settings.From != "zh" || st.Settings.To != "en" {
		t.Fatalf("auto swap: %+v", st.Settings)
	}
	if err := c.SetFrom("en"); err != nil {
		t.Fatal(err)
	}
	if st := c.Snapshot(); st.Settings.From != "en" || st.Settings.To != "zh" {
		t.Fatalf("auto swap back: %+v", st.Settings)
	}
	if err := c.Swap(); err != nil {
		t.Fatal(err)
	}
	if st := c.Snapshot(); st.Settings.From != "zh" || st.Settings.To != "en" {
		t.Fatalf("swap: %+v", st.Settings)
	}
}

func TestInstallAndTranslate(t *testing.T) {
	c, _ := newTest(t)
	if err := c.Translate("hello"); !errors.Is(err, adapter.ErrIncomplete) {
		t.Fatalf("translate before install: %v", err)
	}
	if err := c.StartInstall(); err != nil {
		t.Fatal(err)
	}
	wait(t, func() bool { return !c.Snapshot().Installing && len(c.Snapshot().Plan.Missing) == 0 })
	if c.Dirty() {
		t.Fatal("done installation still dirty")
	}
	if err := c.Translate("hello"); err != nil {
		t.Fatal(err)
	}
	wait(t, func() bool { return c.Snapshot().Result == "translated:hello" })
	if err := c.Translate(""); !errors.Is(err, ErrEmpty) {
		t.Fatalf("empty: %v", err)
	}
	long := make([]rune, MaxInputRunes+1)
	for i := range long {
		long[i] = 'a'
	}
	if err := c.Translate(string(long)); !errors.Is(err, ErrTooLong) {
		t.Fatalf("long: %v", err)
	}
	if err := c.DeleteModels(); err != nil {
		t.Fatal(err)
	}
	if len(c.Snapshot().Plan.Missing) == 0 {
		t.Fatal("delete did not update plan")
	}
}

func TestCancelInstallAndCloseDuringTranslate(t *testing.T) {
	c, ad := newTest(t)
	started := make(chan struct{})
	release := make(chan struct{})
	ad.install = func(ctx context.Context, p func(adapter.Progress)) error {
		close(started)
		<-release
		return ctx.Err()
	}
	if err := c.StartInstall(); err != nil {
		t.Fatal(err)
	}
	<-started
	if !c.Dirty() {
		t.Fatal("install not dirty")
	}
	c.CancelInstall()
	close(release)
	wait(t, func() bool { return !c.Snapshot().Installing })
	if c.Snapshot().Issue == context.Canceled.Error() {
		t.Fatal("cancellation shown as error")
	}

	engine := &fakeEngine{block: make(chan struct{}), started: make(chan struct{})}
	ad2 := &fakeAdapter{installed: true, engine: engine}
	reg, _ := adapter.NewRegistry(fakeFactory{ad2})
	c2, _ := New(context.Background(), nil, reg, "data", nil)
	if err := c2.Translate("hi"); err != nil {
		t.Fatal(err)
	}
	<-engine.started
	if err := c2.Close(); err != nil {
		t.Fatal(err)
	}
	close(engine.block)
	wait(t, func() bool {
		engine.mu.Lock()
		defer engine.mu.Unlock()
		return engine.closed
	})
}

func TestSettingsPersistence(t *testing.T) {
	settings := appsettings.NewController(appsettings.NewStore(t.TempDir()), appsettings.DefaultPreferences())
	ad := &fakeAdapter{}
	reg, _ := adapter.NewRegistry(fakeFactory{ad})
	c, err := New(context.Background(), settings, reg, "data", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.SetFrom("fr"); err != nil {
		t.Fatal(err)
	}
	raw := settings.ToolSettings(ToolID)
	got, err := ParseSettings(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.From != "fr" || got.To != "zh" {
		t.Fatalf("saved = %+v", got)
	}
	if err := c.SetPinFloating(true); err != nil {
		t.Fatal(err)
	}
	got, err = ParseSettings(settings.ToolSettings(ToolID))
	if err != nil {
		t.Fatal(err)
	}
	if !got.PinFloating || got.From != "fr" {
		t.Fatalf("saved pin = %+v", got)
	}
}
