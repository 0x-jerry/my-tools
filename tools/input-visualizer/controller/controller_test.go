package controller

import (
	"encoding/json"
	"os"
	"testing"

	appsettings "my-tools/internal/controller/settings"
)

func newSettings(t *testing.T) *appsettings.Controller {
	t.Helper()
	return appsettings.NewController(appsettings.NewStore(t.TempDir()), appsettings.DefaultPreferences())
}

func TestDefaultsAndNormalize(t *testing.T) {
	got, err := ParseSettings(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != Defaults() || got.Enabled || !got.ShowKeyboard || !got.ShowMouse || got.Position != PositionBottom ||
		got.HighlightColor != DefaultHighlightColor {
		t.Fatalf("defaults = %+v", got)
	}
	got, err = ParseSettings(json.RawMessage(`{"showMouse":false,"position":"TOP-RIGHT"}`))
	if err != nil {
		t.Fatal(err)
	}
	if got.ShowMouse || !got.ShowKeyboard || got.Position != PositionTopRight || got.Enabled {
		t.Fatalf("partial = %+v", got)
	}
	got, err = ParseSettings(json.RawMessage(`{"position":"left"}`))
	if err != nil {
		t.Fatal(err)
	}
	if got.Position != PositionLeft {
		t.Fatalf("position = %q", got.Position)
	}
	got, err = ParseSettings(json.RawMessage(`{"keyboardAnchor":"top"}`))
	if err != nil {
		t.Fatal(err)
	}
	if got.Position != PositionTop {
		t.Fatalf("legacy anchor = %q", got.Position)
	}
	got, err = ParseSettings(json.RawMessage(`{"position":"center"}`))
	if err != nil {
		t.Fatal(err)
	}
	if got.Position != PositionBottom {
		t.Fatalf("fallback position = %q", got.Position)
	}
	got, err = ParseSettings(json.RawMessage(`{"highlightColor":"#F00"}`))
	if err != nil {
		t.Fatal(err)
	}
	if got.HighlightColor != "#ff0000" {
		t.Fatalf("color = %+v", got)
	}
	got, err = ParseSettings(json.RawMessage(`{"keyHighlightColor":"#3B82F6"}`))
	if err != nil {
		t.Fatal(err)
	}
	if got.HighlightColor != "#3b82f6" {
		t.Fatalf("legacy key color = %+v", got)
	}
	got, err = ParseSettings(json.RawMessage(`{"highlightColor":"red","mouseHighlightColor":"#12345"}`))
	if err != nil {
		t.Fatal(err)
	}
	if got.HighlightColor != DefaultHighlightColor {
		t.Fatalf("invalid color fallback = %+v", got)
	}
	if _, err := ParseSettings(json.RawMessage(`{"enabled":"yes"}`)); err == nil {
		t.Fatal("expected invalid json type error")
	}
	raw, err := SettingsModel{}.Normalize(json.RawMessage(`{"position":"top"}`))
	if err != nil {
		t.Fatal(err)
	}
	var decoded Settings
	if err := json.Unmarshal(raw, &decoded); err != nil || decoded.Position != PositionTop || !decoded.ShowKeyboard {
		t.Fatalf("normalized = %s (%v)", raw, err)
	}
}

func TestSettersPersistNotifyAndRetry(t *testing.T) {
	settings := newSettings(t)
	ctrl := New(settings)
	defer ctrl.Close()
	changes := 0
	unwatch := ctrl.WatchSettings(func() { changes++ })
	defer unwatch()
	if err := ctrl.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	if !ctrl.Settings().Enabled || changes == 0 {
		t.Fatalf("enabled not applied: %+v changes=%d", ctrl.Settings(), changes)
	}
	if err := ctrl.SetShowKeyboard(false); err != nil {
		t.Fatal(err)
	}
	if err := ctrl.SetShowMouse(false); err != nil {
		t.Fatal(err)
	}
	if err := ctrl.SetPosition("top-right"); err != nil {
		t.Fatal(err)
	}
	if err := ctrl.SetHighlightColor("#ef4444"); err != nil {
		t.Fatal(err)
	}
	got, err := ParseSettings(settings.ToolSettings(ToolID))
	if err != nil {
		t.Fatal(err)
	}
	if !got.Enabled || got.ShowKeyboard || got.ShowMouse || got.Position != PositionTopRight ||
		got.HighlightColor != "#ef4444" {
		t.Fatalf("persisted = %+v", got)
	}
	before := changes
	ctrl.Retry()
	if ctrl.RetryToken() != 1 || changes != before+1 {
		t.Fatalf("retry token=%d changes=%d/%d", ctrl.RetryToken(), before, changes)
	}
	_ = settings
}

func TestStatusEvents(t *testing.T) {
	settings := newSettings(t)
	ctrl := New(settings)
	defer ctrl.Close()
	statusEvents := 0
	unwatchStatus := ctrl.WatchStatus(func() { statusEvents++ })
	defer unwatchStatus()
	ctrl.SetStatus(StatusRunning, "")
	ctrl.SetStatus(StatusRunning, "")
	st, msg := ctrl.Status()
	if statusEvents != 1 || st != StatusRunning || msg != "" {
		t.Fatalf("status events=%d st=%q msg=%q", statusEvents, st, msg)
	}
}

func TestSaveFailureKeepsOldValue(t *testing.T) {
	dir := t.TempDir()
	blocked := dir + "/blocked"
	if err := os.WriteFile(blocked, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	settings := appsettings.NewController(appsettings.NewStore(blocked), appsettings.DefaultPreferences())
	ctrl := New(settings)
	defer ctrl.Close()
	if err := ctrl.SetEnabled(true); err == nil {
		t.Fatal("expected save failure")
	}
	if ctrl.Settings().Enabled {
		t.Fatal("failed save changed applied settings")
	}
	_ = ctrl.Close()
	ctrl.SetStatus(StatusRunning, "")
	st, _ := ctrl.Status()
	if st == StatusRunning {
		t.Fatal("closed controller should ignore status")
	}
}
