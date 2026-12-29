package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"my-tools/tools/llm/model"
)

var (
	ErrNotFound   = errors.New("llm: not found")
	ErrAgentTaken = errors.New("llm: agent already exists")
)

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{db: db}
}

func now() int64 { return time.Now().Unix() }

func isAgentConflict(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed: llm_prompts.agent")
}

func (s *Store) Providers(ctx context.Context) ([]model.Provider, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, base_url, api_key, model, thinking_level, created_at, updated_at FROM llm_providers ORDER BY name COLLATE NOCASE, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Provider{}
	for rows.Next() {
		var p model.Provider
		if err := rows.Scan(&p.ID, &p.Name, &p.BaseURL, &p.APIKey, &p.Model, &p.ThinkingLevel, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) Provider(ctx context.Context, id int64) (model.Provider, error) {
	var p model.Provider
	err := s.db.QueryRowContext(ctx, `SELECT id, name, base_url, api_key, model, thinking_level, created_at, updated_at FROM llm_providers WHERE id = ?`, id).
		Scan(&p.ID, &p.Name, &p.BaseURL, &p.APIKey, &p.Model, &p.ThinkingLevel, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Provider{}, ErrNotFound
	}
	return p, err
}

func (s *Store) CreateProvider(ctx context.Context, p *model.Provider) error {
	ts := now()
	p.ThinkingLevel = model.NormalizeThinking(p.ThinkingLevel)
	res, err := s.db.ExecContext(ctx, `INSERT INTO llm_providers (name, base_url, api_key, model, thinking_level, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		p.Name, p.BaseURL, p.APIKey, p.Model, p.ThinkingLevel, ts, ts)
	if err != nil {
		return err
	}
	p.ID, _ = res.LastInsertId()
	p.CreatedAt, p.UpdatedAt = ts, ts
	return nil
}

func (s *Store) UpdateProvider(ctx context.Context, p model.Provider) error {
	p.ThinkingLevel = model.NormalizeThinking(p.ThinkingLevel)
	ts := now()
	res, err := s.db.ExecContext(ctx, `UPDATE llm_providers SET name = ?, base_url = ?, api_key = ?, model = ?, thinking_level = ?, updated_at = ? WHERE id = ?`,
		p.Name, p.BaseURL, p.APIKey, p.Model, p.ThinkingLevel, ts, p.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteProvider(ctx context.Context, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE llm_prompts SET provider_id = 0, updated_at = ? WHERE provider_id = ?`, now(), id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE llm_chats SET provider_id = 0 WHERE provider_id = ?`, id); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM llm_providers WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}
