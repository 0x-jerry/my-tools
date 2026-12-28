package controller

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"sync"
	"testing"
)

type fakeStore struct {
	mu       sync.Mutex
	settings Settings
	has      bool
	watchers map[int]func()
	next     int
	loadErr  error
	saveErr  error
	saves    int
}

func (s *fakeStore) Load(context.Context) (Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.loadErr != nil {
		return Settings{}, s.loadErr
	}
	if !s.has {
		return Defaults(), nil
	}
	return copySettings(s.settings), nil
}

func (s *fakeStore) Save(_ context.Context, settings Settings) error {
	normalized, err := normalize(settings)
	if err != nil {
		return err
	}
	s.mu.Lock()
	if s.saveErr != nil {
		err := s.saveErr
		s.mu.Unlock()
		return err
	}
	s.settings = copySettings(normalized)
	s.has = true
	s.saves++
	fns := make([]func(), 0, len(s.watchers))
	for _, fn := range s.watchers {
		fns = append(fns, fn)
	}
	s.mu.Unlock()
	for _, fn := range fns {
		fn()
	}
	return nil
}

func (s *fakeStore) setExternal(settings Settings) {
	s.mu.Lock()
	s.settings = copySettings(settings)
	s.has = true
	fns := make([]func(), 0, len(s.watchers))
	for _, fn := range s.watchers {
		fns = append(fns, fn)
	}
	s.mu.Unlock()
	for _, fn := range fns {
		fn()
	}
}

func (s *fakeStore) Watch(fn func()) func() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.watchers == nil {
		s.watchers = map[int]func(){}
	}
	s.next++
	id := s.next
	s.watchers[id] = fn
	return func() {
		s.mu.Lock()
		delete(s.watchers, id)
		s.mu.Unlock()
	}
}

func TestSettingsDefaultsAndExplicitFalse(t *testing.T) {
	settings := Defaults()
	defaults := Defaults()
	if settings.AutoTrigger != defaults.AutoTrigger || settings.ShortcutEnabled != defaults.ShortcutEnabled ||
		settings.ListenClipboard != defaults.ListenClipboard || settings.Shortcut != defaults.Shortcut {
		t.Fatalf("defaults mismatch: %+v", settings)
	}
	explicit := json.RawMessage(`{"autoTrigger":false,"listenClipboard":true,"shortcutEnabled":false,"shortcut":"","showToolbarLabel":true,"items":[{"action":"tool/vocab/add","label":" X ","icon":"","enabled":false}]}`)
	settings, err := ParseSettings(explicit)
	if err != nil {
		t.Fatal(err)
	}
	if settings.AutoTrigger || !settings.ListenClipboard || settings.ShortcutEnabled || settings.Shortcut != "" {
		t.Fatalf("explicit booleans lost: %+v", settings)
	}
	if !settings.ShowToolbarLabel {
		t.Fatalf("explicit show labels lost: %+v", settings)
	}
	if len(settings.Items) != 1 || settings.Items[0].Label != "X" || settings.Items[0].Enabled {
		t.Fatalf("items = %+v", settings.Items)
	}
	if _, err := ParseSettings(json.RawMessage(`{"items":[]}`)); err != nil {
		t.Fatal(err)
	}
}

func TestSettingsValidationErrors(t *testing.T) {
	base := Defaults()
	base.Items = []Item{{Action: "tool/vocab/add", Label: "x", Config: json.RawMessage(`{}`), Enabled: true}}
	cases := []struct {
		name string
		edit func(*Settings)
		code string
	}{
		{"shortcut empty", func(s *Settings) { s.ShortcutEnabled = true; s.Shortcut = " " }, "shortcut-empty"},
		{"items limit", func(s *Settings) {
			s.Items = make([]Item, MaxItems+1)
			for i := range s.Items {
				s.Items[i] = Item{Action: "tool/vocab/add", Label: "x", Config: json.RawMessage(`{}`), Enabled: true}
			}
		}, "items-limit"},
		{"invalid action", func(s *Settings) { s.Items[0].Action = "vocab.add" }, "action-invalid"},
		{"label long", func(s *Settings) { s.Items[0].Label = strings.Repeat("a", maxLabelRunes+1) }, "label-long"},
		{"icon long", func(s *Settings) { s.Items[0].Icon = strings.Repeat("a", maxIconRunes+1) }, "icon-long"},
		{"unexpected config", func(s *Settings) { s.Items[0].Config = json.RawMessage(`{"x":1}`) }, "config-unexpected"},
		{"bad config", func(s *Settings) {
			s.Items[0].Action = DeepLinkActionID
			s.Items[0].Config = json.RawMessage(`{"template":`)
		}, "config-invalid"},
		{"empty template", func(s *Settings) {
			s.Items[0].Action = DeepLinkActionID
			s.Items[0].Config = json.RawMessage(`{"template":" "}`)
		}, "template-empty"},
		{"unknown placeholder", func(s *Settings) {
			s.Items[0].Action = DeepLinkActionID
			s.Items[0].Config = DeepLinkConfig("https://example.com/?q={other}")
		}, "placeholder-unknown"},
		{"placeholder path", func(s *Settings) {
			s.Items[0].Action = DeepLinkActionID
			s.Items[0].Config = DeepLinkConfig("https://example.com/{selection}")
		}, "placeholder-location"},
		{"placeholder key", func(s *Settings) {
			s.Items[0].Action = DeepLinkActionID
			s.Items[0].Config = DeepLinkConfig("https://example.com/?{selection}=x")
		}, "placeholder-location"},
		{"unsafe scheme", func(s *Settings) {
			s.Items[0].Action = DeepLinkActionID
			s.Items[0].Config = DeepLinkConfig("javascript:alert?q={selection}")
		}, "template-invalid"},
		{"file scheme", func(s *Settings) {
			s.Items[0].Action = DeepLinkActionID
			s.Items[0].Config = DeepLinkConfig("file:///tmp?q={selection}")
		}, "template-invalid"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := copySettings(base)
			tc.edit(&s)
			_, err := normalize(s)
			var fe *FieldError
			if !errors.As(err, &fe) || fe.Code != tc.code {
				t.Fatalf("err = %v, want code %s", err, tc.code)
			}
		})
	}
	disabled := copySettings(base)
	disabled.ShortcutEnabled = false
	disabled.Shortcut = ""
	if _, err := normalize(disabled); err != nil {
		t.Fatalf("disabled shortcut should allow empty: %v", err)
	}
	max := copySettings(base)
	max.Items = make([]Item, MaxItems)
	for i := range max.Items {
		max.Items[i] = Item{Action: "system/copy", Label: "", Icon: "", Config: json.RawMessage(`{}`), Enabled: true}
	}
	if _, err := normalize(max); err != nil {
		t.Fatalf("max items rejected: %v", err)
	}
}

func TestBuildExternalURLEncodesSelectionInQueryOnly(t *testing.T) {
	selection := " a&b=c#d\n中文 "
	template := "https://example.com/search?action=add&word={selection}&note={selection}"
	built, err := BuildExternalURL(template, selection)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(built)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Scheme != "https" || parsed.Host != "example.com" || parsed.Path != "/search" {
		t.Fatalf("built link changed target: %s", built)
	}
	if parsed.Query().Get("word") != selection || parsed.Query().Get("note") != selection {
		t.Fatalf("decoded selection = %q", parsed.Query().Get("word"))
	}
	if strings.Contains(built, "a&b") || strings.Contains(built, "#d") {
		t.Fatalf("selection not escaped: %s", built)
	}
	if got, _ := BuildExternalURL("https://example.com/search?q=fixed", selection); got != "https://example.com/search?q=fixed" {
		t.Fatalf("static link changed: %s", got)
	}
	if got, _ := BuildExternalURL("app://open?q={selection}", "a b"); !strings.Contains(got, "q=a+b") {
		t.Fatalf("space encoding = %s", got)
	}
	if _, err := BuildExternalURL("file:///tmp/{selection}", selection); err == nil {
		t.Fatal("file URL accepted")
	}
}

func TestControllerDraftSaveDiscardAndExternalRefresh(t *testing.T) {
	store := &fakeStore{}
	ctrl, err := NewController(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	defer ctrl.Close()

	if ctrl.Dirty() {
		t.Fatal("fresh controller is dirty")
	}
	ctrl.SetAutoTrigger(false)
	ctrl.SetShortcutEnabled(false)
	ctrl.SetShowToolbarLabel(true)
	ctrl.SetShortcut("")
	ctrl.AddItem(Item{Action: "tool/vocab/add", Label: "翻译", Icon: "link", Config: json.RawMessage(`{}`), Enabled: true})
	if !ctrl.Dirty() {
		t.Fatal("edit did not mark dirty")
	}
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	if ctrl.Dirty() || store.saves != 1 {
		t.Fatalf("save state dirty=%v saves=%d", ctrl.Dirty(), store.saves)
	}
	if got := ctrl.Settings(); got.AutoTrigger || got.ShortcutEnabled || !got.ShowToolbarLabel || len(got.Items) != 1 {
		t.Fatalf("applied = %+v", got)
	}

	ctrl.SetShortcut("Alt+F5")
	// External update while dirty must update applied but keep draft.
	external := Defaults()
	external.Shortcut = "Ctrl+Shift+K"
	store.setExternal(external)
	if ctrl.Settings().Shortcut != "Ctrl+Shift+K" {
		t.Fatalf("applied not refreshed: %+v", ctrl.Settings())
	}
	if ctrl.Draft().Shortcut != "Alt+F5" || !ctrl.Dirty() {
		t.Fatalf("dirty draft overwritten: %+v", ctrl.Draft())
	}
	ctrl.Discard()
	if ctrl.Dirty() || ctrl.Draft().Shortcut != "Ctrl+Shift+K" {
		t.Fatalf("discard failed: %+v", ctrl.Draft())
	}
}

func TestControllerSaveFailureKeepsDraft(t *testing.T) {
	store := &fakeStore{}
	ctrl, err := NewController(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	defer ctrl.Close()
	ctrl.SetShortcutEnabled(true)
	ctrl.SetShortcut("")
	if err := ctrl.Save(); err == nil {
		t.Fatal("invalid save succeeded")
	}
	if !ctrl.Dirty() || ctrl.SaveError() == nil || store.saves != 0 {
		t.Fatalf("failure state dirty=%v err=%v saves=%d", ctrl.Dirty(), ctrl.SaveError(), store.saves)
	}
	var fe *FieldError
	if !errors.As(ctrl.SaveError(), &fe) || fe.Code != "shortcut-empty" {
		t.Fatalf("save error = %v", ctrl.SaveError())
	}
	store.mu.Lock()
	store.saveErr = errors.New("disk full")
	store.mu.Unlock()
	ctrl.SetShortcut("Alt+F5")
	if err := ctrl.Save(); err == nil {
		t.Fatal("store failure succeeded")
	}
	if !ctrl.Dirty() || ctrl.Draft().Shortcut != "Alt+F5" {
		t.Fatal("draft lost after store failure")
	}
}

func TestShortcutErrorSharedAcrossControllers(t *testing.T) {
	store := &fakeStore{}
	first, err := NewController(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := NewController(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	notified := 0
	second.Subscribe(func() { notified++ })
	first.SetShortcutError("taken")
	if second.ShortcutError() != "taken" || notified != 1 {
		t.Fatalf("shortcut error=%q notified=%d", second.ShortcutError(), notified)
	}
	first.SetShortcutError("")
	if second.ShortcutError() != "" || notified != 2 {
		t.Fatalf("cleared error=%q notified=%d", second.ShortcutError(), notified)
	}
}
