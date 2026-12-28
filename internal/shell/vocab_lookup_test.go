package shell

import (
	"context"
	"database/sql"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab/controller"
	"my-tools/internal/tools/vocab/dictionary"
)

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
		return h.ctrl.State().PreviewStatus == controller.PreviewSuccess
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
	reg, err := tool.NewRegistry(vocabTestTool(dictReg))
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
	}, nil, nil)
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
