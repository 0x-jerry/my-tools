package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"my-tools/tools/llm/model"
)

func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

func (s *Store) Chats(ctx context.Context, keyword string, limit int) ([]model.Chat, error) {
	keyword = strings.TrimSpace(keyword)
	query := `SELECT id, title, prompt_id, provider_id, model, created_at, updated_at FROM llm_chats
		WHERE (? = '' OR title LIKE '%' || ? || '%' ESCAPE '\')
		ORDER BY updated_at DESC, id DESC`
	args := []any{keyword, escapeLike(keyword)}
	if limit > 0 {
		query += ` LIMIT ?`
		args = append(args, limit)
	}
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Chat{}
	for rows.Next() {
		var c model.Chat
		if err := rows.Scan(&c.ID, &c.Title, &c.PromptID, &c.ProviderID, &c.Model, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) Chat(ctx context.Context, id int64) (model.Chat, error) {
	var c model.Chat
	err := s.db.QueryRowContext(ctx, `SELECT id, title, prompt_id, provider_id, model, created_at, updated_at FROM llm_chats WHERE id = ?`, id).
		Scan(&c.ID, &c.Title, &c.PromptID, &c.ProviderID, &c.Model, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Chat{}, ErrNotFound
	}
	return c, err
}

func (s *Store) CreateChat(ctx context.Context, c *model.Chat) error {
	ts := now()
	res, err := s.db.ExecContext(ctx, `INSERT INTO llm_chats (title, prompt_id, provider_id, model, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		c.Title, c.PromptID, c.ProviderID, c.Model, ts, ts)
	if err != nil {
		return err
	}
	c.ID, _ = res.LastInsertId()
	c.CreatedAt, c.UpdatedAt = ts, ts
	return nil
}

func (s *Store) SetChatProviderModel(ctx context.Context, id, providerID int64, modelName string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE llm_chats SET provider_id = ?, model = ? WHERE id = ?`, providerID, modelName, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) TouchChat(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE llm_chats SET updated_at = ? WHERE id = ?`, now(), id)
	return err
}

func (s *Store) RenameChat(ctx context.Context, id int64, title string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE llm_chats SET title = ?, updated_at = ? WHERE id = ?`, title, now(), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteChat(ctx context.Context, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM llm_messages WHERE chat_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM llm_chats WHERE id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}
