package controller

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/tools/asr/adapter"
	"my-tools/tools/asr/adapter/tinyasr"
	"my-tools/tools_kit/downloader"
)

func gzipped(t *testing.T, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func testManager(t *testing.T, srv *httptest.Server, dir string) *tinyasr.Manager {
	t.Helper()
	files := map[string][]byte{
		"/wasm":  []byte("wasm"),
		"/lid":   gzipped(t, []byte("lid")),
		"/vad":   gzipped(t, []byte("vad")),
		"/model": gzipped(t, []byte("model")),
	}
	makeSpec := func(path string) downloader.Spec {
		data := files[path]
		sum := sha256.Sum256(data)
		return downloader.Spec{URL: srv.URL + path, Size: int64(len(data)), SHA256: hex.EncodeToString(sum[:])}
	}
	catalog := tinyasr.DefaultCatalog()
	catalog.Wasm = makeSpec("/wasm")
	catalog.TinyLID = makeSpec("/lid")
	catalog.VAD = makeSpec("/vad")
	catalog.Models = map[string]tinyasr.ModelSpec{
		"zh": {Language: "zh", DetectCode: "zh-Hans", File: "model.tzf", Model: makeSpec("/model")},
	}
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(data)
	})
	m := tinyasr.NewManager(dir, catalog)
	m.SetClient(srv.Client())
	return m
}

func waitCond(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestPartialTextNotifiesOnlyOnChange(t *testing.T) {
	ctrl := New(context.Background(), nil, nil)
	defer ctrl.Close()
	var calls int
	unwatch := ctrl.Subscribe(func() { calls++ })
	defer unwatch()
	ctrl.SetPartialText("live")
	ctrl.SetPartialText("live")
	if calls != 1 || ctrl.Snapshot().PartialText != "live" {
		t.Fatalf("calls=%d state=%+v", calls, ctrl.Snapshot())
	}
	ctrl.SetPartialText("")
	if calls != 2 || ctrl.Snapshot().PartialText != "" {
		t.Fatalf("calls=%d state=%+v", calls, ctrl.Snapshot())
	}
}

func TestSettingsPersistAndPropagate(t *testing.T) {
	store := appsettings.NewStore(t.TempDir())
	prefs := appsettings.DefaultPreferences()
	prefs.ToolSettings = map[string]json.RawMessage{
		ToolID: json.RawMessage(`{"language":"en","hotkey":"Ctrl+Shift+A"}`),
	}
	settings := appsettings.NewController(store, prefs)
	dir := t.TempDir()
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	defer srv.Close()
	c1 := New(context.Background(), settings, tinyasr.New(testManager(t, srv, dir)))
	c2 := New(context.Background(), settings, tinyasr.New(tinyasr.NewManager(dir, tinyasr.DefaultCatalog())))
	defer c1.Close()
	defer c2.Close()
	if c1.Settings().Language != "en" || c1.Settings().Hotkey != "Ctrl+Shift+A" || c1.Settings().UnloadMinutes != DefaultUnloadMinutes {
		t.Fatalf("loaded settings = %+v", c1.Settings())
	}
	if err := c1.SetHotkey("Win+Space"); err == nil {
		t.Fatal("invalid hotkey accepted")
	}
	if err := c1.SetHotkey(" ctrl+alt+space "); err != nil {
		t.Fatal(err)
	}
	if c1.Settings().Hotkey != "Ctrl+Alt+Space" {
		t.Fatalf("hotkey = %q", c1.Settings().Hotkey)
	}
	waitCond(t, "controller 2 settings", func() bool { return c2.Settings().Hotkey == "Ctrl+Alt+Space" })
	if err := c1.SetLanguage("zh"); err != nil {
		t.Fatal(err)
	}
	waitCond(t, "controller 2 language", func() bool { return c2.Settings().Language == "zh" })
	if err := c1.SetLanguage(LanguageAuto); err != nil {
		t.Fatal(err)
	}
	waitCond(t, "controller 2 auto", func() bool { return c2.Settings().Language == LanguageAuto })
	if err := c1.SetLanguage("xx"); err == nil {
		t.Fatal("invalid language accepted")
	}
	if err := c1.SetUnloadMinutes(10); err != nil {
		t.Fatal(err)
	}
	waitCond(t, "controller 2 unload delay", func() bool { return c2.Settings().UnloadMinutes == 10 })
	for _, invalid := range []int{0, 2, -1, 60} {
		if err := c1.SetUnloadMinutes(invalid); !errors.Is(err, ErrInvalidUnloadMinutes) {
			t.Fatalf("SetUnloadMinutes(%d) = %v", invalid, err)
		}
	}
	if c1.Settings().UnloadMinutes != 10 {
		t.Fatalf("invalid delay changed settings: %+v", c1.Settings())
	}
	for _, valid := range []int{1, 5, 10, 30} {
		if err := c1.SetUnloadMinutes(valid); err != nil {
			t.Fatalf("SetUnloadMinutes(%d): %v", valid, err)
		}
	}
	raw := settings.ToolSettings(ToolID)
	if string(raw) != `{"engine":"tinyasr","language":"auto","hotkey":"Ctrl+Alt+Space","unload_minutes":30}` {
		t.Fatalf("persisted = %s", raw)
	}
}

func TestSettingsUnloadMinutesDefaultsAndValidation(t *testing.T) {
	if got := Defaults().UnloadMinutes; got != DefaultUnloadMinutes {
		t.Fatalf("default unload minutes = %d", got)
	}
	if got, err := ParseSettings(json.RawMessage(`{"language":"auto","hotkey":"Ctrl+Alt+Space"}`)); err != nil || got.UnloadMinutes != DefaultUnloadMinutes {
		t.Fatalf("missing field = %+v, err=%v", got, err)
	}
	for _, minutes := range []int{1, 5, 10, 30} {
		raw, _ := json.Marshal(Settings{Language: LanguageAuto, Hotkey: "Ctrl+Alt+Space", UnloadMinutes: minutes})
		got, err := ParseSettings(raw)
		if err != nil || got.UnloadMinutes != minutes {
			t.Fatalf("minutes=%d got=%+v err=%v", minutes, got, err)
		}
	}
	for _, invalid := range []int{0, 2, -1, 60} {
		raw, _ := json.Marshal(map[string]any{"language": LanguageAuto, "hotkey": "Ctrl+Alt+Space", "unload_minutes": invalid})
		if _, err := ParseSettings(raw); !errors.Is(err, ErrInvalidUnloadMinutes) {
			t.Fatalf("minutes=%d err=%v", invalid, err)
		}
	}
}

func TestInstallBroadcastsToOtherControllers(t *testing.T) {
	settings := appsettings.NewController(appsettings.NewStore(t.TempDir()), appsettings.DefaultPreferences())
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	defer srv.Close()
	root := t.TempDir()
	m1 := testManager(t, srv, root)
	m2 := tinyasr.NewManager(root, m1.Catalog())
	m2.SetClient(srv.Client())
	c1 := New(context.Background(), settings, tinyasr.New(m1))
	c2 := New(context.Background(), settings, tinyasr.New(m2))
	defer c1.Close()
	defer c2.Close()
	if c1.EngineInstalled() || c1.ModelInstalled("zh") || c2.EngineInstalled() {
		t.Fatal("reported installed initially")
	}
	var configEvents atomic.Int32
	unwatch := c2.SubscribeConfig(func() { configEvents.Add(1) })
	defer unwatch()
	c1.StartInstallEngine()
	waitCond(t, "engine install", func() bool { return c1.EngineInstalled() && c2.EngineInstalled() })
	c1.StartInstallModel("zh")
	waitCond(t, "model install", func() bool { return c1.ModelInstalled("zh") && c2.ModelInstalled("zh") })
	waitCond(t, "config broadcast", func() bool { return configEvents.Load() > 0 })
	if _, err := m2.Paths("zh"); err != nil {
		t.Fatalf("paths after install: %v", err)
	}
	if err := c1.DeleteModel("zh"); err != nil {
		t.Fatal(err)
	}
	waitCond(t, "model delete", func() bool { return !c1.ModelInstalled("zh") && !c2.ModelInstalled("zh") })
	if !c1.EngineInstalled() || !c2.EngineInstalled() {
		t.Fatal("deleting model removed engine")
	}
	if err := c1.DeleteEngine(); err != nil {
		t.Fatal(err)
	}
	waitCond(t, "engine delete", func() bool { return !c1.EngineInstalled() && !c2.EngineInstalled() })
	// Cancelling with no active action is a no-op.
	c1.CancelInstall()
}

type concurrentTestAdapter struct {
	spec    adapter.Spec
	started chan string
	release map[string]chan struct{}
}

func (a *concurrentTestAdapter) Spec() adapter.Spec         { return a.spec }
func (a *concurrentTestAdapter) UI() adapter.UI             { return nil }
func (a *concurrentTestAdapter) AssetInstalled(string) bool { return false }
func (a *concurrentTestAdapter) InstallAsset(ctx context.Context, id string, progress func(adapter.Progress)) error {
	a.started <- id
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-a.release[id]:
	}
	if progress != nil {
		progress(adapter.Progress{Downloaded: 1, Total: 1})
	}
	return nil
}
func (a *concurrentTestAdapter) DeleteAsset(string) error  { return nil }
func (a *concurrentTestAdapter) NewEngine() adapter.Engine { return nil }

func TestConcurrentAssetDownloadsAndCancel(t *testing.T) {
	releases := map[string]chan struct{}{
		"engine":   make(chan struct{}),
		"model:en": make(chan struct{}),
	}
	a := &concurrentTestAdapter{
		spec: adapter.Spec{ID: "test", Name: "Test", Assets: []adapter.Asset{
			{ID: "engine", Kind: adapter.AssetEngine},
			{ID: "model:en", Kind: adapter.AssetModel, Language: "en"},
		}},
		started: make(chan string, 2),
		release: releases,
	}
	ctrl := New(context.Background(), nil, a)
	defer ctrl.Close()
	ctrl.StartInstallEngine()
	if id := <-a.started; id != "engine" {
		t.Fatalf("first download = %q", id)
	}
	ctrl.StartInstallAsset("model:en")
	if id := <-a.started; id != "model:en" {
		t.Fatalf("second download = %q", id)
	}
	waitCond(t, "both downloads", func() bool {
		st := ctrl.Snapshot()
		_, engine := st.Downloads["engine"]
		_, model := st.Downloads["model:en"]
		return engine && model
	})
	ctrl.CancelInstallAsset("model:en")
	waitCond(t, "model canceled", func() bool {
		st := ctrl.Snapshot()
		_, engine := st.Downloads["engine"]
		_, model := st.Downloads["model:en"]
		return engine && !model
	})
	close(releases["engine"])
	waitCond(t, "engine completed", func() bool {
		return len(ctrl.Snapshot().Downloads) == 0
	})
}
