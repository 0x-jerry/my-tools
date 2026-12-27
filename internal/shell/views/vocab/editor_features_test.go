package vocab

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/tools/vocab"
	"my-tools/internal/tools/vocab/dictionary"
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
	for i := 0; i < 10; i++ {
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
		return st.Term == "betas" && st.PreviewStatus == vocab.PreviewSuccess && h.ctrl.Dirty()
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
		for i := 0; i < 12; i++ {
			seedVocabEntry(t, db, fmt.Sprintf("word%02d", i), now.Add(time.Duration(i)*time.Minute))
		}
	}, en)

	waitUI(t, h.tt, "12 entries", func() bool { return len(h.ctrl.State().Entries) == 12 })
	if err := h.tt.Focus("搜索输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("word")
	waitUI(t, h.tt, "query word", func() bool {
		return h.ctrl.State().Query == "word" && len(h.ctrl.State().Entries) == 12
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
		return st.Term == "newterm" && st.PreviewStatus == vocab.PreviewSuccess && st.CanSave
	})
	if err := h.tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "saved and filters cleared", func() bool {
		st := h.ctrl.State()
		return st.Term == "newterm" && st.Query == "" && st.Date == "" &&
			len(st.AllEntries) == 13 && len(st.Entries) == 13 &&
			h.tt.HasText("13 条词条") && h.tt.HasText("第 1-10 条，共 13 条")
	})
}

func TestVocabPageAudioPlaybackAndFailureDoesNotBlockSave(t *testing.T) {
	en := &fakeAdapter{id: "fake-en", name: "Fake EN", lookup: func(_ context.Context, term string) (dictionary.Result, error) {
		result := dictionary.Result{
			Term:        term,
			Phonetic:    "/" + term + "/",
			Definitions: []dictionary.Definition{{PartOfSpeech: "noun", Meaning: "meaning of " + term}},
			Examples:    []string{"example of " + term},
		}
		if term == "talk" {
			result.AudioURL = "https://example.test/talk.mp3"
			result.Phonetic = "/tɔːk/"
		}
		return result, nil
	}}
	h := newVocabPageHarness(t, en)
	if err := h.tt.Focus("词条输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("talk")
	waitUI(t, h.tt, "talk preview with audio", func() bool {
		st := h.ctrl.State()
		return st.PreviewStatus == vocab.PreviewSuccess &&
			st.Preview.AudioURL == "https://example.test/talk.mp3" &&
			h.tt.HasText("播放 talk 发音")
	})
	if err := h.tt.Click("播放 talk 发音"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "first playback", func() bool {
		calls, urls := h.audio.snapshot()
		return calls == 1 && len(urls) == 1 && urls[0] == "https://example.test/talk.mp3"
	})

	h.audio.setErrorFor("https://", errors.New("decode failed"))
	if err := h.tt.Click("播放 talk 发音"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "remote failure falls back to system speech", func() bool {
		calls, urls := h.audio.snapshot()
		return calls == 3 && len(urls) == 3 &&
			urls[1] == "https://example.test/talk.mp3" &&
			urls[2] == "speech://en-US/talk" &&
			!h.tt.HasText("播放失败：decode failed")
	})

	h.audio.setError(errors.New("decode failed"))
	if err := h.tt.Click("播放 talk 发音"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "playback error shown", func() bool {
		calls, _ := h.audio.snapshot()
		return calls == 5 && h.tt.HasText("播放失败：decode failed")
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
		return st.Term == "silent" && st.PreviewStatus == vocab.PreviewSuccess &&
			h.tt.HasText("/silent/") && h.tt.HasText("播放 silent 发音")
	})
	if err := h.tt.Click("播放 silent 发音"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "silent falls back to system speech", func() bool {
		calls, urls := h.audio.snapshot()
		return calls == 6 && len(urls) == 6 && urls[5] == "speech://en-US/silent"
	})
}
