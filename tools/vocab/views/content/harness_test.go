package content

import (
	"context"
	"database/sql"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/database"
	"my-tools/internal/tool"
	"my-tools/tools/vocab/controller"
	"my-tools/tools/vocab/dictionary"
)

type fakeAdapter struct {
	id        string
	name      string
	source    string
	lookup    func(ctx context.Context, term string) (dictionary.Result, error)
	sourceURL func(term string) string
	calls     atomic.Int32
	mu        sync.Mutex
	queried   []string
}

func (a *fakeAdapter) ID() string   { return a.id }
func (a *fakeAdapter) Name() string { return a.name }
func (a *fakeAdapter) SourceLanguage() string {
	if a.source != "" {
		return a.source
	}
	return dictionary.LanguageEnglish
}
func (a *fakeAdapter) TargetLanguage() string { return dictionary.LanguageEnglish }
func (a *fakeAdapter) Supports(string, string) bool {
	return true
}
func (a *fakeAdapter) Lookup(ctx context.Context, term string) (dictionary.Result, error) {
	a.calls.Add(1)
	a.mu.Lock()
	a.queried = append(a.queried, term)
	a.mu.Unlock()
	if a.lookup != nil {
		return a.lookup(ctx, term)
	}
	return dictionary.Result{
		Term:     term,
		Phonetic: "/" + term + "/",
		Definitions: []dictionary.Definition{
			{PartOfSpeech: "noun", Meaning: a.name + " meaning of " + term},
		},
		Examples: []string{a.name + " example for " + term},
	}, nil
}
func (a *fakeAdapter) SourceURL(term string) string {
	if a.sourceURL != nil {
		return a.sourceURL(term)
	}
	if term == "" {
		return ""
	}
	return "https://example.test/" + a.id + "/" + term
}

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

func openVocabDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(context.Background(), db, "vocab"); err != nil {
		t.Fatal(err)
	}
	return db
}

func countEntries(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM vocab_entries`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func seedVocabEntry(t *testing.T, db *sql.DB, term string, createdAt time.Time) int64 {
	t.Helper()
	store := controller.NewStore(db)
	entry, err := store.Create(context.Background(), controller.Entry{
		Term:     term,
		Phonetic: "/" + term + "/",
		Definitions: []controller.Definition{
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

type fakeHost struct {
	confirm  tool.ConfirmHandler
	audio    tool.AudioPlayer
	settings *appsettings.Controller
}

func (h *fakeHost) Confirm(req tool.ConfirmRequest, fn func()) {
	if h.confirm != nil {
		h.confirm(req, fn)
	}
}
func (h *fakeHost) OpenTool(string, func(tool.Controller)) {}
func (h *fakeHost) Activate()                              {}
func (h *fakeHost) CloseTray()                             {}
func (h *fakeHost) Audio() tool.AudioPlayer                { return h.audio }
func (h *fakeHost) OpenLink(string) bool                   { return false }
func (h *fakeHost) OpenExternal(string) error              { return nil }
func (h *fakeHost) ActionCatalog() tool.ActionCatalog      { return nil }
func (h *fakeHost) Settings() tool.Settings {
	if h.settings == nil {
		return nil
	}
	return h.settings
}
func (h *fakeHost) OpenSettings(string) {}

type vocabPageHarness struct {
	tt      *ui.Tester
	db      *sql.DB
	ctrl    *controller.Controller
	audio   *fakeAudio
	confirm func(title, message string) bool
}

func newVocabPageHarness(t *testing.T, adapters ...dictionary.Adapter) *vocabPageHarness {
	return newVocabPageHarnessWithSeed(t, nil, adapters...)
}

func newVocabPageHarnessWithSeed(t *testing.T, seed func(*sql.DB), adapters ...dictionary.Adapter) *vocabPageHarness {
	return newVocabPageHarnessWithSettings(t, nil, seed, adapters...)
}

func newVocabPageHarnessWithSettings(t *testing.T, settings *appsettings.Controller, seed func(*sql.DB), adapters ...dictionary.Adapter) *vocabPageHarness {
	t.Helper()
	ctx := context.Background()
	db := openVocabDB(t)
	if seed != nil {
		seed(db)
	}
	dictReg, err := dictionary.NewRegistry(adapters...)
	if err != nil {
		t.Fatal(err)
	}
	ctrl, err := controller.NewController(ctx, controller.NewStore(db), dictReg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ctrl.Close() })
	ctrl.SetDebounce(0)

	h := &vocabPageHarness{db: db, ctrl: ctrl, audio: &fakeAudio{}}
	confirm := func(req tool.ConfirmRequest, onConfirm func()) {
		allowed := true
		if h.confirm != nil {
			allowed = h.confirm(req.Title, req.Message)
		}
		if allowed && onConfirm != nil {
			onConfirm()
		}
	}
	host := &fakeHost{confirm: confirm, audio: h.audio, settings: settings}
	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			Vocab(ctrl, host)()
		})
	}
	h.tt = ui.NewTester(view, 1200, 900)
	h.tt.Frame()
	return h
}

func waitUI(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for range 10000 {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
}
