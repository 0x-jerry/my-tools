package database

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"testing/fstest"
)

func mapFS(files map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{}
	for name, body := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(body)}
	}
	return fsys
}

func TestLoadMigrationsValid(t *testing.T) {
	fsys := mapFS(map[string]string{
		"vocab_0002_second.sql": "SELECT 2;",
		"vocab_0001_first.sql":  "SELECT 1;",
		"other_0001_first.sql":  "SELECT 3;",
	})
	got, err := loadMigrations(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if len(got["vocab"]) != 2 || got["vocab"][0].version != 1 || got["vocab"][1].version != 2 {
		t.Fatalf("vocab = %#v", got["vocab"])
	}
	if len(got["other"]) != 1 || got["other"][0].version != 1 {
		t.Fatalf("other = %#v", got["other"])
	}
}

func TestLoadMigrationsRejectsBadFiles(t *testing.T) {
	cases := map[string]map[string]string{
		"bad name": {
			"Bad_0001_x.sql": "SELECT 1;",
		},
		"underscore owner": {
			"my_tool_0001_x.sql": "SELECT 1;",
		},
		"zero version": {
			"tool_0000_x.sql": "SELECT 1;",
		},
		"gap": {
			"tool_0001_x.sql": "SELECT 1;",
			"tool_0003_x.sql": "SELECT 2;",
		},
		"duplicate version": {
			"tool_0001_a.sql": "SELECT 1;",
			"tool_0001_b.sql": "SELECT 2;",
		},
		"empty": {
			"tool_0001_x.sql": "   \n",
		},
		"not sql": {
			"README.md": "x",
		},
	}
	for name, files := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := loadMigrations(mapFS(files)); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestMigrateOrderingIdempotenceAndOwners(t *testing.T) {
	ctx := context.Background()
	db := openMemory(t)
	fsys := mapFS(map[string]string{
		"alpha_0001_create.sql": "CREATE TABLE alpha_items (id INTEGER PRIMARY KEY, name TEXT)",
		"alpha_0002_insert.sql": "INSERT INTO alpha_items (name) VALUES ('one')",
		"beta_0001_create.sql":  "CREATE TABLE beta_items (id INTEGER PRIMARY KEY)",
		"beta_0002_insert.sql":  "INSERT INTO beta_items (id) VALUES (7)",
	})
	if err := migrateFS(ctx, db, "alpha", fsys); err != nil {
		t.Fatal(err)
	}
	if err := migrateFS(ctx, db, "alpha", fsys); err != nil {
		t.Fatalf("repeat migrate: %v", err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM alpha_items`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("alpha count=%d err=%v", count, err)
	}
	if err := migrateFS(ctx, db, "beta", fsys); err != nil {
		t.Fatal(err)
	}
	var version int
	if err := db.QueryRow(`SELECT MAX(version) FROM schema_migrations WHERE owner='beta'`).Scan(&version); err != nil || version != 2 {
		t.Fatalf("beta version=%d err=%v", version, err)
	}
}

func TestMigrateRollsBackFailedVersion(t *testing.T) {
	ctx := context.Background()
	db := openMemory(t)
	fsys := mapFS(map[string]string{
		"alpha_0001_create.sql": "CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT UNIQUE)",
		"alpha_0002_insert.sql": "INSERT INTO items (id, name) VALUES (1, 'ok')",
		"alpha_0003_boom.sql":   "INSERT INTO items (id, name) VALUES (2, 'ok')",
	})
	if err := migrateFS(ctx, db, "alpha", fsys); err == nil {
		t.Fatal("expected unique failure")
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM items`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("items=%d err=%v", n, err)
	}
	var max int
	if err := db.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM schema_migrations WHERE owner='alpha'`).Scan(&max); err != nil || max != 2 {
		t.Fatalf("max version=%d err=%v", max, err)
	}
	// Retry the failed version with a script that now succeeds.
	fixed := mapFS(map[string]string{
		"alpha_0001_create.sql": "CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT UNIQUE)",
		"alpha_0002_insert.sql": "INSERT INTO items (id, name) VALUES (1, 'ok')",
		"alpha_0003_boom.sql":   "INSERT INTO items (id, name) VALUES (2, 'other')",
	})
	if err := migrateFS(ctx, db, "alpha", fixed); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM items`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("items=%d err=%v", n, err)
	}
}

func TestMigrateRejectsNewerDatabase(t *testing.T) {
	ctx := context.Background()
	db := openMemory(t)
	oldFS := mapFS(map[string]string{
		"alpha_0001_a.sql": "CREATE TABLE a (id INTEGER)",
		"alpha_0002_b.sql": "CREATE TABLE b (id INTEGER)",
		"alpha_0003_c.sql": "CREATE TABLE c (id INTEGER)",
	})
	if err := migrateFS(ctx, db, "alpha", oldFS); err != nil {
		t.Fatal(err)
	}
	newerDB := mapFS(map[string]string{
		"alpha_0001_a.sql": "CREATE TABLE a (id INTEGER)",
	})
	if err := migrateFS(ctx, db, "alpha", newerDB); err == nil {
		t.Fatal("expected version mismatch error")
	}
	if err := migrateFS(ctx, db, "bad_owner", oldFS); err == nil {
		t.Fatal("expected invalid owner error")
	}
}

func TestEmbeddedVocabMigrations(t *testing.T) {
	db := openMemory(t)
	ctx := context.Background()
	if err := Migrate(ctx, db, "vocab"); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, db, "vocab"); err != nil {
		t.Fatal(err)
	}
	var rows int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE owner='vocab'`).Scan(&rows); err != nil || rows != 2 {
		t.Fatalf("migration rows=%d err=%v", rows, err)
	}
	if _, err := db.Exec(`INSERT INTO vocab_entries (term, adapter_id, looked_up_at, created_at, updated_at) VALUES ('x','a',1,1,1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO vocab_entries (term, adapter_id, looked_up_at, created_at, updated_at) VALUES ('X','a',1,1,1)`); err == nil {
		t.Fatal("expected NOCASE unique failure")
	}
	var idx int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name='vocab_entries_updated'`).Scan(&idx); err != nil || idx != 1 {
		t.Fatalf("index count=%d err=%v", idx, err)
	}
	if !strings.Contains("", "") {
		t.Fatal()
	}
	_ = sql.ErrNoRows
}
