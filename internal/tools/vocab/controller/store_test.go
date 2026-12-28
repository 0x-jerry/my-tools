package controller

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"my-tools/internal/data"
	"my-tools/internal/tools/vocab/dictionary"
)

func openStoreDB(t *testing.T) (*sql.DB, *Store) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}
	if err := data.Migrate(context.Background(), db, "vocab"); err != nil {
		t.Fatal(err)
	}
	store := NewStore(db)
	now := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	store.now = func() time.Time { return now }
	return db, store
}

func sampleEntry(term, adapter string) Entry {
	return Entry{
		Term:     term,
		Phonetic: "/" + term + "/",
		AudioURL: "https://example.test/" + term + ".mp3",
		Definitions: []dictionary.Definition{
			{PartOfSpeech: "noun", Meaning: "meaning of " + term},
		},
		Examples:  []string{"example of " + term},
		AdapterID: adapter,
	}
}

func TestStoreCRUDAndJSONRoundTrip(t *testing.T) {
	ctx := context.Background()
	_, store := openStoreDB(t)
	now := store.now()

	first, err := store.Create(ctx, Entry{
		Term:     "  apple  ",
		Phonetic: " /ˈæpəl/ ",
		AudioURL: " https://example.test/apple.mp3 ",
		Definitions: []dictionary.Definition{
			{PartOfSpeech: " noun ", Meaning: " a fruit "},
			{PartOfSpeech: "noun", Meaning: "a fruit"},
			{PartOfSpeech: "", Meaning: " "},
		},
		Examples:  []string{" an apple ", "an apple", " "},
		AdapterID: " cambridge-en-zh ",
	})
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == 0 || first.Term != "apple" || first.Phonetic != "/ˈæpəl/" ||
		first.AudioURL != "https://example.test/apple.mp3" || first.AdapterID != "cambridge-en-zh" {
		t.Fatalf("created = %#v", first)
	}
	if len(first.Definitions) != 1 || first.Definitions[0].Meaning != "a fruit" {
		t.Fatalf("definitions = %#v", first.Definitions)
	}
	if len(first.Examples) != 1 || first.Examples[0] != "an apple" {
		t.Fatalf("examples = %#v", first.Examples)
	}
	if !first.CreatedAt.Equal(now) || !first.UpdatedAt.Equal(now) || !first.LookedUpAt.Equal(now) {
		t.Fatalf("timestamps = %v %v %v", first.CreatedAt, first.UpdatedAt, first.LookedUpAt)
	}

	got, err := store.Get(ctx, first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Term != "apple" || len(got.Definitions) != 1 || len(got.Examples) != 1 {
		t.Fatalf("get = %#v", got)
	}

	store.now = func() time.Time { return now.Add(2 * time.Hour) }
	second, err := store.Create(ctx, sampleEntry("banana", "cambridge-en-zh"))
	if err != nil {
		t.Fatal(err)
	}
	list, err := store.List(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].ID != second.ID || list[1].ID != first.ID {
		t.Fatalf("ordering = %#v", list)
	}

	store.now = func() time.Time { return now.Add(3 * time.Hour) }
	updated := first
	updated.Phonetic = "/ˈeɪpəl/"
	updated.Definitions = []dictionary.Definition{{PartOfSpeech: "verb", Meaning: "to apple"}}
	updated.Examples = []string{"new example"}
	updated, err = store.Update(ctx, updated)
	if err != nil {
		t.Fatal(err)
	}
	if !updated.CreatedAt.Equal(first.CreatedAt) || !updated.UpdatedAt.Equal(now.Add(3*time.Hour)) {
		t.Fatalf("update timestamps = %v %v", updated.CreatedAt, updated.UpdatedAt)
	}
	if updated.Phonetic != "/ˈeɪpəl/" || updated.Definitions[0].Meaning != "to apple" {
		t.Fatalf("updated = %#v", updated)
	}
	list, _ = store.List(ctx, "")
	if list[0].ID != first.ID {
		t.Fatalf("updated not first: %#v", list)
	}
	if err := store.Delete(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(ctx, first.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("get deleted err = %v", err)
	}
	if err := store.Delete(ctx, first.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("delete again err = %v", err)
	}
	missing := updated
	missing.ID = 9999
	if _, err := store.Update(ctx, missing); !errors.Is(err, ErrNotFound) {
		t.Fatalf("update missing err = %v", err)
	}
}

func TestStoreUniqueAndValidation(t *testing.T) {
	ctx := context.Background()
	db, store := openStoreDB(t)
	apple, err := store.Create(ctx, sampleEntry("Apple", "en"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Create(ctx, sampleEntry("apple", "en")); !errors.Is(err, ErrTermExists) {
		t.Fatalf("duplicate create err = %v", err)
	}
	banana, err := store.Create(ctx, sampleEntry("banana", "en"))
	if err != nil {
		t.Fatal(err)
	}
	conflict := banana
	conflict.Term = "APPLE"
	if _, err := store.Update(ctx, conflict); !errors.Is(err, ErrTermExists) {
		t.Fatalf("conflict update err = %v", err)
	}
	got, err := store.Get(ctx, apple.ID)
	if err != nil || got.Term != "Apple" {
		t.Fatalf("apple changed: %#v %v", got, err)
	}

	for _, term := range []string{"", "   ", "\u3000"} {
		if _, err := store.Create(ctx, sampleEntry(term, "en")); !errors.Is(err, ErrEmptyTerm) {
			t.Fatalf("term %q err = %v", term, err)
		}
	}
	long := strings.Repeat("𠮷", 200)
	if _, err := store.Create(ctx, Entry{Term: long, AdapterID: "en", Definitions: []dictionary.Definition{{Meaning: "ok"}}}); err != nil {
		t.Fatalf("200 runes rejected: %v", err)
	}
	if _, err := store.Create(ctx, Entry{Term: long + "𠮷", AdapterID: "en", Definitions: []dictionary.Definition{{Meaning: "ok"}}}); !errors.Is(err, ErrTermTooLong) {
		t.Fatalf("201 runes err = %v", err)
	}
	noDefs := sampleEntry("nodefs", "en")
	noDefs.Definitions = []dictionary.Definition{{PartOfSpeech: "n", Meaning: " "}}
	if _, err := store.Create(ctx, noDefs); !errors.Is(err, ErrNoDefinitions) {
		t.Fatalf("no defs err = %v", err)
	}
	noAdapter := sampleEntry("noadapter", "")
	if _, err := store.Create(ctx, noAdapter); !errors.Is(err, ErrInvalidEntry) {
		t.Fatalf("no adapter err = %v", err)
	}
	_ = db
}

func TestStoreSearchEscapesAndFields(t *testing.T) {
	ctx := context.Background()
	_, store := openStoreDB(t)
	entries := []Entry{
		sampleEntry("100%", "en"),
		sampleEntry("under_score", "en"),
		{Term: `back\slash`, AdapterID: "en", Phonetic: "读音", Definitions: []dictionary.Definition{{Meaning: "Apple meaning"}}},
		{Term: "龘", AdapterID: "zh", Definitions: []dictionary.Definition{{Meaning: "龍騰飛的樣子"}}, Examples: []string{"龘龘，龍騰飛貌"}},
	}
	for _, e := range entries {
		if _, err := store.Create(ctx, e); err != nil {
			t.Fatalf("create %q: %v", e.Term, err)
		}
	}
	check := func(query string, want []string) {
		t.Helper()
		list, err := store.List(ctx, query)
		if err != nil {
			t.Fatal(err)
		}
		if len(list) != len(want) {
			t.Fatalf("query %q: got %d entries %#v, want %v", query, len(list), list, want)
		}
		seen := map[string]bool{}
		for _, e := range list {
			seen[e.Term] = true
		}
		for _, term := range want {
			if !seen[term] {
				t.Fatalf("query %q: missing %q in %#v", query, term, list)
			}
		}
	}
	check("%", []string{"100%"})
	check("_", []string{"under_score"})
	check(`\`, []string{`back\slash`})
	check("APPLE", []string{`back\slash`})
	check("读音", []string{`back\slash`})
	check("龍騰", []string{"龘"})
	check("100", []string{"100%"})
	check("", []string{"100%", "under_score", `back\slash`, "龘"})
}

func TestStoreRejectsBadJSON(t *testing.T) {
	ctx := context.Background()
	db, store := openStoreDB(t)
	cases := []struct {
		name string
		defs string
		ex   string
	}{
		{"bad definitions", "{", "[]"},
		{"null definitions", "null", "[]"},
		{"empty definitions", "[]", "[]"},
		{"missing meaning", `[{"PartOfSpeech":"n","Meaning":" "}]`, "[]"},
		{"bad examples", "[]", "{"},
		{"null examples", `[{"PartOfSpeech":"n","Meaning":"m"}]`, "null"},
		{"empty example", `[{"PartOfSpeech":"n","Meaning":"m"}]`, `[""]`},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := db.ExecContext(ctx, `INSERT INTO vocab_entries
(term, definitions_json, examples_json, adapter_id, looked_up_at, created_at, updated_at)
VALUES (?, ?, ?, 'en', 1, 1, 1)`, tc.name+string(rune('a'+i)), tc.defs, tc.ex)
			if err != nil {
				t.Fatal(err)
			}
			id := int64(i + 1)
			if _, err := store.Get(ctx, id); err == nil {
				t.Fatal("expected decode error")
			}
			if _, err := store.List(ctx, ""); err == nil {
				t.Fatal("expected list decode error")
			}
		})
	}
}
