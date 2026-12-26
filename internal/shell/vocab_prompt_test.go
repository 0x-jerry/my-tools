package shell

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/data"
	"my-tools/internal/dictionary"
	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab"
)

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
	if err := h.tt.Click("重置"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "cancel declined", func() bool {
		return promptCount.Load() == before+2 && h.ctrl.State().Term == "bananas"
	})
	allow = true
	if err := h.tt.Click("重置"); err != nil {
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
