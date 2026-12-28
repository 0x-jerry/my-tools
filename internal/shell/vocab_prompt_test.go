package shell

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/data"
	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab/controller"
	"my-tools/internal/tools/vocab/dictionary"
)

func TestVocabPageLeavesWithoutPromptWhenDirty(t *testing.T) {
	en := &fakeAdapter{id: "fake-en", name: "Fake EN"}
	h := newVocabHarness(t, en)
	allow := false
	var prompts atomic.Int32
	h.confirm = func(title, message string) bool {
		prompts.Add(1)
		return allow
	}
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("apple")
	waitUI(t, h.tt, "apple preview", func() bool {
		return h.ctrl.State().PreviewStatus == controller.PreviewSuccess
	})
	if err := h.tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "apple saved", func() bool {
		return countEntries(t, h.db) == 1 && !h.ctrl.Dirty()
	})
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Key(0, ui.KeyEnd)
	h.tt.Type("s")
	waitUI(t, h.tt, "apple edited", func() bool {
		return h.ctrl.State().Term == "apples" && h.ctrl.Dirty()
	})
	if err := h.tt.Click("首页"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "left without prompt", func() bool {
		return h.tt.HasText("选择下面的工具开始使用。") && !h.tt.HasText("离开工具")
	})
	if prompts.Load() != 0 {
		t.Fatalf("leave prompted %d times", prompts.Load())
	}
	if !h.ctrl.Dirty() {
		t.Fatal("leaving cleared the dirty draft")
	}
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
	reg, err := tool.NewRegistry(vocabTestTool(dictReg))
	if err != nil {
		t.Fatal(err)
	}
	s := New(reg, tool.Env{
		Ctx: ctx,
		DB:  db.Get,
	}, nil, nil)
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
