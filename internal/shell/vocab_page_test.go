package shell

import (
	"context"
	"database/sql"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/data"
	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab/controller"
	"my-tools/internal/tools/vocab/dictionary"
	vocabcontent "my-tools/internal/tools/vocab/views/content"
)

type fakeAdapter struct {
	id      string
	name    string
	lookup  func(ctx context.Context, term string) (dictionary.Result, error)
	calls   atomic.Int32
	mu      sync.Mutex
	queried []string
}

func (a *fakeAdapter) ID() string             { return a.id }
func (a *fakeAdapter) Name() string           { return a.name }
func (a *fakeAdapter) SourceLanguage() string { return dictionary.LanguageEnglish }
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
	if term == "" {
		return ""
	}
	return "https://example.test/" + a.id + "/" + term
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
	if err := data.Migrate(context.Background(), db, "vocab"); err != nil {
		t.Fatal(err)
	}
	return db
}

func vocabTestTool(registry *dictionary.Registry) tool.Definition {
	return tool.Definition{
		ID:      "vocab",
		Name:    func() string { return "生词本" },
		Summary: func() string { return "测试用生词本" },
		Open: func(env tool.Env) (tool.Controller, error) {
			db, err := env.DB(env.Ctx)
			if err != nil {
				return nil, err
			}
			if err := data.Migrate(env.Ctx, db, "vocab"); err != nil {
				return nil, err
			}
			return controller.NewController(env.Ctx, controller.NewStore(db), registry)
		},
		ContentView: func(ctrl tool.Controller, confirm tool.ConfirmHandler, audio tool.AudioPlayer) (func(), bool) {
			c, ok := ctrl.(*controller.Controller)
			if !ok {
				return nil, false
			}
			return vocabcontent.Vocab(c, confirm, audio), true
		},
	}
}

func countEntries(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM vocab_entries`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

type vocabHarness struct {
	shell   *Shell
	tt      *ui.Tester
	db      *sql.DB
	ctrl    *controller.Controller
	confirm func(title, message string) bool
}

func newVocabHarness(t *testing.T, adapters ...dictionary.Adapter) *vocabHarness {
	t.Helper()
	ctx := context.Background()
	db := openVocabDB(t)
	dictReg, err := dictionary.NewRegistry(adapters...)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := tool.NewRegistry(vocabTestTool(dictReg))
	if err != nil {
		t.Fatal(err)
	}
	h := &vocabHarness{db: db}
	s := New(reg, tool.Env{
		Ctx: ctx,
		DB:  func(context.Context) (*sql.DB, error) { return db, nil },
	}, nil, nil)
	s.confirm = func(req components.ConfirmRequest, onConfirm func()) {
		allowed := true
		if h.confirm != nil {
			allowed = h.confirm(req.Title, req.Message)
		}
		if allowed && onConfirm != nil {
			onConfirm()
		}
	}
	s.router.Transition = ui.PageNone
	tt := ui.NewTester(s.View(), 1200, 900)
	if err := tt.Click("打开"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("新增词条") && !tt.HasText("编辑词条") {
		t.Fatalf("vocab page did not open: %v", tt.Texts())
	}
	ctrl, ok := s.opened["vocab"].(*controller.Controller)
	if !ok {
		t.Fatalf("opened controller is %T", s.opened["vocab"])
	}
	ctrl.SetDebounce(0)
	h.shell, h.tt, h.ctrl = s, tt, ctrl
	return h
}
