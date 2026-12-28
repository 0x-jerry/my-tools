package controller

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/database"
)

func openSelectionStore(t *testing.T) (*ConfigStore, *appsettings.Controller) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(context.Background(), db, ToolID); err != nil {
		t.Fatal(err)
	}
	quick := appsettings.NewController(appsettings.NewStore(t.TempDir()), appsettings.DefaultPreferences())
	return NewConfigStore(NewSQLiteStore(db), quick), quick
}

func TestConfigStorePersistsItemsInSQLiteAndQuickSettingsInAppSettings(t *testing.T) {
	store, quick := openSelectionStore(t)
	loaded, err := store.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Items) != 1 || loaded.Items[0].Label != "加入生词本" {
		t.Fatalf("migration did not seed default item: %+v", loaded.Items)
	}

	settings := Defaults()
	settings.AutoTrigger = false
	settings.Shortcut = "Ctrl+Shift+K"
	settings.ShowToolbarLabel = true
	settings.Items = []Item{
		{Label: "翻译", Icon: "link", Description: "翻译选中的文字", Link: "mytools://tool/llm?text={selection}", Enabled: true},
		{Label: "查词", Icon: "", Description: "", Link: "mytools://tool/vocab?word={selection}", Enabled: false},
	}
	notifications := 0
	unwatch := store.Watch(func() { notifications++ })
	defer unwatch()
	if err := store.Save(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	if notifications == 0 {
		t.Fatal("store save did not notify watchers")
	}
	loaded, err = store.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if loaded.AutoTrigger || loaded.Shortcut != "Ctrl+Shift+K" || !loaded.ShowToolbarLabel || len(loaded.Items) != 2 {
		t.Fatalf("loaded = %+v", loaded)
	}
	if loaded.Items[0].Label != "翻译" || loaded.Items[0].Description != "翻译选中的文字" || loaded.Items[1].Enabled {
		t.Fatalf("items = %+v", loaded.Items)
	}
	raw := string(quick.ToolSettings(ToolID))
	if !strings.Contains(raw, `"shortcut":"Ctrl+Shift+K"`) || !strings.Contains(raw, `"showToolbarLabel":true`) || strings.Contains(raw, "items") {
		t.Fatalf("quick settings JSON = %s", raw)
	}
	var settingsTables int
	db := store.items.(*SQLiteStore).db
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='selection_toolbar_settings'`).Scan(&settingsTables); err != nil {
		t.Fatal(err)
	}
	if settingsTables != 0 {
		t.Fatal("selection_toolbar_settings table should not exist")
	}

	empty := settings
	empty.Items = []Item{}
	if err := store.Save(context.Background(), empty); err != nil {
		t.Fatal(err)
	}
	loaded, err = store.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Items) != 0 {
		t.Fatalf("empty items not persisted: %+v", loaded.Items)
	}
}

func TestControllersMergeSeparateSectionsInSameStore(t *testing.T) {
	store, quick := openSelectionStore(t)
	itemsCtrl, err := NewController(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	defer itemsCtrl.Close()
	triggerCtrl, err := NewController(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	defer triggerCtrl.Close()

	itemsCtrl.AddItem(Item{Label: "翻译", Icon: "link", Link: "mytools://tool/llm?text={selection}", Enabled: true})
	itemsCtrl.SetShowToolbarLabel(true)
	if err := itemsCtrl.Save(); err != nil {
		t.Fatal(err)
	}
	triggerCtrl.SetAutoTrigger(false)
	triggerCtrl.SetShortcut("Ctrl+Alt+X")
	if err := triggerCtrl.Save(); err != nil {
		t.Fatal(err)
	}

	reloaded, err := NewController(context.Background(), NewConfigStore(store.items, quick))
	if err != nil {
		t.Fatal(err)
	}
	defer reloaded.Close()
	got := reloaded.Settings()
	if len(got.Items) != 2 || got.Items[1].Label != "翻译" {
		t.Fatalf("item edits lost: %+v", got.Items)
	}
	if got.AutoTrigger || got.Shortcut != "Ctrl+Alt+X" || !got.ShowToolbarLabel {
		t.Fatalf("trigger edits lost: %+v", got)
	}
}
