package controller

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/tools/asr/adapter"
)

type engineTestAdapter struct {
	spec adapter.Spec
}

func (a engineTestAdapter) Spec() adapter.Spec         { return a.spec }
func (a engineTestAdapter) UI() adapter.UI             { return nil }
func (a engineTestAdapter) AssetInstalled(string) bool { return false }
func (a engineTestAdapter) InstallAsset(context.Context, string, func(adapter.Progress)) error {
	return nil
}
func (a engineTestAdapter) DeleteAsset(string) error  { return nil }
func (a engineTestAdapter) NewEngine() adapter.Engine { return nil }

type engineTestFactory struct {
	spec adapter.Spec
}

func (f engineTestFactory) Spec() adapter.Spec { return f.spec }
func (f engineTestFactory) Open(string) (adapter.Adapter, error) {
	return engineTestAdapter{spec: f.spec}, nil
}

func TestSetEnginePersistsSelectionAndResetsUnsupportedLanguage(t *testing.T) {
	first := adapter.Spec{ID: "first", Name: "First", Languages: []adapter.Language{{Code: "zh"}, {Code: "en"}}}
	second := adapter.Spec{ID: "second", Name: "Second", Languages: []adapter.Language{{Code: "en"}}}
	registry, err := adapter.NewRegistry(engineTestFactory{spec: first}, engineTestFactory{spec: second})
	if err != nil {
		t.Fatal(err)
	}
	store := appsettings.NewStore(t.TempDir())
	prefs := appsettings.DefaultPreferences()
	prefs.ToolSettings = map[string]json.RawMessage{
		ToolID: json.RawMessage(`{"engine":"first","language":"zh","hotkey":"Ctrl+Alt+Space","unload_minutes":5}`),
	}
	settings := appsettings.NewController(store, prefs)
	ctrl, err := NewWithRegistry(context.Background(), settings, registry, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer ctrl.Close()
	if ctrl.Spec().ID != "first" || ctrl.Settings().Language != "zh" {
		t.Fatalf("initial = %q / %+v", ctrl.Spec().ID, ctrl.Settings())
	}
	if err := ctrl.SetEngine("second"); err != nil {
		t.Fatal(err)
	}
	if ctrl.Spec().ID != "second" || ctrl.Settings().Engine != "second" || ctrl.Settings().Language != LanguageAuto {
		t.Fatalf("switched = %q / %+v", ctrl.Spec().ID, ctrl.Settings())
	}
	raw := settings.ToolSettings(ToolID)
	if !strings.Contains(string(raw), `"engine":"second"`) || !strings.Contains(string(raw), `"language":"auto"`) {
		t.Fatalf("persisted = %s", raw)
	}
	if err := ctrl.SetEngine("missing"); !errors.Is(err, ErrInvalidEngine) {
		t.Fatalf("unknown engine error = %v", err)
	}
	if err := ctrl.SetEngine("second"); err != nil {
		t.Fatalf("same engine = %v", err)
	}
}
