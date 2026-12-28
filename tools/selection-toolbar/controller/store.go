package controller

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"sync"
)

// Store persists the saved configuration and reports external changes.
type Store interface {
	Load(ctx context.Context) (Settings, error)
	Save(ctx context.Context, settings Settings) error
	Watch(fn func()) func()
}

// ItemStore persists toolbar items in SQLite.
type ItemStore interface {
	LoadItems(ctx context.Context) ([]Item, error)
	SaveItems(ctx context.Context, items []Item) error
}

// QuickStore persists trigger settings in app settings.
type QuickStore interface {
	ToolSettings(id string) json.RawMessage
	SetToolSettings(id string, raw json.RawMessage, normalize func(json.RawMessage) (json.RawMessage, error)) error
	Watch(fn func()) func()
}

// SQLiteStore stores toolbar items in the shared database.
type SQLiteStore struct {
	db *sql.DB
}

func NewSQLiteStore(db *sql.DB) *SQLiteStore {
	return &SQLiteStore{db: db}
}

func (s *SQLiteStore) LoadItems(ctx context.Context) ([]Item, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT action_id, label, icon, config, enabled FROM selection_toolbar_items ORDER BY position`)
	if err != nil {
		return nil, fmt.Errorf("load selection toolbar items: %w", err)
	}
	defer rows.Close()
	items := []Item{}
	for rows.Next() {
		var item Item
		var config string
		var enabled int
		if err := rows.Scan(&item.Action, &item.Label, &item.Icon, &config, &enabled); err != nil {
			return nil, fmt.Errorf("scan selection toolbar item: %w", err)
		}
		item.Config = json.RawMessage(config)
		item.Enabled = enabled != 0
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read selection toolbar items: %w", err)
	}
	return items, nil
}

func (s *SQLiteStore) SaveItems(ctx context.Context, items []Item) error {
	check := Defaults()
	check.Items = items
	normalized, err := normalize(check)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("start selection toolbar save: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM selection_toolbar_items`); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("clear selection toolbar items: %w", err)
	}
	for i, item := range normalized.Items {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO selection_toolbar_items (position, action_id, label, icon, config, enabled) VALUES (?, ?, ?, ?, ?, ?)`,
			i, item.Action, item.Label, item.Icon, string(item.Config), boolInt(item.Enabled),
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("save selection toolbar item %d: %w", i, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit selection toolbar items: %w", err)
	}
	return nil
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

// ConfigStore combines SQLite items with quick settings in app settings.
type ConfigStore struct {
	items ItemStore
	quick QuickStore

	mu           sync.Mutex
	watchers     map[int]func()
	next         int
	unwatchQuick func()
}

func NewConfigStore(items ItemStore, quick QuickStore) *ConfigStore {
	s := &ConfigStore{items: items, quick: quick, watchers: map[int]func(){}}
	if quick != nil {
		s.unwatchQuick = quick.Watch(s.notify)
	}
	return s
}

func (s *ConfigStore) Load(ctx context.Context) (Settings, error) {
	out := Defaults()
	if s.quick != nil {
		quick, err := parseQuickSettings(s.quick.ToolSettings(ToolID))
		if err != nil {
			return Settings{}, err
		}
		out.AutoTrigger = quick.AutoTrigger
		out.ListenClipboard = quick.ListenClipboard
		out.ShortcutEnabled = quick.ShortcutEnabled
		out.Shortcut = quick.Shortcut
		out.ShowToolbarLabel = quick.ShowToolbarLabel
	}
	if s.items != nil {
		items, err := s.items.LoadItems(ctx)
		if err != nil {
			return Settings{}, err
		}
		out.Items = items
	}
	return normalize(out)
}

func (s *ConfigStore) Save(ctx context.Context, settings Settings) error {
	normalized, err := normalize(settings)
	if err != nil {
		return err
	}
	if s.items != nil {
		if err := s.items.SaveItems(ctx, normalized.Items); err != nil {
			return err
		}
	}
	if s.quick != nil {
		raw := MarshalQuickSettings(normalized)
		if err := s.quick.SetToolSettings(ToolID, raw, QuickSettingsModel{}.Normalize); err != nil {
			return err
		}
	}
	s.notify()
	return nil
}

func (s *ConfigStore) Watch(fn func()) func() {
	s.mu.Lock()
	s.next++
	id := s.next
	s.watchers[id] = fn
	s.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			s.mu.Lock()
			delete(s.watchers, id)
			s.mu.Unlock()
		})
	}
}

func (s *ConfigStore) notify() {
	s.mu.Lock()
	fns := make([]func(), 0, len(s.watchers))
	for _, fn := range s.watchers {
		fns = append(fns, fn)
	}
	s.mu.Unlock()
	for _, fn := range fns {
		fn()
	}
}
