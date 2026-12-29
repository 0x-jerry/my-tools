package store

import (
	"context"
	"database/sql"
	"errors"

	"my-tools/tools/llm/model"
)

func (s *Store) Prompts(ctx context.Context) ([]model.Prompt, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, agent, name, icon, instruction, provider_id, model_override, thinking_level, sort_order, created_at, updated_at FROM llm_prompts ORDER BY sort_order, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.Prompt{}
	for rows.Next() {
		var p model.Prompt
		if err := rows.Scan(&p.ID, &p.Agent, &p.Name, &p.Icon, &p.Instruction, &p.ProviderID, &p.ModelOverride, &p.ThinkingLevel, &p.SortOrder, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) Prompt(ctx context.Context, id int64) (model.Prompt, error) {
	var p model.Prompt
	err := s.db.QueryRowContext(ctx, `SELECT id, agent, name, icon, instruction, provider_id, model_override, thinking_level, sort_order, created_at, updated_at FROM llm_prompts WHERE id = ?`, id).
		Scan(&p.ID, &p.Agent, &p.Name, &p.Icon, &p.Instruction, &p.ProviderID, &p.ModelOverride, &p.ThinkingLevel, &p.SortOrder, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Prompt{}, ErrNotFound
	}
	return p, err
}

func (s *Store) PromptByAgent(ctx context.Context, agent string) (model.Prompt, error) {
	var p model.Prompt
	err := s.db.QueryRowContext(ctx, `SELECT id, agent, name, icon, instruction, provider_id, model_override, thinking_level, sort_order, created_at, updated_at FROM llm_prompts WHERE agent = ? COLLATE NOCASE`, agent).
		Scan(&p.ID, &p.Agent, &p.Name, &p.Icon, &p.Instruction, &p.ProviderID, &p.ModelOverride, &p.ThinkingLevel, &p.SortOrder, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Prompt{}, ErrNotFound
	}
	return p, err
}

func (s *Store) CreatePrompt(ctx context.Context, p *model.Prompt) error {
	p.Agent = model.NormalizeAgent(p.Agent)
	p.ThinkingLevel = thinkingOverride(p.ThinkingLevel)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if p.SortOrder == 0 {
		if err := tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(sort_order), 0) + 1 FROM llm_prompts`).Scan(&p.SortOrder); err != nil {
			return err
		}
	}
	ts := now()
	res, err := tx.ExecContext(ctx, `INSERT INTO llm_prompts (agent, name, icon, instruction, provider_id, model_override, thinking_level, sort_order, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.Agent, p.Name, p.Icon, p.Instruction, p.ProviderID, p.ModelOverride, p.ThinkingLevel, p.SortOrder, ts, ts)
	if isAgentConflict(err) {
		return ErrAgentTaken
	}
	if err != nil {
		return err
	}
	p.ID, _ = res.LastInsertId()
	p.CreatedAt, p.UpdatedAt = ts, ts
	return tx.Commit()
}

func (s *Store) UpdatePrompt(ctx context.Context, p model.Prompt) error {
	p.Agent = model.NormalizeAgent(p.Agent)
	p.ThinkingLevel = thinkingOverride(p.ThinkingLevel)
	ts := now()
	res, err := s.db.ExecContext(ctx, `UPDATE llm_prompts SET agent = ?, name = ?, icon = ?, instruction = ?, provider_id = ?, model_override = ?, thinking_level = ?, updated_at = ? WHERE id = ?`,
		p.Agent, p.Name, p.Icon, p.Instruction, p.ProviderID, p.ModelOverride, p.ThinkingLevel, ts, p.ID)
	if isAgentConflict(err) {
		return ErrAgentTaken
	}
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeletePrompt(ctx context.Context, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `UPDATE llm_chats SET prompt_id = 0 WHERE prompt_id = ?`, id); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM llm_prompts WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

func (s *Store) MovePrompt(ctx context.Context, id int64, delta int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT id, sort_order FROM llm_prompts ORDER BY sort_order, id`)
	if err != nil {
		return err
	}
	type item struct {
		id    int64
		order int
	}
	var list []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.id, &it.order); err != nil {
			rows.Close()
			return err
		}
		list = append(list, it)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	index := -1
	for i, it := range list {
		if it.id == id {
			index = i
			break
		}
	}
	target := index + delta
	if index < 0 || target < 0 || target >= len(list) {
		return nil
	}
	a, b := list[index], list[target]
	if _, err := tx.ExecContext(ctx, `UPDATE llm_prompts SET sort_order = ? WHERE id = ?`, b.order, a.id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE llm_prompts SET sort_order = ? WHERE id = ?`, a.order, b.id); err != nil {
		return err
	}
	return tx.Commit()
}

func thinkingOverride(level string) string {
	if level == "" {
		return ""
	}
	return model.NormalizeThinking(level)
}
