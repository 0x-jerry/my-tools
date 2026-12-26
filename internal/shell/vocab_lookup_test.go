package shell

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/dictionary"
	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab"
)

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
