package controller

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestFallbackWhitelistNormalizeAndAllow(t *testing.T) {
	normalized, err := NormalizeFallbackWhitelist([]string{" Notepad.EXE ", "", "notepad", "chrome.exe", "CHROME.exe"})
	if err != nil {
		t.Fatal(err)
	}
	if len(normalized) != 2 || normalized[0] != "Notepad.EXE" || normalized[1] != "chrome.exe" {
		t.Fatalf("normalized = %#v", normalized)
	}
	settings := Defaults()
	if !settings.FallbackAllowed("") || !settings.FallbackAllowed("anything.exe") {
		t.Fatal("empty whitelist should allow every process")
	}
	settings.FallbackWhitelist = normalized
	if !settings.FallbackAllowed("notepad") || !settings.FallbackAllowed("NOTEPAD.EXE") || !settings.FallbackAllowed("Chrome") {
		t.Fatal("whitelist should match case-insensitively with optional .exe")
	}
	if settings.FallbackAllowed("applicationframehost.exe") || settings.FallbackAllowed("") {
		t.Fatal("whitelist should reject unknown or empty process names")
	}

	tooMany := make([]string, MaxFallbackWhitelist+1)
	for i := range tooMany {
		tooMany[i] = "app" + strings.Repeat("x", i) + ".exe"
	}
	_, err = NormalizeFallbackWhitelist(tooMany)
	var fe *FieldError
	if !errors.As(err, &fe) || fe.Code != "fallback-whitelist-limit" {
		t.Fatalf("limit error = %v", err)
	}
	_, err = NormalizeFallbackWhitelist([]string{strings.Repeat("a", maxProcessNameRunes+1)})
	if !errors.As(err, &fe) || fe.Code != "fallback-whitelist-entry-long" {
		t.Fatalf("entry length error = %v", err)
	}
}

func TestFallbackWhitelistDefaultsAndPersistence(t *testing.T) {
	settings, err := ParseSettings(json.RawMessage(`{"autoTrigger":false}`))
	if err != nil {
		t.Fatal(err)
	}
	if settings.FallbackWhitelist == nil || len(settings.FallbackWhitelist) != 0 {
		t.Fatalf("missing whitelist should default to empty slice: %#v", settings.FallbackWhitelist)
	}
	settings, err = ParseSettings(json.RawMessage(`{"fallbackWhitelist":["Notepad.EXE","chrome.exe"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(settings.FallbackWhitelist) != 2 || settings.FallbackWhitelist[0] != "Notepad.EXE" {
		t.Fatalf("parsed whitelist = %#v", settings.FallbackWhitelist)
	}
	quick, err := ParseQuickSettings(MarshalQuickSettings(settings))
	if err != nil {
		t.Fatal(err)
	}
	if len(quick.FallbackWhitelist) != 2 || quick.FallbackWhitelist[1] != "chrome.exe" {
		t.Fatalf("quick whitelist = %#v", quick.FallbackWhitelist)
	}
	legacy, err := ParseQuickSettings(json.RawMessage(`{"autoTrigger":false}`))
	if err != nil {
		t.Fatal(err)
	}
	if legacy.FallbackWhitelist == nil || len(legacy.FallbackWhitelist) != 0 {
		t.Fatalf("legacy quick settings whitelist = %#v", legacy.FallbackWhitelist)
	}
	raw := string(MarshalQuickSettings(Defaults()))
	if !strings.Contains(raw, `"fallbackWhitelist":[]`) {
		t.Fatalf("default quick JSON = %s", raw)
	}
}

func TestControllerMergesFallbackWhitelistIndependently(t *testing.T) {
	store := &fakeStore{}
	triggerCtrl, err := NewController(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	defer triggerCtrl.Close()
	whitelistCtrl, err := NewController(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	defer whitelistCtrl.Close()

	whitelistCtrl.SetFallbackWhitelist([]string{"notepad.exe"})
	if err := whitelistCtrl.Save(); err != nil {
		t.Fatal(err)
	}
	triggerCtrl.SetAutoTrigger(false)
	if err := triggerCtrl.Save(); err != nil {
		t.Fatal(err)
	}
	got := whitelistCtrl.Settings()
	if got.AutoTrigger || len(got.FallbackWhitelist) != 1 || got.FallbackWhitelist[0] != "notepad.exe" {
		t.Fatalf("independent edits lost: %+v", got)
	}
}
