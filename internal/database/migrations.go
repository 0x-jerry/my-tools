package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed migrations/*.sql
var embeddedMigrations embed.FS

var (
	ownerPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	filePattern  = regexp.MustCompile(`^([a-z0-9][a-z0-9-]*)_([0-9]{4})_([a-z0-9][a-z0-9_]*)\.sql$`)
)

type migration struct {
	version int
	name    string
	body    string
}

// Migrate applies every pending migration for owner in version order.
func Migrate(ctx context.Context, db *sql.DB, owner string) error {
	sub, err := fs.Sub(embeddedMigrations, "migrations")
	if err != nil {
		return fmt.Errorf("open embedded migrations: %w", err)
	}
	return migrateFS(ctx, db, owner, sub)
}

func migrateFS(ctx context.Context, db *sql.DB, owner string, fsys fs.FS) error {
	if !ownerPattern.MatchString(owner) {
		return fmt.Errorf("invalid migration owner %q", owner)
	}
	all, err := loadMigrations(fsys)
	if err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
  owner TEXT NOT NULL,
  version INTEGER NOT NULL,
  applied_at INTEGER NOT NULL,
  PRIMARY KEY (owner, version)
)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}
	existing, err := appliedVersions(ctx, db, owner)
	if err != nil {
		return err
	}
	scripts := all[owner]
	known := make(map[int]bool, len(scripts))
	maxCode := 0
	for _, m := range scripts {
		known[m.version] = true
		if m.version > maxCode {
			maxCode = m.version
		}
	}
	for i, v := range existing {
		if v != i+1 {
			return fmt.Errorf("migration history for %s has a gap at version %d", owner, v)
		}
		if !known[v] {
			return fmt.Errorf("database has migration %s version %d that this build does not know", owner, v)
		}
	}
	if len(existing) > 0 && existing[len(existing)-1] > maxCode {
		return fmt.Errorf("database schema for %s is newer than this app", owner)
	}
	applied := make(map[int]bool, len(existing))
	for _, v := range existing {
		applied[v] = true
	}
	for _, m := range scripts {
		if applied[m.version] {
			continue
		}
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("start migration %s %04d: %w", owner, m.version, err)
		}
		if _, err := tx.ExecContext(ctx, m.body); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("apply migration %s %04d (%s): %w", owner, m.version, m.name, err)
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO schema_migrations (owner, version, applied_at) VALUES (?, ?, ?)`,
			owner, m.version, time.Now().UnixMilli(),
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record migration %s %04d: %w", owner, m.version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %s %04d: %w", owner, m.version, err)
		}
	}
	return nil
}

func appliedVersions(ctx context.Context, db *sql.DB, owner string) ([]int, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT version FROM schema_migrations WHERE owner = ? ORDER BY version`, owner)
	if err != nil {
		return nil, fmt.Errorf("read migration history for %s: %w", owner, err)
	}
	defer rows.Close()
	var versions []int
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			return nil, fmt.Errorf("read migration history for %s: %w", owner, err)
		}
		versions = append(versions, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read migration history for %s: %w", owner, err)
	}
	return versions, nil
}

func loadMigrations(fsys fs.FS) (map[string][]migration, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("read migrations: %w", err)
	}
	byOwner := make(map[string][]migration)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		match := filePattern.FindStringSubmatch(name)
		if match == nil {
			return nil, fmt.Errorf("invalid migration file name %q", name)
		}
		owner := match[1]
		version, err := strconv.Atoi(match[2])
		if err != nil || version < 1 {
			return nil, fmt.Errorf("invalid migration version in %q", name)
		}
		body, err := fs.ReadFile(fsys, path.Clean(name))
		if err != nil {
			return nil, fmt.Errorf("read migration %q: %w", name, err)
		}
		text := strings.TrimSpace(string(body))
		if text == "" {
			return nil, fmt.Errorf("migration %q is empty", name)
		}
		byOwner[owner] = append(byOwner[owner], migration{
			version: version,
			name:    name,
			body:    string(body),
		})
	}
	for owner, list := range byOwner {
		sort.Slice(list, func(i, j int) bool { return list[i].version < list[j].version })
		for i, m := range list {
			want := i + 1
			if m.version != want {
				if i > 0 && list[i-1].version == m.version {
					return nil, fmt.Errorf("duplicate migration version %s %04d", owner, m.version)
				}
				return nil, fmt.Errorf("migration versions for %s must be contiguous from 0001 (got %04d, want %04d)", owner, m.version, want)
			}
		}
		byOwner[owner] = list
	}
	return byOwner, nil
}
