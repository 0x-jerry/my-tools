package selectiontoolbar

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
	"my-tools/tools/selection-toolbar/controller"
)

func TestToolOpenMigratesAndPersistsToSQLite(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}
	quick := appsettings.NewController(appsettings.NewStore(t.TempDir()), appsettings.DefaultPreferences())
	def := Tool()
	ctrl, err := def.Open(tool.Env{
		Ctx:      context.Background(),
		DB:       func(context.Context) (*sql.DB, error) { return db, nil },
		Settings: quick,
	})
	if err != nil {
		t.Fatal(err)
	}
	sel, ok := ctrl.(*controller.Controller)
	if !ok {
		t.Fatal("unexpected controller type")
	}
	defer sel.Close()
	sel.SetListenClipboard(true)
	if err := sel.Save(); err != nil {
		t.Fatal(err)
	}
	var items int
	if err := db.QueryRow(`SELECT COUNT(*) FROM selection_toolbar_items`).Scan(&items); err != nil {
		t.Fatal(err)
	}
	if items != 0 {
		t.Fatalf("default items = %d", items)
	}
	var quickTables int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='selection_toolbar_settings'`).Scan(&quickTables); err != nil {
		t.Fatal(err)
	}
	if quickTables != 0 {
		t.Fatal("quick settings table should not be in the database")
	}
	raw := string(quick.ToolSettings(controller.ToolID))
	if !strings.Contains(raw, `"listenClipboard":true`) || strings.Contains(raw, "items") {
		t.Fatalf("quick settings = %s", raw)
	}
	var migrations int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE owner = ?`, controller.ToolID).Scan(&migrations); err != nil {
		t.Fatal(err)
	}
	if migrations != 4 {
		t.Fatalf("migration rows = %d", migrations)
	}
	if def.SettingView == nil || def.TrayView == nil || def.ContentView == nil {
		t.Fatal("views missing")
	}
}
