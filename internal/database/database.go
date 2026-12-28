package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	_ "modernc.org/sqlite"
)

// Database opens the shared SQLite database lazily and keeps a single
// connection for the whole application.
type Database struct {
	path string

	mu sync.Mutex
	db *sql.DB
}

// NewDatabase returns a lazy database handle for path. No file is created
// until Get is called.
func NewDatabase(path string) *Database {
	return &Database{path: path}
}

// Get opens the database on first use and returns the shared handle. Failed
// opens are not cached, so a later call can retry.
func (d *Database) Get(ctx context.Context) (*sql.DB, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.db != nil {
		return d.db, nil
	}
	dsn, err := buildDSN(d.path)
	if err != nil {
		return nil, err
	}
	if err := ensureParentDir(d.path); err != nil {
		log.Printf("database: %v", err)
		return nil, err
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		log.Printf("database: open %s: %v", d.path, err)
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		log.Printf("database: ping %s: %v", d.path, err)
		return nil, fmt.Errorf("open database: %w", err)
	}
	d.db = db
	log.Printf("database: opened %s", d.path)
	return db, nil
}

// Snapshot writes a consistent copy of the database to dest.
func (d *Database) Snapshot(ctx context.Context, dest string) error {
	if dest == "" {
		return errors.New("snapshot destination is empty")
	}
	if err := os.Remove(dest); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("prepare database snapshot: %w", err)
	}
	db, err := d.Get(ctx)
	if err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, "VACUUM INTO ?", dest); err != nil {
		return fmt.Errorf("snapshot database: %w", err)
	}
	return nil
}

// ValidateFile checks that path is a readable SQLite database.
func ValidateFile(path string) error {
	slash, err := filePathSlash(path)
	if err != nil {
		return err
	}
	dsn := "file:" + slash + "?mode=ro&immutable=1"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	var result string
	if err := db.QueryRow("PRAGMA quick_check").Scan(&result); err != nil {
		return fmt.Errorf("check database: %w", err)
	}
	if result != "ok" {
		return fmt.Errorf("check database: %s", result)
	}
	return nil
}

func filePathSlash(path string) (string, error) {
	dsn, err := buildDSN(path)
	if err != nil {
		return "", err
	}
	u, err := url.Parse(dsn)
	if err != nil {
		return "", fmt.Errorf("database path: %w", err)
	}
	return u.Path, nil
}

// Close closes the open handle, if any.
func (d *Database) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.db == nil {
		return nil
	}
	err := d.db.Close()
	d.db = nil
	return err
}

func ensureParentDir(path string) error {
	if path == "" || path == ":memory:" {
		return nil
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("database path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}
	return nil
}

func buildDSN(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", errors.New("database path is empty")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("database path: %w", err)
	}
	slash := filepath.ToSlash(abs)
	if !strings.HasPrefix(slash, "/") {
		slash = "/" + slash
	}
	q := url.Values{}
	q.Add("_pragma", "foreign_keys(1)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "synchronous(NORMAL)")
	q.Set("_txlock", "immediate")
	u := url.URL{Scheme: "file", Path: slash, RawQuery: q.Encode()}
	return u.String(), nil
}
