package settings

import (
	"encoding/json"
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
	if got.Theme != ThemeSystem || got.LightTheme != LightThemeStandard || got.DarkTheme != DarkThemeStandard || got.Accent != "" || got.Font != "" || got.FontSize != DefaultFontSize || got.UpdateFrequency != UpdateFrequencyDaily {
		t.Fatalf("defaults = %+v", got)
	}
	if err := store.Save(Preferences{Theme: ThemeDark}); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err = store.Load()
	if err != nil || got.Theme != ThemeDark || got.LightTheme != LightThemeStandard || got.DarkTheme != DarkThemeStandard || got.UpdateFrequency != UpdateFrequencyDaily {
		t.Fatalf("reload = %+v, %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(dir, fileName), []byte(`{"theme":"dark"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = store.Load()
	if err != nil || got.Theme != ThemeDark || got.LightTheme != LightThemeStandard || got.DarkTheme != DarkThemeStandard || got.UpdateFrequency != UpdateFrequencyDaily {
		t.Fatalf("old settings load = %+v, %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(dir, fileName), []byte(`{"theme":"beige"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = store.Load()
	if err != nil || got.Theme != ThemeLight || got.LightTheme != LightThemeBeige || got.DarkTheme != DarkThemeStandard {
		t.Fatalf("legacy beige load = %+v, %v", got, err)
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
	if err := os.WriteFile(filepath.Join(dir, fileName), []byte(`{"theme":"dark","updateFrequency":"yearly"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = store.Load()
	if err == nil || got.Theme != ThemeSystem || got.UpdateFrequency != UpdateFrequencyDaily {
		t.Fatalf("unknown frequency load = %+v, %v", got, err)
	}
	if err := os.WriteFile(filepath.Join(dir, fileName), []byte(`{"accent":"red"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = store.Load()
	if err == nil || got.Theme != ThemeSystem || got.Accent != "" {
		t.Fatalf("invalid accent load = %+v, %v", got, err)
	}
}

func TestStoreLightAndDarkTheme(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)
	ctrl := NewController(store, DefaultPreferences())
	if err := ctrl.SetTheme(ThemeLight); err != nil {
		t.Fatalf("set theme: %v", err)
	}
	if err := ctrl.SetLightTheme(LightThemeBeige); err != nil {
		t.Fatalf("set beige: %v", err)
	}
	if err := ctrl.SetDarkTheme(DarkThemeStandard); err != nil {
		t.Fatalf("set dark theme: %v", err)
	}
	if err := ctrl.SetAccent("#4dabf7"); err != nil {
		t.Fatalf("set accent: %v", err)
	}
	if ctrl.Theme() != ThemeLight || ctrl.LightTheme() != LightThemeBeige || ctrl.DarkTheme() != DarkThemeStandard || ctrl.Accent() != AccentColor("#4DABF7") {
		t.Fatalf("themes = %q/%q/%q/%q", ctrl.Theme(), ctrl.LightTheme(), ctrl.DarkTheme(), ctrl.Accent())
	}
	got, err := store.Load()
	if err != nil || got.Theme != ThemeLight || got.LightTheme != LightThemeBeige || got.DarkTheme != DarkThemeStandard || got.Accent != AccentColor("#4DABF7") {
		t.Fatalf("reload = %+v, %v", got, err)
	}
	if err := ctrl.SetAccent(AccentColor("blue")); !errors.Is(err, ErrInvalidAccent) {
		t.Fatalf("invalid accent err = %v", err)
	}
	if ctrl.Accent() != AccentColor("#4DABF7") {
		t.Fatalf("invalid accent changed state: %q", ctrl.Accent())
	}
	if err := ctrl.SetLightTheme(LightTheme("sepia")); !errors.Is(err, ErrInvalidLightTheme) {
		t.Fatalf("invalid light err = %v", err)
	}
	if err := ctrl.SetDarkTheme(DarkTheme("midnight")); !errors.Is(err, ErrInvalidDarkTheme) {
		t.Fatalf("invalid dark err = %v", err)
	}
	if ctrl.LightTheme() != LightThemeBeige || ctrl.DarkTheme() != DarkThemeStandard {
		t.Fatalf("invalid themes changed state: %q/%q", ctrl.LightTheme(), ctrl.DarkTheme())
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

func TestStoreFontPreferences(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)
	ctrl := NewController(store, DefaultPreferences())
	if ctrl.Font() != "" || ctrl.FontSize() != DefaultFontSize {
		t.Fatalf("font defaults = %q/%d", ctrl.Font(), ctrl.FontSize())
	}
	if err := ctrl.SetFont("  Inter  "); err != nil {
		t.Fatalf("set font: %v", err)
	}
	if err := ctrl.SetFontSize(16); err != nil {
		t.Fatalf("set font size: %v", err)
	}
	if ctrl.Font() != "Inter" || ctrl.FontSize() != 16 {
		t.Fatalf("font = %q/%d", ctrl.Font(), ctrl.FontSize())
	}
	saved, err := store.Load()
	if err != nil || saved.Font != "Inter" || saved.FontSize != 16 {
		t.Fatalf("saved = %+v, %v", saved, err)
	}
	if err := ctrl.SetFontSize(MinFontSize - 1); !errors.Is(err, ErrInvalidFontSize) {
		t.Fatalf("invalid size err = %v", err)
	}
	if err := ctrl.SetFontSize(MaxFontSize + 1); !errors.Is(err, ErrInvalidFontSize) {
		t.Fatalf("invalid size err = %v", err)
	}
	if err := ctrl.SetFont("bad\nfont"); !errors.Is(err, ErrInvalidFont) {
		t.Fatalf("invalid font err = %v", err)
	}
	if ctrl.Font() != "Inter" || ctrl.FontSize() != 16 {
		t.Fatalf("invalid values changed state: %q/%d", ctrl.Font(), ctrl.FontSize())
	}
	if err := os.WriteFile(filepath.Join(dir, fileName), []byte(`{"font":"Inter","fontSize":20}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := store.Load(); err == nil {
		t.Fatalf("out of range font size loaded: %+v", got)
	}
}

func TestUpdateFrequencyDuration(t *testing.T) {
	cases := map[UpdateFrequency]int{
		UpdateFrequencyDaily:   24,
		UpdateFrequencyWeekly:  7 * 24,
		UpdateFrequencyMonthly: 30 * 24,
	}
	for frequency, hours := range cases {
		if got := frequency.Duration(); got.Hours() != float64(hours) {
			t.Errorf("%s duration = %v, want %dh", frequency, got, hours)
		}
	}
}

func TestControllerUpdatePreferencesPreserveAndPublish(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)
	ctrl := NewController(store, DefaultPreferences())
	calls := 0
	off := ctrl.Watch(func() { calls++ })
	defer off()

	if err := ctrl.SetTheme(ThemeDark); err != nil {
		t.Fatalf("set theme: %v", err)
	}
	if err := ctrl.SetUpdateFrequency(UpdateFrequencyWeekly); err != nil {
		t.Fatalf("set frequency: %v", err)
	}
	if ctrl.Theme() != ThemeDark || ctrl.UpdateFrequency() != UpdateFrequencyWeekly || ctrl.Message() != "" || calls != 2 {
		t.Fatalf("state theme=%q frequency=%q message=%q calls=%d", ctrl.Theme(), ctrl.UpdateFrequency(), ctrl.Message(), calls)
	}
	saved, err := store.Load()
	if err != nil || saved.Theme != ThemeDark || saved.UpdateFrequency != UpdateFrequencyWeekly {
		t.Fatalf("saved = %+v, %v", saved, err)
	}

	if err := ctrl.SetUpdateFrequency(UpdateFrequency("yearly")); !errors.Is(err, ErrInvalidUpdateFrequency) {
		t.Fatalf("invalid frequency err = %v", err)
	}
	if ctrl.UpdateFrequency() != UpdateFrequencyWeekly || ctrl.Message() == "" || calls != 3 {
		t.Fatalf("invalid state frequency=%q message=%q calls=%d", ctrl.UpdateFrequency(), ctrl.Message(), calls)
	}

	blocked := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blocked, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	bad := NewController(NewStore(blocked), Preferences{Theme: ThemeLight, UpdateFrequency: UpdateFrequencyMonthly})
	if err := bad.SetUpdateFrequency(UpdateFrequencyDaily); err == nil {
		t.Fatal("expected save failure")
	}
	if bad.UpdateFrequency() != UpdateFrequencyMonthly || bad.Theme() != ThemeLight || bad.Message() == "" {
		t.Fatalf("failed state theme=%q frequency=%q message=%q", bad.Theme(), bad.UpdateFrequency(), bad.Message())
	}
}

func TestToolSettingsPersistNormalizeAndValidate(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)
	ctrl := NewController(store, DefaultPreferences())
	if ctrl.ToolSettings("vocab") != nil {
		t.Fatal("unexpected default tool settings")
	}
	normalize := func(raw json.RawMessage) (json.RawMessage, error) {
		var value map[string]any
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, err
		}
		value["normalized"] = true
		return json.Marshal(value)
	}
	if err := ctrl.SetToolSettings("vocab", json.RawMessage(`{"a":1}`), normalize); err != nil {
		t.Fatal(err)
	}
	raw := ctrl.ToolSettings("vocab")
	if !strings.Contains(string(raw), `"normalized":true`) {
		t.Fatalf("tool settings = %s", raw)
	}
	saved, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	var savedValue map[string]any
	if err := json.Unmarshal(saved.ToolSettings["vocab"], &savedValue); err != nil || savedValue["normalized"] != true {
		t.Fatalf("saved = %+v, %v", saved, err)
	}
	raw[0] = '['
	if got := ctrl.ToolSettings("vocab"); got[0] != '{' {
		t.Fatalf("returned tool settings aliased controller state: %s", got)
	}

	normalizeErr := errors.New("bad tool settings")
	if err := ctrl.SetToolSettings("vocab", json.RawMessage(`{"a":2}`), func(json.RawMessage) (json.RawMessage, error) {
		return nil, normalizeErr
	}); !errors.Is(err, normalizeErr) {
		t.Fatalf("normalize err = %v", err)
	}
	if ctrl.Message() != "bad tool settings" {
		t.Fatalf("message = %q", ctrl.Message())
	}
	if got := ctrl.ToolSettings("vocab"); !strings.Contains(string(got), `"a":1`) {
		t.Fatalf("invalid tool settings changed state: %s", got)
	}
	if err := ctrl.SetToolSettings("vocab", json.RawMessage(`[]`), nil); !errors.Is(err, ErrInvalidToolSettings) {
		t.Fatalf("invalid raw err = %v", err)
	}
	if err := ctrl.SetToolSettings("", json.RawMessage(`{}`), nil); !errors.Is(err, ErrInvalidToolSettings) {
		t.Fatalf("empty id err = %v", err)
	}
}

func TestStoreMigratesLegacyVocabSettings(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)
	if err := os.WriteFile(filepath.Join(dir, fileName), []byte(`{"theme":"dark","vocabTargetLanguage":"zh-Hans","vocabDictionaries":["wiktionary-zh"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.Theme != ThemeDark {
		t.Fatalf("theme = %q", got.Theme)
	}
	var migrated map[string]any
	if err := json.Unmarshal(got.ToolSettings["vocab"], &migrated); err != nil {
		t.Fatal(err)
	}
	if migrated["targetLanguage"] != "zh-Hans" {
		t.Fatalf("migrated targetLanguage = %v", migrated["targetLanguage"])
	}
	ids, ok := migrated["dictionaries"].([]any)
	if !ok || len(ids) != 1 || ids[0] != "wiktionary-zh" {
		t.Fatalf("migrated dictionaries = %v", migrated["dictionaries"])
	}

	if err := os.WriteFile(filepath.Join(dir, fileName), []byte(`{"theme":"light","vocabTargetLanguage":"en","toolSettings":{"vocab":{"targetLanguage":"zh-Hans"}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = store.Load()
	if err != nil {
		t.Fatal(err)
	}
	var current map[string]any
	if err := json.Unmarshal(got.ToolSettings["vocab"], &current); err != nil {
		t.Fatal(err)
	}
	if current["targetLanguage"] != "zh-Hans" {
		t.Fatalf("existing tool settings overwritten: %v", current)
	}
	if _, ok := current["dictionaries"]; ok {
		t.Fatalf("legacy dictionaries merged into existing settings: %v", current)
	}
}
