package vocab

import (
	"context"
	"testing"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/tools/vocab"
	"my-tools/internal/tools/vocab/dictionary"
)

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
	h := newVocabPageHarness(t, en)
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

func TestVocabPageOpenSource(t *testing.T) {
	en := &fakeAdapter{id: "fake-en", name: "Fake EN"}
	h := newVocabPageHarness(t, en)
	var opened string
	oldOpen := openSourceURL
	openSourceURL = func(url string) { opened = url }
	t.Cleanup(func() { openSourceURL = oldOpen })
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("apple")
	waitUI(t, h.tt, "preview", func() bool {
		return h.ctrl.State().PreviewStatus == vocab.PreviewSuccess && h.tt.HasText("apple")
	})
	if err := h.tt.Click("打开来源页面"); err != nil {
		t.Fatal(err)
	}
	if opened != "https://example.test/fake-en/apple" {
		t.Fatalf("opened URL = %q", opened)
	}
}

func TestVocabPageConflictEditAndCancel(t *testing.T) {
	en := &fakeAdapter{id: "fake-en", name: "Fake EN"}
	h := newVocabPageHarness(t, en)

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
