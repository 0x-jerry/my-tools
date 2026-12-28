package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestToolEnableDefaultsAndPersists(t *testing.T) {
	store := NewStore(t.TempDir())
	ctrl := NewController(store, DefaultPreferences())
	if ctrl.ToolDisabled("vocab") {
		t.Fatal("tool disabled by default")
	}
	if err := ctrl.SetToolEnabled("vocab", false); err != nil {
		t.Fatal(err)
	}
	if !ctrl.ToolDisabled("vocab") {
		t.Fatal("tool not disabled")
	}
	saved, err := store.Load()
	if err != nil || len(saved.DisabledTools) != 1 || saved.DisabledTools[0] != "vocab" {
		t.Fatalf("saved = %v, %v", saved.DisabledTools, err)
	}
	if err := ctrl.SetToolEnabled("vocab", true); err != nil {
		t.Fatal(err)
	}
	if ctrl.ToolDisabled("vocab") {
		t.Fatal("tool not re-enabled")
	}
}

func TestToolIDsNormalizeAndRejectInvalid(t *testing.T) {
	prefs := DefaultPreferences()
	prefs.DisabledTools = []string{"b", "a", "b"}
	normalized, err := normalizePreferences(prefs)
	if err != nil {
		t.Fatal(err)
	}
	if len(normalized.DisabledTools) != 2 || normalized.DisabledTools[0] != "a" || normalized.DisabledTools[1] != "b" {
		t.Fatalf("disabled = %v", normalized.DisabledTools)
	}
	prefs.DisabledTools = []string{"Bad_ID"}
	if _, err := normalizePreferences(prefs); err == nil {
		t.Fatal("invalid tool ID accepted")
	}
}

func TestSetToolEnabledRollsBackOnSaveFailure(t *testing.T) {
	dir := t.TempDir()
	blocked := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blocked, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctrl := NewController(NewStore(blocked), DefaultPreferences())
	if err := ctrl.SetToolEnabled("vocab", false); err == nil {
		t.Fatal("expected save failure")
	}
	if ctrl.ToolDisabled("vocab") {
		t.Fatal("disabled tool changed after failed save")
	}
}
