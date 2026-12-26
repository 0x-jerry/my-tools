package shell

import (
	"context"
	"database/sql"
	"strings"
	"sync"
	"testing"
	"time"

	"my-tools/internal/tools/vocab"
)

type fakeAudio struct {
	mu        sync.Mutex
	calls     int
	urls      []string
	err       error
	errPrefix string
}

func (f *fakeAudio) Play(_ context.Context, rawURL string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.urls = append(f.urls, rawURL)
	if f.err != nil && (f.errPrefix == "" || strings.HasPrefix(rawURL, f.errPrefix)) {
		return f.err
	}
	return nil
}

func (f *fakeAudio) setError(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
	f.errPrefix = ""
}

func (f *fakeAudio) setErrorFor(prefix string, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
	f.errPrefix = prefix
}

func (f *fakeAudio) snapshot() (int, []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls, append([]string(nil), f.urls...)
}

func seedVocabEntry(t *testing.T, db *sql.DB, term string, createdAt time.Time) int64 {
	t.Helper()
	store := vocab.NewStore(db)
	entry, err := store.Create(context.Background(), vocab.Entry{
		Term:     term,
		Phonetic: "/" + term + "/",
		Definitions: []vocab.Definition{
			{PartOfSpeech: "noun", Meaning: "meaning of " + term},
		},
		Examples:   []string{"example of " + term},
		AdapterID:  "fake-en",
		LookedUpAt: createdAt,
	})
	if err != nil {
		t.Fatal(err)
	}
	ms := createdAt.UnixMilli()
	if _, err := db.Exec(`UPDATE vocab_entries SET created_at = ?, updated_at = ? WHERE id = ?`, ms, ms, entry.ID); err != nil {
		t.Fatal(err)
	}
	return entry.ID
}

func testDateKey(t time.Time) string {
	return t.Local().Format("2006-01-02")
}
