package controller

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"my-tools/internal/tools/vocab/dictionary"
)

// Store is the SQLite persistence layer for the vocabulary tool.
type Store struct {
	db  *sql.DB
	now func() time.Time
}

// NewStore returns a store using db. Tests may replace now.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db, now: time.Now}
}

const entryColumns = `id, term, phonetic, audio_url, definitions_json, examples_json, adapter_id, looked_up_at, created_at, updated_at`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEntry(row rowScanner) (Entry, error) {
	var (
		e                          Entry
		defsJSON, examplesJS       string
		lookedUp, created, updated int64
	)
	if err := row.Scan(&e.ID, &e.Term, &e.Phonetic, &e.AudioURL, &defsJSON, &examplesJS,
		&e.AdapterID, &lookedUp, &created, &updated); err != nil {
		return Entry{}, err
	}
	defs, err := decodeDefinitions(defsJSON)
	if err != nil {
		return Entry{}, fmt.Errorf("entry %d definitions: %w", e.ID, err)
	}
	examples, err := decodeExamples(examplesJS)
	if err != nil {
		return Entry{}, fmt.Errorf("entry %d examples: %w", e.ID, err)
	}
	e.Definitions = defs
	e.Examples = examples
	e.LookedUpAt = time.UnixMilli(lookedUp)
	e.CreatedAt = time.UnixMilli(created)
	e.UpdatedAt = time.UnixMilli(updated)
	return e, nil
}

func decodeDefinitions(raw string) ([]dictionary.Definition, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, errors.New("empty definitions JSON")
	}
	var defs []dictionary.Definition
	if err := json.Unmarshal([]byte(raw), &defs); err != nil {
		return nil, fmt.Errorf("invalid definitions JSON: %w", err)
	}
	if defs == nil {
		return nil, errors.New("definitions JSON is not an array")
	}
	if len(defs) == 0 {
		return nil, errors.New("definitions JSON is empty")
	}
	out := make([]dictionary.Definition, 0, len(defs))
	for _, d := range defs {
		part := strings.TrimSpace(d.PartOfSpeech)
		meaning := strings.TrimSpace(d.Meaning)
		if meaning == "" {
			return nil, errors.New("definition has empty meaning")
		}
		out = append(out, dictionary.Definition{PartOfSpeech: part, Meaning: meaning})
	}
	return out, nil
}

func decodeExamples(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, errors.New("empty examples JSON")
	}
	var examples []string
	if err := json.Unmarshal([]byte(raw), &examples); err != nil {
		return nil, fmt.Errorf("invalid examples JSON: %w", err)
	}
	if examples == nil {
		return nil, errors.New("examples JSON is not an array")
	}
	out := make([]string, 0, len(examples))
	for _, ex := range examples {
		ex = strings.TrimSpace(ex)
		if ex == "" {
			return nil, errors.New("example is empty")
		}
		out = append(out, ex)
	}
	return out, nil
}

func encodeDefinitions(defs []dictionary.Definition) (string, error) {
	b, err := json.Marshal(defs)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func encodeExamples(examples []string) (string, error) {
	b, err := json.Marshal(examples)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// List returns entries matching query across term, phonetic and JSON fields,
// ordered by updated_at DESC, id DESC.
func (s *Store) List(ctx context.Context, query string) ([]Entry, error) {
	q := strings.TrimSpace(query)
	pattern := "%" + escapeLike(q) + "%"
	rows, err := s.db.QueryContext(ctx, `SELECT `+entryColumns+`
FROM vocab_entries
WHERE ? = ''
   OR term LIKE ? ESCAPE '\'
   OR phonetic LIKE ? ESCAPE '\'
   OR definitions_json LIKE ? ESCAPE '\'
   OR examples_json LIKE ? ESCAPE '\'
ORDER BY updated_at DESC, id DESC`, q, pattern, pattern, pattern, pattern)
	if err != nil {
		return nil, fmt.Errorf("list entries: %w", err)
	}
	defer rows.Close()
	entries := make([]Entry, 0)
	for rows.Next() {
		e, err := scanEntry(rows)
		if err != nil {
			return nil, fmt.Errorf("list entries: %w", err)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list entries: %w", err)
	}
	return entries, nil
}

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

// Get returns one entry or ErrNotFound.
func (s *Store) Get(ctx context.Context, id int64) (Entry, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+entryColumns+` FROM vocab_entries WHERE id = ?`, id)
	e, err := scanEntry(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Entry{}, ErrNotFound
	}
	if err != nil {
		return Entry{}, fmt.Errorf("get entry: %w", err)
	}
	return e, nil
}

// Create inserts a new confirmed snapshot.
func (s *Store) Create(ctx context.Context, entry Entry) (Entry, error) {
	e, err := sanitizeEntry(entry)
	if err != nil {
		return Entry{}, err
	}
	now := s.now()
	if e.LookedUpAt.IsZero() {
		e.LookedUpAt = now
	}
	defsJSON, err := encodeDefinitions(e.Definitions)
	if err != nil {
		return Entry{}, fmt.Errorf("encode definitions: %w", err)
	}
	examplesJSON, err := encodeExamples(e.Examples)
	if err != nil {
		return Entry{}, fmt.Errorf("encode examples: %w", err)
	}
	var created, updated int64
	err = s.db.QueryRowContext(ctx, `INSERT INTO vocab_entries
(term, phonetic, audio_url, definitions_json, examples_json, adapter_id, looked_up_at, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING id, created_at, updated_at`,
		e.Term, e.Phonetic, e.AudioURL, defsJSON, examplesJSON, e.AdapterID,
		e.LookedUpAt.UnixMilli(), now.UnixMilli(), now.UnixMilli(),
	).Scan(&e.ID, &created, &updated)
	if err != nil {
		if isUniqueError(err) {
			return Entry{}, ErrTermExists
		}
		return Entry{}, fmt.Errorf("create entry: %w", err)
	}
	e.CreatedAt = time.UnixMilli(created)
	e.UpdatedAt = time.UnixMilli(updated)
	return e, nil
}

// Update replaces an existing confirmed snapshot or returns ErrNotFound.
func (s *Store) Update(ctx context.Context, entry Entry) (Entry, error) {
	if entry.ID <= 0 {
		return Entry{}, ErrNotFound
	}
	e, err := sanitizeEntry(entry)
	if err != nil {
		return Entry{}, err
	}
	now := s.now()
	if e.LookedUpAt.IsZero() {
		e.LookedUpAt = now
	}
	defsJSON, err := encodeDefinitions(e.Definitions)
	if err != nil {
		return Entry{}, fmt.Errorf("encode definitions: %w", err)
	}
	examplesJSON, err := encodeExamples(e.Examples)
	if err != nil {
		return Entry{}, fmt.Errorf("encode examples: %w", err)
	}
	var created, updated int64
	err = s.db.QueryRowContext(ctx, `UPDATE vocab_entries SET
term = ?, phonetic = ?, audio_url = ?, definitions_json = ?, examples_json = ?,
adapter_id = ?, looked_up_at = ?, updated_at = ?
WHERE id = ?
RETURNING created_at, updated_at`,
		e.Term, e.Phonetic, e.AudioURL, defsJSON, examplesJSON, e.AdapterID,
		e.LookedUpAt.UnixMilli(), now.UnixMilli(), e.ID,
	).Scan(&created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return Entry{}, ErrNotFound
	}
	if err != nil {
		if isUniqueError(err) {
			return Entry{}, ErrTermExists
		}
		return Entry{}, fmt.Errorf("update entry: %w", err)
	}
	e.CreatedAt = time.UnixMilli(created)
	e.UpdatedAt = time.UnixMilli(updated)
	return e, nil
}

// Delete removes one entry or returns ErrNotFound.
func (s *Store) Delete(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM vocab_entries WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete entry: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete entry: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func isUniqueError(err error) bool {
	return strings.Contains(strings.ToLower(err.Error()), "unique constraint failed") ||
		strings.Contains(strings.ToLower(err.Error()), "constraint failed: unique")
}
