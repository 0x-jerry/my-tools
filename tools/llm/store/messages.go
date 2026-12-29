package store

import (
	"context"

	"my-tools/tools/llm/model"
)

func (s *Store) Messages(ctx context.Context, chatID int64) ([]model.Message, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, chat_id, role, content, reasoning, created_at FROM llm_messages WHERE chat_id = ? ORDER BY id`, chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Message{}
	for rows.Next() {
		var m model.Message
		if err := rows.Scan(&m.ID, &m.ChatID, &m.Role, &m.Content, &m.Reasoning, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) CreateMessage(ctx context.Context, m *model.Message) error {
	ts := now()
	res, err := s.db.ExecContext(ctx, `INSERT INTO llm_messages (chat_id, role, content, reasoning, created_at) VALUES (?, ?, ?, ?, ?)`,
		m.ChatID, m.Role, m.Content, m.Reasoning, ts)
	if err != nil {
		return err
	}
	m.ID, _ = res.LastInsertId()
	m.CreatedAt = ts
	return nil
}

func (s *Store) UpdateMessage(ctx context.Context, id int64, content, reasoning string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE llm_messages SET content = ?, reasoning = ? WHERE id = ?`, content, reasoning, id)
	return err
}

func (s *Store) DeleteMessage(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM llm_messages WHERE id = ?`, id)
	return err
}

func (s *Store) DeleteMessagesAfter(ctx context.Context, chatID, id int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM llm_messages WHERE chat_id = ? AND id > ?`, chatID, id)
	return err
}
