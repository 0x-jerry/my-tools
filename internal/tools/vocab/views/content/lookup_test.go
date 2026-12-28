package content

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"my-tools/internal/tools/vocab/controller"
	"my-tools/internal/tools/vocab/dictionary"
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
	h := newVocabPageHarness(t, en, zh)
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
			st.PreviewStatus == controller.PreviewSuccess &&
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
	h := newVocabPageHarness(t, en)
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("missing")
	waitUI(t, h.tt, "not found", func() bool {
		return h.ctrl.State().PreviewStatus == controller.PreviewNotFound &&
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
		return h.ctrl.State().PreviewStatus == controller.PreviewError &&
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
	h := newVocabPageHarness(t, en)
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("apple")
	waitUI(t, h.tt, "first preview", func() bool {
		st := h.ctrl.State()
		return st.PreviewStatus == controller.PreviewSuccess &&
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
		return st.PreviewStatus == controller.PreviewSuccess &&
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

func TestVocabPageDictionarySourceShowsOnlyEnabledAdapters(t *testing.T) {
	en := &fakeAdapter{id: "fake-en", name: "Fake EN"}
	zh := &fakeAdapter{id: "fake-zh", name: "Fake ZH"}
	h := newVocabPageHarness(t, en, zh)
	h.ctrl.Configure([]string{en.id}, dictionary.LanguageEnglish)
	waitUI(t, h.tt, "enabled adapter only", func() bool {
		return len(h.ctrl.State().Adapters) == 1 && h.ctrl.State().Adapters[0].ID == en.id
	})
	if err := h.tt.Click("选择字典来源"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "enabled adapter option", func() bool {
		_, ok := h.tt.Find("Fake EN")
		return ok
	})
	if _, ok := h.tt.Find("Fake ZH"); ok {
		t.Fatalf("disabled adapter shown in source options: %v", h.tt.Texts())
	}
}

func TestVocabPageDictionarySourceFiltersByTermLanguage(t *testing.T) {
	en := &fakeAdapter{id: "fake-en", name: "Fake EN", source: dictionary.LanguageEnglish}
	zh := &fakeAdapter{id: "fake-zh", name: "Fake ZH", source: dictionary.LanguageChinese}
	h := newVocabPageHarness(t, en, zh)
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("apple")
	waitUI(t, h.tt, "english preview", func() bool {
		st := h.ctrl.State()
		return st.PreviewStatus == controller.PreviewSuccess && st.AdapterID == en.id
	})
	if err := h.tt.Click("选择字典来源"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "english source option", func() bool {
		_, ok := h.tt.Find("Fake EN")
		return ok
	})
	if _, ok := h.tt.Find("Fake ZH"); ok {
		t.Fatalf("mismatched source shown for english term: %v", h.tt.Texts())
	}
	if err := h.tt.Click("选择字典来源"); err != nil {
		t.Fatal(err)
	}

	if err := h.tt.Click("新增"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "new draft", func() bool { return h.tt.HasText("新增词条") })
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("汉字")
	waitUI(t, h.tt, "chinese preview", func() bool {
		st := h.ctrl.State()
		return st.PreviewStatus == controller.PreviewSuccess && st.AdapterID == zh.id
	})
	if err := h.tt.Click("选择字典来源"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "chinese source option", func() bool {
		_, ok := h.tt.Find("Fake ZH")
		return ok
	})
	if _, ok := h.tt.Find("Fake EN"); ok {
		t.Fatalf("mismatched source shown for chinese term: %v", h.tt.Texts())
	}
}

func TestVocabPageDictionarySourceEmptyPlaceholderAndHint(t *testing.T) {
	en := &fakeAdapter{id: "fake-en", name: "Fake EN"}
	h := newVocabPageHarness(t, en)
	h.ctrl.Configure([]string{}, "")
	waitUI(t, h.tt, "empty dictionary source placeholder", func() bool {
		return h.tt.HasText("未启用词典")
	})
	if err := h.tt.Click("选择字典来源"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "empty dictionary source hint", func() bool {
		return h.tt.HasText("请先在设置中启用词典")
	})
}
