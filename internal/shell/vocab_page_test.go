package shell

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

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
	reg, err := tool.NewRegistry(vocab.Tool)
	if err != nil {
		t.Fatal(err)
	}
	h := &vocabHarness{db: db}
	s := New(reg, tool.Env{
		Ctx:        ctx,
		DB:         func(context.Context) (*sql.DB, error) { return db, nil },
		Dictionary: dictReg,
	}, func(title, message string) bool {
		if h.confirm != nil {
			return h.confirm(title, message)
		}
		return true
	})
	s.router.Transition = ui.PageNone
	tt := ui.NewTester(s.View(), 1200, 900)
	if err := tt.Click("打开"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("新增词条") {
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
			h.tt.HasText("还没有词条，输入一个词开始查询。")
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
	if err := h.tt.Click("取消"); err != nil {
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
	if err := h.tt.Click("取消"); err != nil {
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

func TestVocabPageAdapterSwitchDropsLateResult(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	enDone := make(chan struct{})
	var startOnce sync.Once
	en := &fakeAdapter{id: "fake-en", name: "Fake EN", lookup: func(ctx context.Context, term string) (dictionary.Result, error) {
		startOnce.Do(func() { close(started) })
		<-release
		close(enDone)
		return dictionary.Result{
			Term:        term,
			Definitions: []dictionary.Definition{{Meaning: "late en result"}},
		}, nil
	}}
	zh := &fakeAdapter{id: "fake-zh", name: "Fake ZH", lookup: func(_ context.Context, term string) (dictionary.Result, error) {
		return dictionary.Result{
			Term:        term,
			Definitions: []dictionary.Definition{{Meaning: "zh result for " + term}},
		}, nil
	}}
	h := newVocabHarness(t, en, zh)
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("apple")
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("first lookup did not start")
	}
	if err := h.tt.Click("选择字典来源"); err != nil {
		t.Fatal(err)
	}
	if err := h.tt.Click("Fake ZH"); err != nil {
		t.Fatalf("choose adapter: %v", err)
	}
	waitUI(t, h.tt, "zh preview", func() bool {
		st := h.ctrl.State()
		return st.AdapterID == "fake-zh" &&
			st.PreviewAdapterID == "fake-zh" &&
			st.PreviewStatus == vocab.PreviewSuccess &&
			h.tt.HasText("zh result for apple")
	})
	close(release)
	select {
	case <-enDone:
	case <-time.After(3 * time.Second):
		t.Fatal("first lookup did not finish")
	}
	for i := 0; i < 20; i++ {
		h.tt.Frame()
	}
	st := h.ctrl.State()
	if st.PreviewAdapterID != "fake-zh" || !h.tt.HasText("zh result for apple") {
		t.Fatalf("late result overwrote preview: adapter=%q texts=%v", st.PreviewAdapterID, h.tt.Texts())
	}
	if h.tt.HasText("late en result") {
		t.Fatalf("late result shown: %v", h.tt.Texts())
	}
}

func TestVocabPageRemountUsesLatestControllerState(t *testing.T) {
	en := &fakeAdapter{id: "fake-en", name: "Fake EN"}
	h := newVocabHarness(t, en)
	// Force the page to be disposed on leaving by rebuilding the shell with a
	// zero keep-alive router before its first view.
	h.shell.router.MaxKeepAlive = -1

	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("apple")
	waitUI(t, h.tt, "apple preview", func() bool {
		return h.ctrl.State().PreviewStatus == vocab.PreviewSuccess
	})
	if err := h.tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "apple saved", func() bool {
		return countEntries(t, h.db) == 1 && h.tt.HasText("编辑词条")
	})

	if err := h.tt.Click("首页"); err != nil {
		t.Fatal(err)
	}
	if !h.tt.HasText("选择下面的工具开始使用。") {
		t.Fatalf("home not shown: %v", h.tt.Texts())
	}
	if err := h.tt.Click("打开"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "remounted page", func() bool {
		return h.tt.HasText("编辑词条") && h.tt.HasText("Fake EN meaning of apple")
	})
	if again := h.shell.opened["vocab"]; again != h.ctrl {
		t.Fatal("remount recreated controller")
	}
}

func TestVocabPageDatabaseFailureRetry(t *testing.T) {
	ctx := context.Background()
	db := openVocabDB(t)
	dictReg, err := dictionary.NewRegistry(&fakeAdapter{id: "fake-en", name: "Fake EN"})
	if err != nil {
		t.Fatal(err)
	}
	reg, err := tool.NewRegistry(vocab.Tool)
	if err != nil {
		t.Fatal(err)
	}
	var dbCalls atomic.Int32
	s := New(reg, tool.Env{
		Ctx: ctx,
		DB: func(context.Context) (*sql.DB, error) {
			if dbCalls.Add(1) == 1 {
				return nil, errors.New("数据目录不可写")
			}
			return db, nil
		},
		Dictionary: dictReg,
	}, func(string, string) bool { return true })
	s.router.Transition = ui.PageNone
	tt := ui.NewTester(s.View(), 1200, 900)
	if err := tt.Click("打开"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("打开失败：数据目录不可写") {
		t.Fatalf("db error page missing: %v", tt.Texts())
	}
	if err := tt.Click("重试"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "vocab page after retry", func() bool { return tt.HasText("新增词条") })
	if dbCalls.Load() != 2 {
		t.Fatalf("db calls = %d", dbCalls.Load())
	}
}

func TestVocabPageLookupFailureKeepsInputAndDisablesSave(t *testing.T) {
	en := &fakeAdapter{id: "fake-en", name: "Fake EN", lookup: func(_ context.Context, term string) (dictionary.Result, error) {
		switch term {
		case "missing":
			return dictionary.Result{}, dictionary.ErrNotFound
		case "boom":
			return dictionary.Result{}, errors.New("network down")
		}
		return dictionary.Result{}, dictionary.ErrNotFound
	}}
	h := newVocabHarness(t, en)
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("missing")
	waitUI(t, h.tt, "not found", func() bool {
		return h.ctrl.State().PreviewStatus == vocab.PreviewNotFound &&
			h.tt.HasText("未收录：Fake EN 没有找到这个词条，可以切换来源或重试。")
	})
	st := h.ctrl.State()
	if st.CanSave || st.Term != "missing" {
		t.Fatalf("not found state: term=%q CanSave=%v", st.Term, st.CanSave)
	}
	if got := countEntries(t, h.db); got != 0 {
		t.Fatalf("entries = %d", got)
	}

	if err := h.tt.Click("新增"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "new draft after not found", func() bool {
		return h.ctrl.State().SelectedID == 0 && h.ctrl.State().Term == ""
	})
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("boom")
	waitUI(t, h.tt, "lookup error", func() bool {
		return h.ctrl.State().PreviewStatus == vocab.PreviewError &&
			h.tt.HasText("Fake EN：network down")
	})
	st = h.ctrl.State()
	if st.CanSave || st.Term != "boom" {
		t.Fatalf("error state: term=%q CanSave=%v", st.Term, st.CanSave)
	}
}

func TestVocabPageRequeryThenUpdate(t *testing.T) {
	var n atomic.Int32
	en := &fakeAdapter{id: "fake-en", name: "Count EN", lookup: func(_ context.Context, term string) (dictionary.Result, error) {
		v := n.Add(1)
		return dictionary.Result{
			Term:        term,
			Definitions: []dictionary.Definition{{Meaning: fmt.Sprintf("variant %d", v)}},
		}, nil
	}}
	h := newVocabHarness(t, en)
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("apple")
	waitUI(t, h.tt, "first preview", func() bool {
		st := h.ctrl.State()
		return st.PreviewStatus == vocab.PreviewSuccess &&
			len(st.Preview.Definitions) == 1 &&
			st.Preview.Definitions[0].Meaning == "variant 1"
	})
	if err := h.tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "saved", func() bool {
		return h.ctrl.State().SelectedID != 0 && !h.ctrl.Dirty() && countEntries(t, h.db) == 1
	})
	var id int64
	if err := h.db.QueryRow(`SELECT id FROM vocab_entries`).Scan(&id); err != nil {
		t.Fatal(err)
	}

	if err := h.tt.Click("重新查询"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "requeried result", func() bool {
		st := h.ctrl.State()
		return st.PreviewStatus == vocab.PreviewSuccess &&
			len(st.Preview.Definitions) == 1 &&
			st.Preview.Definitions[0].Meaning == "variant 2" &&
			st.CanSave && h.ctrl.Dirty()
	})
	if err := h.tt.Click("更新"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "updated", func() bool {
		return !h.ctrl.Dirty() && countEntries(t, h.db) == 1
	})
	var storedID int64
	var storedJSON string
	if err := h.db.QueryRow(`SELECT id, definitions_json FROM vocab_entries`).Scan(&storedID, &storedJSON); err != nil {
		t.Fatal(err)
	}
	if storedID != id || !strings.Contains(storedJSON, "variant 2") {
		t.Fatalf("stored id=%d json=%q", storedID, storedJSON)
	}
}

func TestVocabPageUnsavedPrompts(t *testing.T) {
	en := &fakeAdapter{id: "fake-en", name: "Fake EN"}
	h := newVocabHarness(t, en)
	allow := false
	var promptCount atomic.Int32
	var lastTitle atomic.Value
	h.confirm = func(title, message string) bool {
		promptCount.Add(1)
		lastTitle.Store(title)
		return allow
	}

	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("apple")
	waitUI(t, h.tt, "apple preview", func() bool {
		return h.ctrl.State().PreviewStatus == vocab.PreviewSuccess
	})
	if err := h.tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "apple saved", func() bool {
		return h.ctrl.State().Term == "apple" && !h.ctrl.Dirty() && countEntries(t, h.db) == 1
	})
	if err := h.tt.Click("新增"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "new draft", func() bool {
		return h.ctrl.State().SelectedID == 0 && h.ctrl.State().Term == ""
	})
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("banana")
	waitUI(t, h.tt, "banana preview", func() bool {
		return h.ctrl.State().PreviewStatus == vocab.PreviewSuccess
	})
	if err := h.tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "banana saved", func() bool {
		return h.ctrl.State().Term == "banana" && !h.ctrl.Dirty() && countEntries(t, h.db) == 2
	})
	ids := map[string]int64{}
	rows, err := h.db.Query(`SELECT id, term FROM vocab_entries`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id int64
		var term string
		if err := rows.Scan(&id, &term); err != nil {
			t.Fatal(err)
		}
		ids[term] = id
	}
	_ = rows.Close()

	// Select apple, make it dirty, and try to switch to banana.
	if err := h.tt.Click("apple"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "apple selected", func() bool {
		return h.ctrl.State().SelectedID == ids["apple"] && h.ctrl.State().Term == "apple"
	})
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Key(0, ui.KeyEnd)
	h.tt.Type("s")
	waitUI(t, h.tt, "apple edited", func() bool {
		return h.ctrl.State().Term == "apples" && h.ctrl.State().PreviewStatus == vocab.PreviewSuccess
	})
	before := promptCount.Load()
	if err := h.tt.Click("banana"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "switch declined", func() bool {
		return promptCount.Load() == before+1 && h.ctrl.State().SelectedID == ids["apple"] && h.ctrl.State().Term == "apples"
	})
	if got := lastTitle.Load(); got != "放弃未保存的修改" {
		t.Fatalf("prompt title = %v", got)
	}
	allow = true
	if err := h.tt.Click("banana"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "switch accepted", func() bool {
		return h.ctrl.State().SelectedID == ids["banana"] && h.ctrl.State().Term == "banana" && !h.ctrl.Dirty()
	})

	// New draft and cancel also ask while dirty.
	allow = false
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Key(0, ui.KeyEnd)
	h.tt.Type("s")
	waitUI(t, h.tt, "banana edited", func() bool {
		return h.ctrl.State().Term == "bananas" && h.ctrl.State().PreviewStatus == vocab.PreviewSuccess
	})
	before = promptCount.Load()
	if err := h.tt.Click("新增"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "new declined", func() bool {
		return promptCount.Load() == before+1 && h.ctrl.State().Term == "bananas" && h.ctrl.State().SelectedID == ids["banana"]
	})
	if err := h.tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "cancel declined", func() bool {
		return promptCount.Load() == before+2 && h.ctrl.State().Term == "bananas"
	})
	allow = true
	if err := h.tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "cancel accepted", func() bool {
		return h.ctrl.State().Term == "banana" && !h.ctrl.Dirty()
	})

	// Leaving the page also asks while dirty.
	allow = false
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Key(0, ui.KeyEnd)
	h.tt.Type("s")
	waitUI(t, h.tt, "dirty again", func() bool {
		return h.ctrl.State().Term == "bananas" && h.ctrl.State().PreviewStatus == vocab.PreviewSuccess
	})
	before = promptCount.Load()
	if err := h.tt.Click("首页"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "leave declined", func() bool {
		return promptCount.Load() == before+1 && h.tt.HasText("编辑词条")
	})
	allow = true
	if err := h.tt.Click("首页"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "leave accepted", func() bool {
		return h.tt.HasText("选择下面的工具开始使用。")
	})
}

func TestVocabLazyDatabaseAndNoLookup(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "my-tools.db")
	db := data.NewDatabase(path)
	t.Cleanup(func() { _ = db.Close() })
	en := &fakeAdapter{id: "fake-en", name: "Fake EN"}
	dictReg, err := dictionary.NewRegistry(en)
	if err != nil {
		t.Fatal(err)
	}
	reg, err := tool.NewRegistry(vocab.Tool)
	if err != nil {
		t.Fatal(err)
	}
	s := New(reg, tool.Env{
		Ctx:        ctx,
		DB:         db.Get,
		Dictionary: dictReg,
	}, func(string, string) bool { return true })
	s.router.Transition = ui.PageNone
	tt := ui.NewTester(s.View(), 1200, 900)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("database exists before opening tool: %v", err)
	}
	if en.calls.Load() != 0 {
		t.Fatalf("lookup before opening tool: %d", en.calls.Load())
	}
	if err := tt.Click("打开"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "vocab page", func() bool { return tt.HasText("新增词条") })
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("database not created after opening tool: %v", err)
	}
	if en.calls.Load() != 0 {
		t.Fatalf("lookup on empty page: %d", en.calls.Load())
	}
	if err := tt.Click("首页"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("打开"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "vocab page again", func() bool { return tt.HasText("新增词条") })
	if en.calls.Load() != 0 {
		t.Fatalf("lookup after reopening: %d", en.calls.Load())
	}
}
