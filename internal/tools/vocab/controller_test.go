package vocab

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"my-tools/internal/data"
	"my-tools/internal/dictionary"
)

type fakeAdapter struct {
	id, name string
	support  func(string) bool
	lookup   func(context.Context, string) (dictionary.Result, error)
	calls    atomic.Int32
}

func (f *fakeAdapter) ID() string   { return f.id }
func (f *fakeAdapter) Name() string { return f.name }
func (f *fakeAdapter) Supports(term string) bool {
	if f.support == nil {
		return true
	}
	return f.support(term)
}
func (f *fakeAdapter) Lookup(ctx context.Context, term string) (dictionary.Result, error) {
	f.calls.Add(1)
	if f.lookup == nil {
		return ResultFor(term, f.id), nil
	}
	return f.lookup(ctx, term)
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
		support: func(term string) bool {
			return hasLatinLetters(term) && !hasHanRunes(term)
		},
	}
	zh := &fakeAdapter{
		id: "wiktionary-zh", name: "Wiktionary",
		support: func(term string) bool { return hasHanRunes(term) },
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

func TestControllerPreviewStatesAndValidation(t *testing.T) {
	en, zh := makeAdapters()
	en.lookup = func(ctx context.Context, term string) (dictionary.Result, error) {
		switch term {
		case "missing":
			return dictionary.Result{}, dictionary.ErrNotFound
		case "broken":
			return dictionary.Result{}, errors.New("network down")
		default:
			return ResultFor(term, en.ID()), nil
		}
	}
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	c.SetTerm("missing")
	st := waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewNotFound })
	if len(st.Preview.Definitions) != 0 || st.CanSave || !c.Dirty() {
		t.Fatalf("notfound state = %#v", st)
	}
	c.SetTerm("broken")
	st = waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewError })
	if !strings.Contains(st.PreviewError, en.Name()) || !strings.Contains(st.PreviewError, "network down") {
		t.Fatalf("error = %q", st.PreviewError)
	}
	if len(st.Preview.Definitions) != 0 || st.CanSave {
		t.Fatalf("error state = %#v", st)
	}
	callsBefore := en.calls.Load()
	c.SetTerm("   ")
	st = waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewIdle })
	if st.CanRequery || st.CanSave || st.Term != "   " {
		t.Fatalf("empty term state = %#v", st)
	}
	c.SetTerm(strings.Repeat("龘", 201))
	st = waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewError })
	if !strings.Contains(st.PreviewError, "200") || st.CanRequery || st.CanSave {
		t.Fatalf("long term state = %#v", st)
	}
	if en.calls.Load() != callsBefore {
		t.Fatal("invalid terms triggered adapter calls")
	}
	c.SetTerm("ok")
	st = waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	if !st.CanSave || st.Preview.Term != "ok" {
		t.Fatalf("success state = %#v", st)
	}
}

func TestControllerSaveCancelUpdateDelete(t *testing.T) {
	en, zh := makeAdapters()
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	ctx := context.Background()

	c.SetTerm("apple")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	saved, err := c.Save()
	if err != nil {
		t.Fatal(err)
	}
	if saved.ID == 0 || saved.Term != "apple" || !c.State().CanDelete || c.Dirty() || c.State().CanSave {
		t.Fatalf("saved=%#v state=%#v dirty=%v", saved, c.State(), c.Dirty())
	}
	entries, err := env.store.List(ctx, "")
	if err != nil || len(entries) != 1 || entries[0].Term != "apple" {
		t.Fatalf("entries = %#v err=%v", entries, err)
	}

	// Edit, then cancel: baseline restored, DB unchanged.
	c.SetTerm("apply")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess && s.Preview.Term == "apply" })
	if !c.Dirty() || !c.State().CanSave {
		t.Fatalf("edited state not saveable: %#v", c.State())
	}
	c.CancelEdit()
	st := c.State()
	if c.Dirty() || st.Term != "apple" || st.Preview.Term != "apple" || st.Preview.Definitions[0].Meaning != ResultFor("apple", en.ID()).Definitions[0].Meaning {
		t.Fatalf("after cancel = %#v dirty=%v", st, c.Dirty())
	}
	got, err := env.store.Get(ctx, saved.ID)
	if err != nil || got.Term != "apple" || got.UpdatedAt != saved.UpdatedAt {
		t.Fatalf("cancel changed DB: %#v %v", got, err)
	}

	// Edit and update: same ID, created_at preserved, updated_at advances.
	env.Advance(time.Hour)
	c.SetTerm("apply")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess && s.Preview.Term == "apply" })
	updated, err := c.Save()
	if err != nil {
		t.Fatal(err)
	}
	if updated.ID != saved.ID || updated.Term != "apply" {
		t.Fatalf("updated = %#v", updated)
	}
	if !updated.CreatedAt.Equal(saved.CreatedAt) || !updated.UpdatedAt.After(saved.UpdatedAt) {
		t.Fatalf("timestamps old=%v new=%v", saved, updated)
	}
	if c.Dirty() {
		t.Fatal("dirty after update")
	}

	// Save another entry, then delete the selected one.
	env.Advance(time.Hour)
	c.NewDraft()
	c.SetTerm("banana")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess && s.Preview.Term == "banana" })
	banana, err := c.Save()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.SelectEntry(updated.ID); err != nil {
		t.Fatal(err)
	}
	if !c.State().CanDelete {
		t.Fatalf("selected state = %#v", c.State())
	}
	if err := c.DeleteSelected(); err != nil {
		t.Fatal(err)
	}
	st = c.State()
	if st.SelectedID != 0 || st.Term != "" || st.PreviewStatus != PreviewIdle || c.Dirty() || st.CanDelete {
		t.Fatalf("after delete = %#v dirty=%v", st, c.Dirty())
	}
	entries, _ = env.store.List(ctx, "")
	if len(entries) != 1 || entries[0].ID != banana.ID {
		t.Fatalf("entries after delete = %#v", entries)
	}
	if err := c.DeleteSelected(); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete err = %v", err)
	}
}

func TestControllerUniqueConflictKeepsForm(t *testing.T) {
	en, zh := makeAdapters()
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	c.SetTerm("apple")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	first, err := c.Save()
	if err != nil {
		t.Fatal(err)
	}
	c.NewDraft()
	c.SetTerm("apple")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	if _, err := c.Save(); !errors.Is(err, ErrTermExists) {
		t.Fatalf("conflict err = %v", err)
	}
	st := c.State()
	if !strings.Contains(st.Message, "该词已存在") || st.Term != "apple" || st.PreviewStatus != PreviewSuccess || st.SelectedID != 0 {
		t.Fatalf("form not kept: %#v", st)
	}
	entries, _ := env.store.List(context.Background(), "")
	if len(entries) != 1 || entries[0].ID != first.ID {
		t.Fatalf("entries after conflict = %#v", entries)
	}
	got, err := env.store.Get(context.Background(), first.ID)
	if err != nil || got.Term != "apple" || got.UpdatedAt != first.UpdatedAt {
		t.Fatalf("original overwritten: %#v %v", got, err)
	}
}

func TestControllerSearchAndSaveClearsFilter(t *testing.T) {
	en, zh := makeAdapters()
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	c.SetTerm("apple")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	if _, err := c.Save(); err != nil {
		t.Fatal(err)
	}
	c.NewDraft()
	c.SetTerm("banana")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	if _, err := c.Save(); err != nil {
		t.Fatal(err)
	}

	c.SetQuery("apple")
	st := c.State()
	if st.Query != "apple" || len(st.Entries) != 1 || st.Entries[0].Term != "apple" {
		t.Fatalf("search state = %#v", st)
	}
	// Selecting the same row does not reset edits.
	if err := c.SelectEntry(st.Entries[0].ID); err != nil {
		t.Fatal(err)
	}
	c.SetTerm("pear")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess && s.Preview.Term == "pear" })
	if err := c.SelectEntry(st.Entries[0].ID); err != nil {
		t.Fatal(err)
	}
	if c.State().Term != "pear" {
		t.Fatalf("same-row selection reset form: %#v", c.State())
	}
	if _, err := c.Save(); err != nil {
		t.Fatal(err)
	}
	// The updated entry no longer matches "apple", so the search clears.
	st = c.State()
	if st.Query != "" || len(st.Entries) != 2 || st.SelectedID == 0 {
		t.Fatalf("after filtered update save = %#v", st)
	}
}

func TestControllerDirtyTransitionsAndWatchCleanup(t *testing.T) {
	en, zh := makeAdapters()
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	if c.Dirty() {
		t.Fatal("new controller dirty")
	}
	c.SetTerm("apple")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	if !c.Dirty() {
		t.Fatal("new draft with preview not dirty")
	}
	c.CancelEdit()
	if c.Dirty() || c.State().Term != "" || c.State().PreviewStatus != PreviewIdle {
		t.Fatalf("cancel new draft = %#v", c.State())
	}

	c.SetTerm("apple")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	if _, err := c.Save(); err != nil {
		t.Fatal(err)
	}
	if c.Dirty() {
		t.Fatal("saved state dirty")
	}
	en.lookup = func(ctx context.Context, term string) (dictionary.Result, error) {
		res := ResultFor(term, en.ID())
		res.Definitions[0].Meaning = "changed meaning"
		return res, nil
	}
	c.Requery()
	st := waitState(t, c, func(s State) bool {
		return s.PreviewStatus == PreviewSuccess && s.Preview.Definitions[0].Meaning == "changed meaning"
	})
	if !c.Dirty() || !st.CanSave {
		t.Fatalf("changed requery not dirty/saveable: %#v dirty=%v", st, c.Dirty())
	}
	c.CancelEdit()
	if c.Dirty() || c.State().Preview.Definitions[0].Meaning != "freedict-en meaning of apple" {
		t.Fatalf("cancel after requery = %#v", c.State())
	}

	var notifications atomic.Int32
	unwatch := c.Watch(func() { notifications.Add(1) })
	c.SetQuery("a")
	if notifications.Load() != 1 {
		t.Fatalf("SetQuery notifications = %d", notifications.Load())
	}
	unwatch()
	c.SetQuery("")
	if notifications.Load() != 1 {
		t.Fatal("unwatched callback still ran")
	}
}
