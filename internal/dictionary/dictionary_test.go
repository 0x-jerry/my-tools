package dictionary

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestFreeDictionaryLookup(t *testing.T) {
	fixtureBody := fixture(t, "freedict_en.json")
	var sawUA, sawPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawUA = r.Header.Get("User-Agent")
		sawPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixtureBody)
	}))
	defer srv.Close()

	a := NewFreeDictionary(srv.Client())
	a.baseURL = srv.URL
	res, err := a.Lookup(context.Background(), " record ")
	if err != nil {
		t.Fatal(err)
	}
	if sawPath != "/api/v2/entries/en/record" {
		t.Fatalf("path = %q", sawPath)
	}
	if !strings.Contains(sawUA, "MyTools") {
		t.Fatalf("user agent = %q", sawUA)
	}
	if res.Term != "record" {
		t.Fatalf("Term = %q", res.Term)
	}
	if res.Phonetic != "/ˈrekɔːd/" {
		t.Fatalf("Phonetic = %q", res.Phonetic)
	}
	if res.AudioURL != "https://ssl.gstatic.com/audio/record.mp3" {
		t.Fatalf("AudioURL = %q", res.AudioURL)
	}
	if len(res.Definitions) != 3 {
		t.Fatalf("definitions = %#v", res.Definitions)
	}
	if res.Definitions[0].PartOfSpeech != "noun" || res.Definitions[0].Meaning != "a written account" {
		t.Fatalf("first definition = %#v", res.Definitions[0])
	}
	if res.Definitions[1].Meaning != "the best achievement" || res.Definitions[2].PartOfSpeech != "verb" {
		t.Fatalf("definitions = %#v", res.Definitions)
	}
	if len(res.Examples) != 2 || res.Examples[0] != "keep a record" || res.Examples[1] != "record the meeting" {
		t.Fatalf("examples = %#v", res.Examples)
	}
	if a.ID() != "freedict-en" || a.Name() == "" {
		t.Fatalf("metadata: %q %q", a.ID(), a.Name())
	}
	if !a.Supports("record") || a.Supports("龘") || a.Supports("a龘") {
		t.Fatal("Supports mismatch")
	}
}

func TestFreeDictionaryHTTPAndParseErrors(t *testing.T) {
	cases := []struct {
		name    string
		handler http.HandlerFunc
		wantErr error
	}{
		{
			name: "404 not found",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.NotFound(w, r)
			},
			wantErr: ErrNotFound,
		},
		{
			name: "500",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "boom", http.StatusInternalServerError)
			},
		},
		{
			name: "bad json",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, `{not json`)
			},
		},
		{
			name: "empty list",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, `[]`)
			},
			wantErr: ErrNotFound,
		},
		{
			name: "too large",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(strings.Repeat("x", maxResponseBytes+10)))
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(tc.handler)
			defer srv.Close()
			a := NewFreeDictionary(srv.Client())
			a.baseURL = srv.URL
			_, err := a.Lookup(context.Background(), "record")
			if err == nil {
				t.Fatal("expected error")
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestAdapterContextCancellation(t *testing.T) {
	started := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	}))
	defer srv.Close()
	a := NewFreeDictionary(srv.Client())
	a.baseURL = srv.URL
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		_, err := a.Lookup(ctx, "record")
		errCh <- err
	}()
	<-started
	cancel()
	err := <-errCh
	if err == nil {
		t.Fatal("expected cancellation error")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestWiktionaryLookup(t *testing.T) {
	fixtureBody := fixture(t, "wiktionary_zh.json")
	var query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixtureBody)
	}))
	defer srv.Close()
	a := NewWiktionaryZH(srv.Client())
	a.baseURL = srv.URL
	res, err := a.Lookup(context.Background(), " 龘 ")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"action=parse", "page=%E9%BE%98", "prop=text", "format=json"} {
		if !strings.Contains(query, want) {
			t.Fatalf("query %q missing %q", query, want)
		}
	}
	if res.Term != "龘" || res.Phonetic != "dá, tà" {
		t.Fatalf("result = %#v", res)
	}
	if len(res.Definitions) != 1 || res.Definitions[0].Meaning != "龍騰飛的樣子。" {
		t.Fatalf("definitions = %#v", res.Definitions)
	}
	if len(res.Examples) != 1 || res.Examples[0] != "龘龘，龍騰飛貌。" {
		t.Fatalf("examples = %#v", res.Examples)
	}
	if a.ID() != "wiktionary-zh" || a.Name() == "" || !a.Supports("龘") || a.Supports("record") {
		t.Fatalf("metadata/supports mismatch: %q %q", a.ID(), a.Name())
	}
}

func TestWiktionaryErrors(t *testing.T) {
	cases := []struct {
		name    string
		fixture string
		body    string
		status  int
		wantErr error
	}{
		{name: "missing page", fixture: "wiktionary_missing.json", wantErr: ErrNotFound},
		{name: "unknown structure", fixture: "wiktionary_unknown.json"},
		{name: "bad json", body: `{"parse":`, status: 200},
		{name: "server error", body: "boom", status: 500},
		{name: "missing parse", body: `{}`, status: 200},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := []byte(tc.body)
			status := tc.status
			if tc.fixture != "" {
				body = fixture(t, tc.fixture)
			}
			if status == 0 {
				status = 200
			}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				_, _ = w.Write(body)
			}))
			defer srv.Close()
			a := NewWiktionaryZH(srv.Client())
			a.baseURL = srv.URL
			_, err := a.Lookup(context.Background(), "龘")
			if err == nil {
				t.Fatal("expected error")
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestNormalizeResult(t *testing.T) {
	defs := make([]Definition, 0, 70)
	for i := 0; i < 70; i++ {
		defs = append(defs, Definition{PartOfSpeech: "n", Meaning: fmt.Sprintf("m%d", i)})
	}
	defs = append([]Definition{
		{PartOfSpeech: " n ", Meaning: " m0 "},
		{PartOfSpeech: "", Meaning: "  "},
	}, defs...)
	examples := make([]string, 0, 70)
	for i := 0; i < 70; i++ {
		examples = append(examples, fmt.Sprintf("e%d", i))
	}
	examples = append([]string{" e0 ", "", "e0"}, examples...)
	res := normalizeResult(" word ", Result{
		Phonetic:    "  f ",
		AudioURL:    "//cdn.example/a.mp3",
		Definitions: defs,
		Examples:    examples,
	})
	if res.Term != "word" || res.Phonetic != "f" || res.AudioURL != "https://cdn.example/a.mp3" {
		t.Fatalf("basic fields = %#v", res)
	}
	if len(res.Definitions) != maxDefinitions {
		t.Fatalf("definitions len = %d", len(res.Definitions))
	}
	if res.Definitions[0].PartOfSpeech != "n" || res.Definitions[0].Meaning != "m0" || res.Definitions[1].Meaning != "m1" {
		t.Fatalf("unexpected definitions: %#v", res.Definitions[:3])
	}
	seen := map[string]bool{}
	for _, d := range res.Definitions {
		if seen[d.Meaning] {
			t.Fatalf("duplicate definition %q", d.Meaning)
		}
		seen[d.Meaning] = true
		if d.Meaning == "" || d.PartOfSpeech != strings.TrimSpace(d.PartOfSpeech) {
			t.Fatalf("unclean definition %#v", d)
		}
	}
	if len(res.Examples) != maxExamples {
		t.Fatalf("examples len = %d", len(res.Examples))
	}
	seenEx := map[string]bool{}
	for _, ex := range res.Examples {
		if seenEx[ex] || ex == "" {
			t.Fatalf("unclean example %q", ex)
		}
		seenEx[ex] = true
	}
}

type stubAdapter struct {
	id, name string
	support  func(string) bool
	lookup   func(context.Context, string) (Result, error)
}

func (s *stubAdapter) ID() string   { return s.id }
func (s *stubAdapter) Name() string { return s.name }
func (s *stubAdapter) Supports(term string) bool {
	if s.support == nil {
		return false
	}
	return s.support(term)
}
func (s *stubAdapter) Lookup(ctx context.Context, term string) (Result, error) {
	if s.lookup != nil {
		return s.lookup(ctx, term)
	}
	return Result{}, nil
}

func TestRegistry(t *testing.T) {
	en := &stubAdapter{id: "en", name: "English", support: func(s string) bool { return hasLatin(s) && !hasHan(s) }}
	zh := &stubAdapter{id: "zh", name: "Chinese", support: func(s string) bool { return hasHan(s) }}
	r, err := NewRegistry(en, zh)
	if err != nil {
		t.Fatal(err)
	}
	if got := r.DefaultFor("apple"); got != en {
		t.Fatalf("DefaultFor apple = %v", got)
	}
	if got := r.DefaultFor("龘"); got != zh {
		t.Fatalf("DefaultFor 龘 = %v", got)
	}
	if got := r.DefaultFor("a龘"); got != zh {
		t.Fatalf("DefaultFor mixed = %v", got)
	}
	if got := r.DefaultFor("123"); got != en {
		t.Fatalf("fallback = %v", got)
	}
	if got, ok := r.Lookup("zh"); !ok || got != zh {
		t.Fatalf("Lookup zh = %v %v", got, ok)
	}
	all := r.All()
	all[0] = zh
	if r.All()[0] != en {
		t.Fatal("All did not return a copy")
	}
	if _, ok := r.Lookup("missing"); ok {
		t.Fatal("found missing adapter")
	}
	empty, err := NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	if empty.DefaultFor("x") != nil || len(empty.All()) != 0 {
		t.Fatal("empty registry mismatch")
	}
	if _, err := NewRegistry(nil); err == nil {
		t.Fatal("nil adapter accepted")
	}
	if _, err := NewRegistry(&stubAdapter{id: "Bad", name: "x"}); err == nil {
		t.Fatal("bad ID accepted")
	}
	if _, err := NewRegistry(&stubAdapter{id: "ok", name: ""}); err == nil {
		t.Fatal("empty name accepted")
	}
	if _, err := NewRegistry(&stubAdapter{id: "dup", name: "a"}, &stubAdapter{id: "dup", name: "b"}); err == nil {
		t.Fatal("duplicate ID accepted")
	}
}

func TestRegistryExplicitSwitchAndCancellation(t *testing.T) {
	started := make(chan struct{})
	blocking := &stubAdapter{
		id: "fake", name: "Fake",
		lookup: func(ctx context.Context, term string) (Result, error) {
			close(started)
			<-ctx.Done()
			return Result{}, ctx.Err()
		},
	}
	r, err := NewRegistry(blocking)
	if err != nil {
		t.Fatal(err)
	}
	a, ok := r.Lookup("fake")
	if !ok {
		t.Fatal("missing")
	}
	ctx, cancel := context.WithCancel(context.Background())
	ch := make(chan error, 1)
	go func() {
		_, err := a.Lookup(ctx, "x")
		ch <- err
	}()
	<-started
	cancel()
	if err := <-ch; !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
}
