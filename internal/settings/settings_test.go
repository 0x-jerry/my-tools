package settings

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreDefaultsRoundTripAndCorruption(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)
	got, err := store.Load()
	if err != nil {
		t.Fatalf("load missing: %v", err)
	}
	if got.Theme != ThemeSystem {
		t.Fatalf("default theme = %q", got.Theme)
	}
	if err := store.Save(Preferences{Theme: ThemeDark}); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err = store.Load()
	if err != nil || got.Theme != ThemeDark {
		t.Fatalf("reload = %+v, %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(dir, fileName), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = store.Load()
	if err == nil || got.Theme != ThemeSystem {
		t.Fatalf("corrupt load = %+v, %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(dir, fileName), []byte(`{"theme":"blue"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = store.Load()
	if err == nil || got.Theme != ThemeSystem {
		t.Fatalf("unknown load = %+v, %v", got, err)
	}
}

func TestStoreSaveFailureKeepsFile(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)
	if err := store.Save(Preferences{Theme: ThemeLight}); err != nil {
		t.Fatal(err)
	}
	blocked := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blocked, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	bad := NewStore(blocked)
	if err := bad.Save(Preferences{Theme: ThemeDark}); err == nil {
		t.Fatal("expected save failure")
	}
	data, err := os.ReadFile(filepath.Join(dir, fileName))
	if err != nil || !strings.Contains(string(data), `"light"`) {
		t.Fatalf("original file changed: %q, %v", data, err)
	}
}

func TestControllerOnlyPublishesSavedTheme(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)
	ctrl := NewController(store, DefaultPreferences())
	calls := 0
	off := ctrl.Watch(func() { calls++ })
	defer off()

	if err := ctrl.SetTheme(ThemeDark); err != nil {
		t.Fatalf("set dark: %v", err)
	}
	if ctrl.Theme() != ThemeDark || ctrl.Message() != "" || calls != 1 {
		t.Fatalf("state theme=%q message=%q calls=%d", ctrl.Theme(), ctrl.Message(), calls)
	}
	if err := ctrl.SetTheme(Theme("blue")); !errors.Is(err, ErrInvalidTheme) {
		t.Fatalf("invalid err = %v", err)
	}
	if ctrl.Theme() != ThemeDark || ctrl.Message() == "" || calls != 2 {
		t.Fatalf("invalid state theme=%q message=%q calls=%d", ctrl.Theme(), ctrl.Message(), calls)
	}

	blocked := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blocked, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	bad := NewController(NewStore(blocked), Preferences{Theme: ThemeLight})
	badCalls := 0
	bad.Watch(func() { badCalls++ })
	if err := bad.SetTheme(ThemeDark); err == nil {
		t.Fatal("expected save failure")
	}
	if bad.Theme() != ThemeLight || bad.Message() == "" || badCalls != 1 {
		t.Fatalf("failed save state theme=%q message=%q calls=%d", bad.Theme(), bad.Message(), badCalls)
	}
}
