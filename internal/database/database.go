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
