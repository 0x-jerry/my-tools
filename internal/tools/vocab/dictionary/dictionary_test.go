package dictionary

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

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
	res := NormalizeResult(" word ", Result{
		Phonetic:    "  f ",
		Definitions: defs,
		Examples:    examples,
	})
	if res.Term != "word" || res.Phonetic != "f" {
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
	en := &stubAdapter{id: "en", name: "English", source: LanguageEnglish, target: LanguageChinese, support: func(from, to string) bool {
		return from == LanguageEnglish && to == LanguageChinese
	}}
	zh := &stubAdapter{id: "zh", name: "Chinese", source: LanguageChinese, target: LanguageChinese, support: func(from, to string) bool {
		return from == LanguageChinese && to == LanguageChinese
	}}
	r, err := NewRegistry(en, zh)
	if err != nil {
		t.Fatal(err)
	}
	if got := r.DefaultFor(LanguageEnglish, LanguageChinese); got != en {
		t.Fatalf("DefaultFor en->zh = %v", got)
	}
	if got := r.DefaultFor(LanguageChinese, LanguageChinese); got != zh {
		t.Fatalf("DefaultFor zh->zh = %v", got)
	}
	if got := r.DefaultFor(LanguageEnglish, LanguageEnglish); got != en {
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
