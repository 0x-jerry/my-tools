package controller

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

func dateRange(date string) (time.Time, time.Time, bool) {
	if date == "" {
		return time.Time{}, time.Time{}, false
	}
	start, err := time.ParseInLocation(dateKeyLayout, date, time.Local)
	if err != nil {
		return time.Time{}, time.Time{}, false
	}
	return start, start.AddDate(0, 0, 1), true
}

func entryFilter(query, date string) (string, []any) {
	var conds []string
	var args []any
	if q := strings.TrimSpace(query); q != "" {
		pattern := "%" + escapeLike(q) + "%"
		conds = append(conds, `(term LIKE ? ESCAPE '\' OR phonetic LIKE ? ESCAPE '\' OR definitions_json LIKE ? ESCAPE '\' OR examples_json LIKE ? ESCAPE '\')`)
		args = append(args, pattern, pattern, pattern, pattern)
	}
	if start, end, ok := dateRange(date); ok {
		conds = append(conds, `(created_at >= ? AND created_at < ?)`)
		args = append(args, start.UnixMilli(), end.UnixMilli())
	}
	if len(conds) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

func whereAnd(where, cond string) string {
	if where == "" {
		return " WHERE " + cond
	}
	return where + " AND " + cond
}

// ListPage returns one page of lightweight rows ordered by updated_at DESC,
// id DESC. Rows are closed before returning so the next query can use the
// single connection.
func (s *Store) ListPage(ctx context.Context, query, date string, offset, limit int) ([]EntrySummary, error) {
	if limit <= 0 {
		return nil, nil
	}
	where, args := entryFilter(query, date)
	args = append(args, limit, offset)
	rows, err := s.db.QueryContext(ctx, `SELECT id, term, phonetic, definitions_json
FROM vocab_entries`+where+`
ORDER BY updated_at DESC, id DESC
LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, fmt.Errorf("list page entries: %w", err)
	}
	out := make([]EntrySummary, 0, limit)
	for rows.Next() {
		var (
			e        EntrySummary
			defsJSON string
		)
		if err := rows.Scan(&e.ID, &e.Term, &e.Phonetic, &defsJSON); err != nil {
			rows.Close()
			return nil, fmt.Errorf("list page entries: %w", err)
		}
		defs, err := decodeDefinitions(defsJSON)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("entry %d definitions: %w", e.ID, err)
		}
		e.Meaning = defs[0].Meaning
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("list page entries: %w", err)
	}
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("list page entries: %w", err)
	}
	return out, nil
}

// Count returns how many entries match query and date.
func (s *Store) Count(ctx context.Context, query, date string) (int, error) {
	where, args := entryFilter(query, date)
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM vocab_entries`+where, args...).Scan(&n); err != nil {
		return 0, fmt.Errorf("count entries: %w", err)
	}
	return n, nil
}

// Dates returns the distinct local creation dates, newest first.
func (s *Store) Dates(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT strftime('%Y-%m-%d', created_at / 1000, 'unixepoch', 'localtime')
FROM vocab_entries WHERE created_at IS NOT NULL ORDER BY 1 DESC`)
	if err != nil {
		return nil, fmt.Errorf("list entry dates: %w", err)
	}
	defer rows.Close()
	var dates []string
	for rows.Next() {
		var date string
		if err := rows.Scan(&date); err != nil {
			return nil, fmt.Errorf("list entry dates: %w", err)
		}
		if date != "" {
			dates = append(dates, date)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list entry dates: %w", err)
	}
	return dates, nil
}

func (s *Store) entryUpdatedAt(ctx context.Context, id int64) (int64, error) {
	var updated int64
	err := s.db.QueryRowContext(ctx, `SELECT updated_at FROM vocab_entries WHERE id = ?`, id).Scan(&updated)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("entry updated_at: %w", err)
	}
	return updated, nil
}

func (s *Store) matchesFilter(ctx context.Context, id int64, query, date string) (bool, error) {
	where, args := entryFilter(query, date)
	args = append(args, id)
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM vocab_entries`+whereAnd(where, `id = ?`), args...).Scan(&n); err != nil {
		return false, fmt.Errorf("match entry filter: %w", err)
	}
	return n > 0, nil
}

// PageOf returns the 1-based page holding id under the current filter, or 0
// when the entry is not in the filtered set.
func (s *Store) PageOf(ctx context.Context, query, date string, id int64, pageSize int) (int, error) {
	if pageSize <= 0 {
		return 0, nil
	}
	updated, err := s.entryUpdatedAt(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	ok, err := s.matchesFilter(ctx, id, query, date)
	if err != nil || !ok {
		return 0, err
	}
	where, args := entryFilter(query, date)
	args = append(args, updated, updated, id)
	var before int
	err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM vocab_entries`+
		whereAnd(where, `(updated_at > ? OR (updated_at = ? AND id > ?))`), args...).Scan(&before)
	if err != nil {
		return 0, fmt.Errorf("page of entry: %w", err)
	}
	return before/pageSize + 1, nil
}

// Neighbor returns the previous or next entry ID in filtered order. When id
// is outside the filter, it walks the unfiltered list.
func (s *Store) Neighbor(ctx context.Context, query, date string, id int64, next bool) (int64, bool, error) {
	updated, err := s.entryUpdatedAt(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	if ok, err := s.matchesFilter(ctx, id, query, date); err != nil {
		return 0, false, err
	} else if !ok {
		query, date = "", ""
	}
	where, args := entryFilter(query, date)
	cond := `(updated_at > ? OR (updated_at = ? AND id > ?))`
	order := ` ORDER BY updated_at ASC, id ASC LIMIT 1`
	if next {
		cond = `(updated_at < ? OR (updated_at = ? AND id < ?))`
		order = ` ORDER BY updated_at DESC, id DESC LIMIT 1`
	}
	args = append(args, updated, updated, id)
	var neighbor int64
	err = s.db.QueryRowContext(ctx, `SELECT id FROM vocab_entries`+whereAnd(where, cond)+order, args...).Scan(&neighbor)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("neighbor entry: %w", err)
	}
	return neighbor, true, nil
}
