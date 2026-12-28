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
	if got := a.SourceURL(" record "); got != srv.URL+"/api/v2/entries/en/record" {
		t.Fatalf("SourceURL = %q", got)
	}
	if a.SourceURL("  ") != "" {
		t.Fatal("empty term should have no source URL")
	}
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
	if a.ID() != "freedict-en" || a.Name() == "" || a.SourceLanguage() != LanguageEnglish || a.TargetLanguage() != LanguageEnglish {
		t.Fatalf("metadata: %q %q %q->%q", a.ID(), a.Name(), a.SourceLanguage(), a.TargetLanguage())
	}
	if !a.Supports(LanguageEnglish, LanguageEnglish) || a.Supports(LanguageChinese, LanguageChinese) {
		t.Fatal("Supports mismatch")
	}
	if DetectLanguage("record") != LanguageEnglish || DetectLanguage("龘") != LanguageChinese || DetectLanguage("a龘") != LanguageChinese || DetectLanguage("123") != "" {
		t.Fatal("DetectLanguage mismatch")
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
	id, name       string
	source, target string
	support        func(fromLang, toLang string) bool
	lookup         func(context.Context, string) (Result, error)
}

func (s *stubAdapter) ID() string   { return s.id }
func (s *stubAdapter) Name() string { return s.name }
func (s *stubAdapter) SourceLanguage() string {
	if s.source == "" {
		return LanguageEnglish
	}
	return s.source
}
func (s *stubAdapter) TargetLanguage() string {
	if s.target == "" {
		return s.source
	}
	return s.target
}
func (s *stubAdapter) Supports(fromLang, toLang string) bool {
	if s.support == nil {
		return false
	}
	return s.support(fromLang, toLang)
}
func (s *stubAdapter) Lookup(ctx context.Context, term string) (Result, error) {
	if s.lookup != nil {
		return s.lookup(ctx, term)
	}
	return Result{}, nil
}
func (s *stubAdapter) SourceURL(term string) string {
	if term == "" {
		return ""
	}
	return "https://example.test/" + s.id + "/" + term
}

func TestRegistry(t *testing.T) {
	en := &stubAdapter{id: "en", name: "English", source: LanguageEnglish, target: LanguageEnglish, support: func(from, to string) bool {
		return from == LanguageEnglish && to == LanguageEnglish
	}}
	zh := &stubAdapter{id: "zh", name: "Chinese", source: LanguageChinese, target: LanguageChinese, support: func(from, to string) bool {
		return from == LanguageChinese && to == LanguageChinese
	}}
	r, err := NewRegistry(en, zh)
	if err != nil {
		t.Fatal(err)
	}
	if got := r.DefaultFor(LanguageEnglish, LanguageEnglish); got != en {
		t.Fatalf("DefaultFor en->en = %v", got)
	}
	if got := r.DefaultFor(LanguageChinese, LanguageChinese); got != zh {
		t.Fatalf("DefaultFor zh->zh = %v", got)
	}
	if got := r.DefaultFor(LanguageEnglish, LanguageChinese); got != en {
		t.Fatalf("DefaultFor fallback source = %v", got)
	}
	if got := r.DefaultFor("", ""); got != en {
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
	if empty.DefaultFor("", "") != nil || len(empty.All()) != 0 {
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
