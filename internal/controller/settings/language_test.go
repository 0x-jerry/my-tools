package settings

import (
	"errors"
	"testing"
)

func TestLanguageDefaultsAndPersistence(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Language != LanguageSystem {
		t.Fatalf("default language = %q", loaded.Language)
	}
	ctrl := NewController(store, DefaultPreferences())
	if err := ctrl.SetLanguage(LanguageEnglish); err != nil {
		t.Fatal(err)
	}
	saved, err := store.Load()
	if err != nil || saved.Language != LanguageEnglish {
		t.Fatalf("saved = %+v, %v", saved, err)
	}
	if err := ctrl.SetLanguage(Language("fr")); !errors.Is(err, ErrInvalidLanguage) {
		t.Fatalf("invalid language err = %v", err)
	}
	if ctrl.Language() != LanguageEnglish || ctrl.Message() == "" {
		t.Fatalf("state language=%q message=%q", ctrl.Language(), ctrl.Message())
	}
}
