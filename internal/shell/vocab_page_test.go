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
	"my-tools/internal/dictionary"
	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab"
)

type fakeAdapter struct {
	id      string
	name    string
	lookup  func(ctx context.Context, term string) (dictionary.Result, error)
	calls   atomic.Int32
	mu      sync.Mutex
	queried []string
}

func (a *fakeAdapter) ID() string   { return a.id }
func (a *fakeAdapter) Name() string { return a.name }
func (a *fakeAdapter) Supports(string) bool {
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
	ctrl    *vocab.Controller
	audio   *fakeAudio
	confirm func(title, message string) bool
}

func newVocabHarness(t *testing.T, adapters ...dictionary.Adapter) *vocabHarness {
	return newVocabHarnessWithSeed(t, nil, adapters...)
}

func newVocabHarnessWithSeed(t *testing.T, seed func(*sql.DB), adapters ...dictionary.Adapter) *vocabHarness {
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
	reg, err := tool.NewRegistry(vocab.Tool)
	if err != nil {
		t.Fatal(err)
	}
	h := &vocabHarness{db: db, audio: &fakeAudio{}}
	s := New(reg, tool.Env{
		Ctx:        ctx,
		DB:         func(context.Context) (*sql.DB, error) { return db, nil },
		Dictionary: dictReg,
		Audio:      h.audio,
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
	ctrl, ok := s.opened["vocab"].(*vocab.Controller)
	if !ok {
		t.Fatalf("opened controller is %T", s.opened["vocab"])
	}
	ctrl.SetDebounce(0)
	h.shell, h.tt, h.ctrl = s, tt, ctrl
	return h
}

func TestVocabPageSaveSearchAndDelete(t *testing.T) {
	en := &fakeAdapter{id: "fake-en", name: "Fake EN", lookup: func(_ context.Context, term string) (dictionary.Result, error) {
		return dictionary.Result{
			Term:     term,
			Phonetic: "/ˈæpəl/",
			AudioURL: "https://example.com/apple.mp3",
			Definitions: []dictionary.Definition{
				{PartOfSpeech: "noun", Meaning: "苹果"},
			},
			Examples: []string{"An apple a day."},
		}, nil
	}}
	h := newVocabHarness(t, en)
	h.confirm = func(title, message string) bool { return false }

	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("apple")
	waitUI(t, h.tt, "preview", func() bool {
		return h.ctrl.State().PreviewStatus == vocab.PreviewSuccess &&
			h.tt.HasText("apple") &&
			h.tt.HasText("/ˈæpəl/") &&
			h.tt.HasText("苹果") &&
			h.tt.HasText("An apple a day.")
	})
	if got := countEntries(t, h.db); got != 0 {
		t.Fatalf("saved before confirmation: %d", got)
	}
	if err := h.tt.Click("保存"); err != nil {
		st := h.ctrl.State()
		t.Fatalf("click save: %v (CanSave=%v status=%s)", err, st.CanSave, st.PreviewStatus)
	}
	waitUI(t, h.tt, "saved entry", func() bool {
		return h.ctrl.State().SelectedID != 0 && h.tt.HasText("编辑词条")
	})
	if got := countEntries(t, h.db); got != 1 {
		t.Fatalf("entries = %d", got)
	}
	var term, phonetic, audio, defsJSON, examplesJSON, adapterID string
	if err := h.db.QueryRow(`SELECT term, phonetic, audio_url, definitions_json, examples_json, adapter_id FROM vocab_entries`).
		Scan(&term, &phonetic, &audio, &defsJSON, &examplesJSON, &adapterID); err != nil {
		t.Fatal(err)
	}
	if term != "apple" || phonetic != "/ˈæpəl/" || audio != "https://example.com/apple.mp3" || adapterID != "fake-en" {
		t.Fatalf("stored term=%q phonetic=%q audio=%q adapter=%q", term, phonetic, audio, adapterID)
	}
	if defsJSON == "" || examplesJSON == "" {
		t.Fatalf("stored definitions=%q examples=%q", defsJSON, examplesJSON)
	}

	if err := h.tt.Focus("搜索输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("app")
	waitUI(t, h.tt, "search match", func() bool {
		return h.ctrl.State().Query == "app" && len(h.ctrl.State().Entries) == 1
	})
	h.tt.Type("zzz")
	waitUI(t, h.tt, "search miss", func() bool {
		return h.ctrl.State().Query == "appzzz" && len(h.ctrl.State().Entries) == 0 &&
			h.tt.HasText("没有符合条件的词条，试试其他日期或关键词。")
	})

	// Delete is refused while confirm returns false.
	if err := h.tt.Click("删除"); err != nil {
		t.Fatal(err)
	}
	if got := countEntries(t, h.db); got != 1 {
		t.Fatalf("deleted after declined confirm: %d", got)
	}
	h.confirm = func(title, message string) bool {
		return title == "删除词条"
	}
	if err := h.tt.Click("删除"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "deleted", func() bool {
		return h.ctrl.State().SelectedID == 0 && h.tt.HasText("新增词条")
	})
	if got := countEntries(t, h.db); got != 0 {
		t.Fatalf("entries after delete = %d", got)
	}
}

func TestVocabPageConflictEditAndCancel(t *testing.T) {
	en := &fakeAdapter{id: "fake-en", name: "Fake EN"}
	h := newVocabHarness(t, en)

	saveTerm := func(term string) {
		t.Helper()
		if err := h.tt.Focus("词条输入框"); err != nil {
			t.Fatal(err)
		}
		h.tt.Type(term)
		waitUI(t, h.tt, "preview "+term, func() bool {
			return h.ctrl.State().PreviewStatus == vocab.PreviewSuccess &&
				h.ctrl.State().Preview.Term == term
		})
		if h.ctrl.State().SelectedID == 0 {
			if err := h.tt.Click("保存"); err != nil {
				t.Fatal(err)
			}
		} else {
			if err := h.tt.Click("更新"); err != nil {
				t.Fatal(err)
			}
		}
	}

	saveTerm("apple")
	waitUI(t, h.tt, "apple saved", func() bool { return countEntries(t, h.db) == 1 })

	if err := h.tt.Click("新增"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "new draft", func() bool { return h.ctrl.State().SelectedID == 0 && h.tt.HasText("新增词条") })
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("apple")
	waitUI(t, h.tt, "duplicate preview", func() bool {
		return h.ctrl.State().PreviewStatus == vocab.PreviewSuccess && h.ctrl.State().CanSave
	})
	if err := h.tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "duplicate error", func() bool {
		return h.ctrl.State().Message == "该词已存在" && h.tt.HasText("该词已存在")
	})
	if got := countEntries(t, h.db); got != 1 {
		t.Fatalf("duplicate created, entries = %d", got)
	}

	// Cancel a new draft with input: the page returns to the idle state.
	confirmCalls := 0
	h.confirm = func(string, string) bool {
		confirmCalls++
		return true
	}
	if err := h.tt.Click("重置"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "draft cancelled", func() bool {
		return h.ctrl.State().SelectedID == 0 && h.ctrl.State().Term == "" &&
			h.tt.HasText("新增词条")
	})
	if confirmCalls != 1 {
		t.Fatalf("cancel confirm calls = %d", confirmCalls)
	}

	// Re-open the saved apple and edit it, then cancel the edit.
	h.ctrl.SetQuery("app")
	waitUI(t, h.tt, "list apple", func() bool { return len(h.ctrl.State().Entries) == 1 })
	if err := h.tt.Click("apple"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "apple selected", func() bool {
		return h.ctrl.State().SelectedID != 0 && h.tt.HasText("编辑词条")
	})
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Key(0, ui.KeyEnd)
	h.tt.Type("s")
	waitUI(t, h.tt, "edited preview", func() bool {
		return h.ctrl.State().Term == "apples" &&
			h.ctrl.State().PreviewStatus == vocab.PreviewSuccess &&
			h.ctrl.State().CanSave
	})
	if err := h.tt.Click("重置"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "edit cancelled", func() bool {
		return h.ctrl.State().Term == "apple" &&
			h.ctrl.State().PreviewStatus == vocab.PreviewSuccess &&
			!h.ctrl.Dirty()
	})
	if got := countEntries(t, h.db); got != 1 {
		t.Fatalf("cancel changed entries: %d", got)
	}
	var stored string
	if err := h.db.QueryRow(`SELECT term FROM vocab_entries`).Scan(&stored); err != nil || stored != "apple" {
		t.Fatalf("stored term = %q err=%v", stored, err)
	}
}
