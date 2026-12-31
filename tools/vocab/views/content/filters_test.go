package content

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/tools/vocab/controller"
)

func TestVocabPageDateFilterAndSearchCount(t *testing.T) {
	now := time.Now()
	day1 := time.Date(now.Year(), now.Month(), 1, 12, 0, 0, 0, time.Local)
	day2 := day1.AddDate(0, 0, 1)
	day1Key := testDateKey(day1)
	en := &fakeAdapter{id: "fake-en", name: "Fake EN"}
	h := newVocabPageHarnessWithSeed(t, func(db *sql.DB) {
		seedVocabEntry(t, db, "alpha", day1)
		seedVocabEntry(t, db, "beta", day2)
	}, en)

	waitUI(t, h.tt, "seeded entries", func() bool {
		return len(h.ctrl.State().Entries) == 2 && h.tt.HasText("2 条词条")
	})
	if err := h.tt.Click("按日期筛选"); err != nil {
		t.Fatal(err)
	}
	monthLabel := fmt.Sprintf("%d年%d月", now.Year(), int(now.Month()))
	waitUI(t, h.tt, "calendar open", func() bool { return h.tt.HasText(monthLabel) })
	day1Label := day1Key + "，有新增词条"
	waitUI(t, h.tt, "marked day", func() bool { return h.tt.HasText(day1Label) })
	if err := h.tt.Click(day1Label); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "date filtered", func() bool {
		return h.ctrl.State().Date == day1Key && len(h.ctrl.State().Entries) == 1 &&
			h.tt.HasText("1 / 2 条词条")
	})
	if err := h.tt.Click("清除日期"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "date cleared", func() bool {
		return h.ctrl.State().Date == "" && len(h.ctrl.State().Entries) == 2 &&
			h.tt.HasText("2 条词条")
	})

	if err := h.tt.Focus("搜索输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("alp")
	waitUI(t, h.tt, "search matched", func() bool {
		st := h.ctrl.State()
		return st.Query == "alp" && len(st.Entries) == 1 && h.tt.HasText("1 / 2 条词条")
	})
	h.tt.Type("zzz")
	waitUI(t, h.tt, "search missed", func() bool {
		st := h.ctrl.State()
		return st.Query == "alpzzz" && len(st.Entries) == 0 &&
			h.tt.HasText("0 / 2 条词条") &&
			h.tt.HasText("没有符合条件的词条，试试其他日期或关键词。")
	})
}

func TestVocabPagePaginationAndPageSize(t *testing.T) {
	now := time.Now()
	en := &fakeAdapter{id: "fake-en", name: "Fake EN"}
	h := newVocabPageHarnessWithSeed(t, func(db *sql.DB) {
		for i := range 30 {
			seedVocabEntry(t, db, fmt.Sprintf("word%02d", i), now.Add(time.Duration(i)*time.Minute))
		}
	}, en)

	waitUI(t, h.tt, "30 seeded entries", func() bool {
		return len(h.ctrl.State().Entries) == 10 && h.ctrl.State().Matched == 30 && h.tt.HasText("第 1-10 条，共 30 条")
	})
	initialSelected := h.ctrl.State().SelectedID
	if !h.tt.HasText("第 1 页") || !h.tt.HasText("第 3 页") || !h.tt.HasText("30 条词条") {
		t.Fatalf("pagination missing: %v", h.tt.Texts())
	}
	if err := h.tt.Click("下一页"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "page 2", func() bool { return h.tt.HasText("第 11-20 条，共 30 条") })
	if err := h.tt.Click("第 3 页"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "page 3", func() bool { return h.tt.HasText("第 21-30 条，共 30 条") })
	if got := h.ctrl.State().SelectedID; got != initialSelected {
		t.Fatalf("page change altered selected: %d != %d", got, initialSelected)
	}

	if err := h.tt.Click("每页条数"); err != nil {
		t.Fatal(err)
	}
	if err := h.tt.Click("20 条"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "page size 20", func() bool {
		return h.tt.HasText("第 1-20 条，共 30 条") && !h.tt.HasText("第 3 页")
	})
	if err := h.tt.Click("第 2 页"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "page 2 with size 20", func() bool {
		return h.tt.HasText("第 21-30 条，共 30 条")
	})

	if err := h.tt.Focus("搜索输入框"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("word1")
	waitUI(t, h.tt, "search resets page", func() bool {
		st := h.ctrl.State()
		return st.Query == "word1" && len(st.Entries) == 10 && st.Matched == 10 &&
			h.tt.HasText("第 1-10 条，共 10 条") && h.tt.HasText("10 / 30 条词条")
	})
	if got := h.ctrl.State().SelectedID; got != initialSelected {
		t.Fatalf("search altered selected: %d != %d", got, initialSelected)
	}
}

func TestVocabPageSizePersists(t *testing.T) {
	now := time.Now()
	en := &fakeAdapter{id: "fake-en", name: "Fake EN"}
	settingsCtrl := appsettings.NewController(appsettings.NewStore(t.TempDir()), appsettings.DefaultPreferences())
	h := newVocabPageHarnessWithSettings(t, settingsCtrl, func(db *sql.DB) {
		for i := range 30 {
			seedVocabEntry(t, db, fmt.Sprintf("word%02d", i), now.Add(time.Duration(i)*time.Minute))
		}
	}, en)

	waitUI(t, h.tt, "30 seeded entries", func() bool {
		return h.ctrl.State().PageSize == 10 && h.tt.HasText("第 1-10 条，共 30 条")
	})
	if err := h.tt.Click("每页条数"); err != nil {
		t.Fatal(err)
	}
	if err := h.tt.Click("20 条"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, h.tt, "page size 20 persisted", func() bool {
		if h.ctrl.State().PageSize != 20 || !h.tt.HasText("第 1-20 条，共 30 条") {
			return false
		}
		settings, err := controller.ParseSettings(settingsCtrl.ToolSettings("vocab"))
		return err == nil && settings.PageSize == 20
	})
}
