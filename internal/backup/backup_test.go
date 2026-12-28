package backup

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"my-tools/internal/controller/settings"
	"my-tools/internal/database"
)

func TestExportAndImportRoundTrip(t *testing.T) {
	dir := t.TempDir()
	db := database.NewDatabase(filepath.Join(dir, "my-tools.db"))
	conn, err := db.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`CREATE TABLE items (value TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`INSERT INTO items VALUES ('saved')`); err != nil {
		t.Fatal(err)
	}
	prefs := settings.DefaultPreferences()
	prefs.Theme = settings.ThemeDark
	prefs.DisabledTools = []string{"selection-toolbar"}
	service := New(dir, db, func() ([]byte, error) {
		return settings.MarshalPreferences(prefs)
	}, settings.ValidatePreferences)
	archive := filepath.Join(t.TempDir(), "backup.zip")
	if err := service.Export(context.Background(), archive); err != nil {
		t.Fatal(err)
	}
	if err := service.Export(context.Background(), archive); err != nil {
		t.Fatalf("overwrite export: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	reader, err := zip.OpenReader(archive)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, file := range reader.File {
		names[file.Name] = true
	}
	_ = reader.Close()
	if !names[settingsEntry] || !names[databaseEntry] || len(names) != 2 {
		t.Fatalf("archive entries = %v", names)
	}

	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"theme":"light"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	old := database.NewDatabase(filepath.Join(dir, "my-tools.db"))
	oldConn, err := old.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := oldConn.Exec(`UPDATE items SET value = 'changed'`); err != nil {
		t.Fatal(err)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "my-tools.db-wal"), []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}

	importer := New(dir, nil, nil, settings.ValidatePreferences)
	if err := importer.PrepareImport(archive); err != nil {
		t.Fatal(err)
	}
	if err := importer.ApplyImport(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "my-tools.db-wal")); !os.IsNotExist(err) {
		t.Fatalf("wal file still exists: %v", err)
	}
	loaded, err := settings.NewStore(dir).Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Theme != settings.ThemeDark || len(loaded.DisabledTools) != 1 || loaded.DisabledTools[0] != "selection-toolbar" {
		t.Fatalf("settings = %+v", loaded)
	}
	reopened := database.NewDatabase(filepath.Join(dir, "my-tools.db"))
	reopenedConn, err := reopened.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var value string
	if err := reopenedConn.QueryRow(`SELECT value FROM items`).Scan(&value); err != nil {
		t.Fatal(err)
	}
	if value != "saved" {
		t.Fatalf("value = %q", value)
	}
}

func TestPrepareImportRejectsInvalidArchive(t *testing.T) {
	dir := t.TempDir()
	service := New(dir, nil, nil, settings.ValidatePreferences)
	archive := filepath.Join(t.TempDir(), "bad.zip")
	f, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, err := zw.Create(settingsEntry)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := service.PrepareImport(archive); err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("PrepareImport = %v, want incomplete archive", err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("staging left behind: entries=%v err=%v", entries, err)
	}
}
