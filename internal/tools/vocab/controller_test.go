package vocab

import (
	"context"
	"database/sql"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"my-tools/internal/data"
	"my-tools/internal/tools/vocab/dictionary"
)

type fakeAdapter struct {
	id, name       string
	source, target string
	support        func(fromLang, toLang string) bool
	lookup         func(context.Context, string) (dictionary.Result, error)
	calls          atomic.Int32
}

func (f *fakeAdapter) ID() string   { return f.id }
func (f *fakeAdapter) Name() string { return f.name }
func (f *fakeAdapter) SourceLanguage() string {
	if f.source == "" {
		return dictionary.LanguageEnglish
	}
	return f.source
}
func (f *fakeAdapter) TargetLanguage() string {
	if f.target == "" {
		return f.SourceLanguage()
	}
	return f.target
}
func (f *fakeAdapter) Supports(fromLang, toLang string) bool {
	if f.support == nil {
		return true
	}
	return f.support(fromLang, toLang)
}
func (f *fakeAdapter) Lookup(ctx context.Context, term string) (dictionary.Result, error) {
	f.calls.Add(1)
	if f.lookup == nil {
		return ResultFor(term, f.id), nil
	}
	return f.lookup(ctx, term)
}
func (f *fakeAdapter) SourceURL(term string) string {
	if term == "" {
		return ""
	}
	return "https://example.test/" + f.id + "/" + term
}

// ResultFor builds a deterministic result for a fake adapter.
func ResultFor(term, source string) dictionary.Result {
	return dictionary.Result{
		Term:     term,
		Phonetic: "p-" + source,
		AudioURL: "https://audio.test/" + term + ".mp3",
		Definitions: []dictionary.Definition{
			{PartOfSpeech: "noun", Meaning: source + " meaning of " + term},
		},
		Examples: []string{source + " example of " + term},
	}
}

func makeAdapters() (*fakeAdapter, *fakeAdapter) {
	en := &fakeAdapter{
		id: "freedict-en", name: "Free Dictionary",
		source: dictionary.LanguageEnglish, target: dictionary.LanguageEnglish,
		support: func(fromLang, toLang string) bool {
			return fromLang == dictionary.LanguageEnglish && toLang == dictionary.LanguageEnglish
		},
	}
	zh := &fakeAdapter{
		id: "wiktionary-zh", name: "Wiktionary",
		source: dictionary.LanguageChinese, target: dictionary.LanguageChinese,
		support: func(fromLang, toLang string) bool {
			return fromLang == dictionary.LanguageChinese && toLang == dictionary.LanguageChinese
		},
	}
	return en, zh
}

func hasHanRunes(s string) bool {
	for _, r := range s {
		if r >= 0x4E00 && r <= 0x9FFF {
			return true
		}
	}
	return false
}

func hasLatinLetters(s string) bool {
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			return true
		}
	}
	return false
}

type testEnv struct {
	ctrl  *Controller
	store *Store
	db    *sql.DB
	mu    sync.Mutex
	now   time.Time
}

func (e *testEnv) Now() time.Time {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.now
}

func (e *testEnv) Advance(d time.Duration) {
	e.mu.Lock()
	e.now = e.now.Add(d)
	e.mu.Unlock()
}

func newTestEnv(t *testing.T, adapters ...dictionary.Adapter) *testEnv {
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
	ctx := context.Background()
	if err := data.Migrate(ctx, db, "vocab"); err != nil {
		t.Fatal(err)
	}
	registry, err := dictionary.NewRegistry(adapters...)
	if err != nil {
		t.Fatal(err)
	}
	env := &testEnv{db: db, now: time.Date(2025, 3, 4, 5, 6, 7, 0, time.UTC)}
	store := NewStore(db)
	store.now = env.Now
	ctrl, err := NewController(ctx, store, registry)
	if err != nil {
		t.Fatal(err)
	}
	ctrl.debounce = 0
	ctrl.now = env.Now
	env.ctrl = ctrl
	env.store = store
	return env
}

func waitState(t *testing.T, c *Controller, cond func(State) bool) State {
	t.Helper()
	ch := make(chan struct{}, 1)
	unwatch := c.Watch(func() {
		select {
		case ch <- struct{}{}:
		default:
		}
	})
	defer unwatch()
	deadline := time.After(3 * time.Second)
	for {
		st := c.State()
		if cond(st) {
			return st
		}
		select {
		case <-ch:
		case <-deadline:
			t.Fatalf("timeout waiting for state; last = %#v", st)
		}
	}
}

func TestControllerDefaultAdapterAndAutoQuery(t *testing.T) {
	en, zh := makeAdapters()
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	init := c.State()
	if init.AdapterID != en.ID() || init.PreviewStatus != PreviewIdle || c.Dirty() || init.CanSave || init.CanDelete {
		t.Fatalf("initial state = %#v dirty=%v", init, c.Dirty())
	}
	if len(init.Adapters) != 2 || init.Adapters[0].Name != en.Name() {
		t.Fatalf("adapters = %#v", init.Adapters)
	}
	c.SetTerm("apple")
	st := waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	if st.AdapterID != en.ID() || st.PreviewAdapterID != en.ID() {
		t.Fatalf("adapter = %q preview adapter = %q", st.AdapterID, st.PreviewAdapterID)
	}
	if st.Preview.Definitions[0].Meaning != "freedict-en meaning of apple" {
		t.Fatalf("preview = %#v", st.Preview)
	}
	if !c.Dirty() || !st.CanSave || st.CanDelete {
		t.Fatalf("state = %#v dirty=%v", st, c.Dirty())
	}
	entries, err := env.store.List(context.Background(), "")
	if err != nil || len(entries) != 0 {
		t.Fatalf("query persisted before save: %#v err=%v", entries, err)
	}

	c.NewDraft()
	st = c.State()
	if c.Dirty() || st.Term != "" || st.PreviewStatus != PreviewIdle || st.CanSave {
		t.Fatalf("after NewDraft = %#v", st)
	}
	c.SetTerm("龘")
	st = waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	if st.AdapterID != zh.ID() || st.Preview.Definitions[0].Meaning != "wiktionary-zh meaning of 龘" {
		t.Fatalf("zh state = %#v", st)
	}
}

func TestControllerPreviewSourceURL(t *testing.T) {
	en, zh := makeAdapters()
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	if got := c.PreviewSourceURL(); got != "" {
		t.Fatalf("idle source URL = %q", got)
	}
	c.SetTerm("apple")
	waitState(t, c, func(s State) bool {
		return s.PreviewStatus == PreviewSuccess && s.PreviewAdapterID == en.ID()
	})
	if got := c.PreviewSourceURL(); got != "https://example.test/freedict-en/apple" {
		t.Fatalf("source URL = %q", got)
	}
}

func TestControllerManualAdapterStays(t *testing.T) {
	en, zh := makeAdapters()
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	c.SetTerm("apple")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	c.SetAdapter(zh.ID())
	st := waitState(t, c, func(s State) bool {
		return s.PreviewStatus == PreviewSuccess && s.PreviewAdapterID == zh.ID()
	})
	if st.Preview.Definitions[0].Meaning != "wiktionary-zh meaning of apple" {
		t.Fatalf("zh preview = %#v", st.Preview)
	}
	c.SetTerm("banana")
	st = waitState(t, c, func(s State) bool {
		return s.PreviewStatus == PreviewSuccess && s.Preview.Term == "banana"
	})
	if st.AdapterID != zh.ID() || st.PreviewAdapterID != zh.ID() {
		t.Fatalf("adapter changed after manual choice: %#v", st)
	}
}

func TestControllerDebounceAndNotifications(t *testing.T) {
	en, zh := makeAdapters()
	release := make(chan struct{})
	started := make(chan struct{}, 1)
	en.lookup = func(ctx context.Context, term string) (dictionary.Result, error) {
		started <- struct{}{}
		<-release
		return ResultFor(term, en.ID()), nil
	}
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	c.debounce = 40 * time.Millisecond
	events := make(chan State, 10)
	unwatch := c.Watch(func() { events <- c.State() })
	defer unwatch()

	c.SetTerm("apple")
	st := <-events
	if st.PreviewStatus != PreviewQuerying || st.PreviewAdapterID != en.ID() {
		t.Fatalf("first notification = %#v", st)
	}
	select {
	case <-started:
		t.Fatal("lookup started before debounce elapsed")
	default:
	}
	close(release)
	st = waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	if st.Preview.Term != "apple" {
		t.Fatalf("timeout state = %#v", st)
	}
}

func TestControllerSwitchingAdapterCancelsAndDropsLateResult(t *testing.T) {
	en, zh := makeAdapters()
	enStarted := make(chan struct{})
	enCanceled := make(chan struct{})
	enRelease := make(chan struct{})
	enReturned := make(chan struct{})
	en.lookup = func(ctx context.Context, term string) (dictionary.Result, error) {
		close(enStarted)
		go func() {
			<-ctx.Done()
			close(enCanceled)
		}()
		<-enRelease
		close(enReturned)
		return ResultFor(term, en.ID()), nil
	}
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	events := make(chan State, 8)
	unwatch := c.Watch(func() { events <- c.State() })
	defer unwatch()

	c.SetTerm("apple")
	<-enStarted
	<-events // querying
	// Switch immediately while the first request is blocked.
	c.SetAdapter(zh.ID())
	st := waitState(t, c, func(s State) bool {
		return s.PreviewStatus == PreviewSuccess && s.PreviewAdapterID == zh.ID()
	})
	if st.Preview.Definitions[0].Meaning != "wiktionary-zh meaning of apple" {
		t.Fatalf("zh preview = %#v", st.Preview)
	}
	<-enCanceled
	close(enRelease)
	<-enReturned
	// The late old result must not replace the zh preview.
	st = c.State()
	if st.PreviewAdapterID != zh.ID() || st.Preview.Definitions[0].Meaning != "wiktionary-zh meaning of apple" {
		t.Fatalf("late result overwrote preview: %#v", st.Preview)
	}
}

func TestControllerConfigureFiltersAdapters(t *testing.T) {
	en, zh := makeAdapters()
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	c.Configure([]string{zh.ID()}, dictionary.LanguageChinese)
	st := c.State()
	if len(st.Adapters) != 1 || st.Adapters[0].ID != zh.ID() || st.AdapterID != zh.ID() {
		t.Fatalf("state after configure = %#v", st)
	}
	c.SetTerm("龘")
	st = waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	if st.PreviewAdapterID != zh.ID() || st.Preview.Definitions[0].Meaning != "wiktionary-zh meaning of 龘" {
		t.Fatalf("lookup after configure = %#v", st)
	}
	c.Configure(nil, "")
	st = c.State()
	if len(st.Adapters) != 2 {
		t.Fatalf("adapters after reset = %#v", st.Adapters)
	}
}

func TestControllerOnlyQueriesEnabledDictionaries(t *testing.T) {
	en, zh := makeAdapters()
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	c.Configure([]string{en.ID()}, dictionary.LanguageEnglish)
	c.SetTerm("apple")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	enCalls := en.calls.Load()

	c.SetAdapter(zh.ID())
	st := c.State()
	if st.AdapterID != en.ID() || st.PreviewAdapterID != en.ID() || zh.calls.Load() != 0 {
		t.Fatalf("disabled adapter queried: state=%#v zhCalls=%d", st, zh.calls.Load())
	}

	c.Configure([]string{}, "")
	st = waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewError })
	if st.PreviewError != "没有启用的词典，请先在设置中启用词典" {
		t.Fatalf("no adapter error = %q", st.PreviewError)
	}
	if en.calls.Load() != enCalls || zh.calls.Load() != 0 {
		t.Fatalf("queries with no enabled dictionaries: en=%d zh=%d", en.calls.Load(), zh.calls.Load())
	}
}
