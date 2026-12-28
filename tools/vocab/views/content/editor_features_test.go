package content

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/vocab/controller"
	"my-tools/tools/vocab/dictionary"
)

func TestVocabPagePreviousNextWithDirtyGuard(t *testing.T) {
	now := time.Now()
	en := &fakeAdapter{id: "fake-en", name: "Fake EN"}
	h := newVocabPageHarnessWithSeed(t, func(db *sql.DB) {
		seedVocabEntry(t, db, "alpha", now.Add(-3*time.Minute))
		seedVocabEntry(t, db, "beta", now.Add(-2*time.Minute))
		seedVocabEntry(t, db, "gamma", now.Add(-1*time.Minute))
	}, en)

	waitUI(t, h.tt, "first entry", func() bool {
		st := h.ctrl.State()
		return st.SelectedID != 0 && st.Term == "gamma" &&
			h.tt.HasText("编辑词条") && h.tt.HasText("词条库")
	})
	firstID := h.ctrl.State().SelectedID
	_ = h.tt.Click("上一个词条")
	for range 10 {
		h.tt.Frame()
	}
	if h.ctrl.State().SelectedID != firstID {
		t.Fatalf("previous at first changed selection")
	}

	if err := h.tt.Click("下一个词条"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "beta selected", func() bool { return h.ctrl.State().Term == "beta" })

	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Key(0, ui.KeyEnd)
	h.tt.Type("s")
	waitUI(t, h.tt, "dirty beta", func() bool {
		st := h.ctrl.State()
		return st.Term == "betas" && st.PreviewStatus == controller.PreviewSuccess && h.ctrl.Dirty()
	})
	var prompts int
	allow := false
	h.confirm = func(title, message string) bool {
		prompts++
		return allow
	}
	if err := h.tt.Click("下一个词条"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "switch declined", func() bool {
		return prompts == 1 && h.ctrl.State().Term == "betas"
	})
	allow = true
	if err := h.tt.Click("下一个词条"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "alpha selected", func() bool { return h.ctrl.State().Term == "alpha" })
	if err := h.tt.Click("上一个词条"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "back to beta", func() bool { return h.ctrl.State().Term == "beta" })
	if !h.tt.HasText("词条库") || !h.tt.HasText("编辑词条") {
		t.Fatalf("editor and list should coexist: %v", h.tt.Texts())
	}
}

func TestVocabPageSaveHiddenEntryClearsFiltersAndPage(t *testing.T) {
	now := time.Now()
	en := &fakeAdapter{id: "fake-en", name: "Fake EN"}
	h := newVocabPageHarnessWithSeed(t, func(db *sql.DB) {
		for i := range 12 {
			seedVocabEntry(t, db, fmt.Sprintf("word%02d", i), now.Add(time.Duration(i)*time.Minute))
		}
	}, en)

	waitUI(t, h.tt, "12 entries", func() bool {
		st := h.ctrl.State()
		return len(st.Entries) == 10 && st.Matched == 12 && st.Total == 12
	})
	if err := h.tt.Focus("搜索输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("word")
	waitUI(t, h.tt, "query word", func() bool {
		return h.ctrl.State().Query == "word" && len(h.ctrl.State().Entries) == 10 && h.ctrl.State().Matched == 12
	})
	if err := h.tt.Click("第 2 页"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "second page", func() bool { return h.tt.HasText("第 11-12 条，共 12 条") })

	if err := h.tt.Click("新增"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "new draft", func() bool { return h.tt.HasText("新增词条") })
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("newterm")
	waitUI(t, h.tt, "newterm preview", func() bool {
		st := h.ctrl.State()
		return st.Term == "newterm" && st.PreviewStatus == controller.PreviewSuccess && st.CanSave
	})
	if err := h.tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "saved and filters cleared", func() bool {
		st := h.ctrl.State()
		return st.Term == "newterm" && st.Query == "" && st.Date == "" &&
			len(st.Entries) == 10 && st.Total == 13 && st.Matched == 13 &&
			h.tt.HasText("13 条词条") && h.tt.HasText("第 1-10 条，共 13 条")
	})
}

func TestVocabPageAudioPlaybackAndFailureDoesNotBlockSave(t *testing.T) {
	en := &fakeAdapter{id: "fake-en", name: "Fake EN", lookup: func(_ context.Context, term string) (dictionary.Result, error) {
		return dictionary.Result{
			Term:        term,
			Phonetic:    "/" + term + "/",
			Definitions: []dictionary.Definition{{PartOfSpeech: "noun", Meaning: "meaning of " + term}},
			Examples:    []string{"example of " + term},
		}, nil
	}}
	h := newVocabPageHarness(t, en)
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("talk")
	waitUI(t, h.tt, "talk preview", func() bool {
		st := h.ctrl.State()
		return st.PreviewStatus == controller.PreviewSuccess &&
			h.tt.HasText("/talk/") &&
			h.tt.HasText("播放 talk 发音")
	})
	if err := h.tt.Click("播放 talk 发音"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "system speech playback", func() bool {
		calls, urls := h.audio.snapshot()
		return calls == 1 && len(urls) == 1 && urls[0] == "speech://en-US/talk"
	})

	h.audio.setErrorFor("speech://", errors.New("speech failed"))
	if err := h.tt.Click("播放 talk 发音"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "playback error shown", func() bool {
		calls, _ := h.audio.snapshot()
		return calls == 2 && h.tt.HasText("播放失败：speech failed")
	})
	if err := h.tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "save works after audio error", func() bool {
		return countEntries(t, h.db) == 1 && h.tt.HasText("编辑词条")
	})

	h.audio.setError(nil)
	if err := h.tt.Click("新增"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "new draft for silent", func() bool { return h.tt.HasText("新增词条") })
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("silent")
	waitUI(t, h.tt, "silent preview", func() bool {
		st := h.ctrl.State()
		return st.Term == "silent" && st.PreviewStatus == controller.PreviewSuccess &&
			h.tt.HasText("/silent/") && h.tt.HasText("播放 silent 发音")
	})
	if err := h.tt.Click("播放 silent 发音"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "silent speech playback", func() bool {
		calls, urls := h.audio.snapshot()
		return calls == 3 && len(urls) == 3 && urls[2] == "speech://en-US/silent"
	})
}

func TestVocabPageDictionarySourceRowFitsEditor(t *testing.T) {
	components.SelectLanguage("en")
	t.Cleanup(func() { components.SelectLanguage("") })
	en := &fakeAdapter{id: "cambridge-en-zh", name: "Cambridge Dictionary"}
	h := newVocabPageHarness(t, en)
	waitUI(t, h.tt, "editor", func() bool { return h.tt.HasText("Look up again") })
	save, ok := h.tt.AccessNamed("Save")
	if !ok {
		t.Fatal("save button not found")
	}
	button, ok := h.tt.AccessNamed("Look up again")
	if !ok {
		t.Fatal("requery button not found")
	}
	source, ok := h.tt.AccessNamed("Choose dictionary source")
	if !ok {
		t.Fatal("dictionary source select not found")
	}
	if button.UnclippedBounds.X+button.UnclippedBounds.W > save.UnclippedBounds.X+save.UnclippedBounds.W {
		t.Fatalf("requery button overflows editor: button=%+v save=%+v", button.UnclippedBounds, save.UnclippedBounds)
	}
	if source.UnclippedBounds.X+source.UnclippedBounds.W > button.UnclippedBounds.X {
		t.Fatalf("source select overlaps requery button: source=%+v button=%+v", source.UnclippedBounds, button.UnclippedBounds)
	}
}
