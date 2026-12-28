package shell

import (
	"context"
	"database/sql"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab/controller"
	"my-tools/internal/tools/vocab/dictionary"
)

func TestQuickAddOpensVocabDraftWithoutSaving(t *testing.T) {
	en := &fakeAdapter{id: "fake-en", name: "Fake EN"}
	h := newVocabHarness(t, en)
	if err := h.tt.Click("首页"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "home", func() bool { return h.tt.HasText("选择下面的工具开始使用。") })

	h.shell.openVocabDraft("banana")
	if h.shell.router.Path() != "/tools/vocab" {
		t.Fatalf("path = %q", h.shell.router.Path())
	}
	waitUI(t, h.tt, "draft lookup", func() bool {
		st := h.ctrl.State()
		return st.Term == "banana" && st.PreviewStatus == controller.PreviewSuccess
	})
	if countEntries(t, h.db) != 0 {
		t.Fatalf("quick add wrote entries: %d", countEntries(t, h.db))
	}
	if !h.tt.HasText("新增词条") {
		t.Fatalf("vocab draft page missing: %v", h.tt.Texts())
	}
}

func TestQuickAddVocabDirtyConfirm(t *testing.T) {
	en := &fakeAdapter{id: "fake-en", name: "Fake EN"}
	h := newVocabHarness(t, en)
	h.ctrl.BeginDraft("apple")
	waitUI(t, h.tt, "vocab state", func() bool { return h.ctrl.State().PreviewStatus == controller.PreviewSuccess })

	var prompts atomic.Int32
	allow := atomic.Bool{}
	h.confirm = func(title, message string) bool {
		prompts.Add(1)
		if !strings.Contains(message, "banana") {
			t.Errorf("confirm message missing term: %q", message)
		}
		return allow.Load()
	}
	h.shell.openVocabDraft("banana")
	if h.ctrl.State().Term != "apple" || prompts.Load() != 1 {
		t.Fatalf("canceled prompt changed draft: term=%q prompts=%d", h.ctrl.State().Term, prompts.Load())
	}

	allow.Store(true)
	h.shell.openVocabDraft("banana")
	waitUI(t, h.tt, "banana draft", func() bool {
		st := h.ctrl.State()
		return st.Term == "banana" && st.PreviewStatus == controller.PreviewSuccess
	})
	if prompts.Load() != 2 || countEntries(t, h.db) != 0 {
		t.Fatalf("prompts=%d entries=%d", prompts.Load(), countEntries(t, h.db))
	}
}

func TestQuickAddFromOtherToolDirty(t *testing.T) {
	db := openVocabDB(t)
	dictReg, err := dictionary.NewRegistry(&fakeAdapter{id: "fake-en", name: "Fake EN"})
	if err != nil {
		t.Fatal(err)
	}
	var dirty *fakeController
	dirtyDef := tool.Definition{
		ID:      "dirty",
		Name:    func() string { return "脏工具" },
		Summary: func() string { return "当前页面有未保存修改" },
		Open: func(tool.Env) (tool.Controller, error) {
			dirty = &fakeController{name: "脏"}
			return dirty, nil
		},
		ContentView: fakeViewBuilder("脏工具页面", nil),
	}
	reg, err := tool.NewRegistry(vocabTestTool(dictReg), dirtyDef)
	if err != nil {
		t.Fatal(err)
	}
	s := New(reg, tool.Env{
		Ctx: context.Background(),
		DB:  func(context.Context) (*sql.DB, error) { return db, nil },
	}, nil, nil)
	s.router.Transition = ui.PageNone
	allow := false
	s.confirm = func(req components.ConfirmRequest, onConfirm func()) {
		if allow && onConfirm != nil {
			onConfirm()
		}
	}
	tt := ui.NewTester(s.View(), 1200, 900)
	s.router.Push("/tools/dirty")
	tt.Frame()
	if dirty == nil {
		t.Fatal("dirty tool did not open")
	}
	dirty.dirty.Store(true)
	holder := s.loadTool("vocab")
	ctrl, ok := holder.ctrl.(*controller.Controller)
	if !ok {
		t.Fatalf("vocab controller = %T", holder.ctrl)
	}
	ctrl.SetDebounce(0)

	s.openVocabDraft("banana")
	if s.router.Path() != "/tools/dirty" {
		t.Fatalf("left dirty page after cancel: %q", s.router.Path())
	}
	allow = true
	s.openVocabDraft("banana")
	if s.router.Path() != "/tools/vocab" {
		t.Fatalf("did not navigate after confirm: %q", s.router.Path())
	}
	waitUI(t, tt, "vocab draft", func() bool {
		st := ctrl.State()
		return st.Term == "banana" && st.PreviewStatus == controller.PreviewSuccess
	})
}
