package data

import (
	"context"
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func openMemory(t *testing.T) *sql.DB {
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
	return db
}

func TestDatabaseLifecycleAndPragmas(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "中文 目录", "my-tools.db")
	db := NewDatabase(path)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("file exists before Get: %v", err)
	}
	conn, err := db.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("file not created: %v", err)
	}
	var fk int
	if err := conn.QueryRowContext(ctx, `PRAGMA foreign_keys`).Scan(&fk); err != nil || fk != 1 {
		t.Fatalf("foreign_keys = %d, err=%v", fk, err)
	}
	var mode string
	if err := conn.QueryRowContext(ctx, `PRAGMA journal_mode`).Scan(&mode); err != nil || !strings.EqualFold(mode, "wal") {
		t.Fatalf("journal_mode = %q, err=%v", mode, err)
	}
	if _, err := conn.ExecContext(ctx, `CREATE TABLE saved (v TEXT); INSERT INTO saved VALUES ('hello')`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db2 := NewDatabase(path)
	conn2, err := db2.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	var got string
	if err := conn2.QueryRowContext(ctx, `SELECT v FROM saved`).Scan(&got); err != nil || got != "hello" {
		t.Fatalf("got %q err=%v", got, err)
	}
}

func TestDatabaseConcurrentGetReturnsOneHandle(t *testing.T) {
	ctx := context.Background()
	db := NewDatabase(filepath.Join(t.TempDir(), "concurrent.db"))
	defer db.Close()
	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		handles = map[*sql.DB]bool{}
	)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			h, err := db.Get(ctx)
			if err != nil {
				t.Errorf("Get: %v", err)
				return
			}
			mu.Lock()
			handles[h] = true
			mu.Unlock()
		}()
	}
	wg.Wait()
	if len(handles) != 1 {
		t.Fatalf("opened %d handles, want 1", len(handles))
	}
}

func TestDatabaseGetFailureNotCached(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	db := NewDatabase(filepath.Join(blocker, "nested", "my-tools.db"))
	ctx := context.Background()
	if _, err := db.Get(ctx); err == nil {
		t.Fatal("Get succeeded through a file parent")
	}
	if _, err := db.Get(ctx); err == nil {
		t.Fatal("second Get succeeded through a file parent")
	}
}

func TestBuildDSNEncodesPathAndPragmas(t *testing.T) {
	path := filepath.Join(t.TempDir(), "中文 dir", "my tools.db")
	dsn, err := buildDSN(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(dsn, "file:") {
		t.Fatalf("dsn = %q", dsn)
	}
	if strings.Contains(dsn, " ") {
		t.Fatalf("dsn has raw space: %q", dsn)
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	abs, _ := filepath.Abs(path)
	if got := filepath.FromSlash(strings.TrimPrefix(u.Path, "/")); filepath.Clean(got) != filepath.Clean(abs) {
		if filepath.FromSlash(u.Path) != abs {
			t.Fatalf("dsn path = %q, want %q", u.Path, abs)
		}
	}
	q := u.Query()
	if q.Get("_txlock") != "immediate" {
		t.Fatalf("_txlock = %q", q.Get("_txlock"))
	}
	pragmas := strings.Join(q["_pragma"], ";")
	for _, want := range []string{"foreign_keys(1)", "journal_mode(WAL)", "busy_timeout(5000)", "synchronous(NORMAL)"} {
		if !strings.Contains(pragmas, want) {
			t.Fatalf("missing pragma %q in %q", want, pragmas)
		}
	}
	if _, err := buildDSN(" "); err == nil {
		t.Fatal("empty path accepted")
	}
}
