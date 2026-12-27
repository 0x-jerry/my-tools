package datepicker

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

func testLocalDate(year int, month time.Month, day int) string {
	return time.Date(year, month, day, 12, 0, 0, 0, time.Local).Format("2006-01-02")
}

func waitFor(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for i := 0; i < 200; i++ {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
}

func TestDatePickerOpenSelectClearAndMonthNavigation(t *testing.T) {
	now := time.Now()
	today := testLocalDate(now.Year(), now.Month(), now.Day())
	value := ui.NewSignal("")
	dates := ui.NewSignalFunc([]string{today}, nil)
	view := func() {
		ui.Themed(theme.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Column().Style(style.Of(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20))).Children(func() {
				DatePicker(DatePickerProps{
					Value: value,
					Dates: dates.Get,
					Label: "按日期筛选",
				})
			})
		})
	}
	tt := ui.NewTester(view, 520, 420)

	if err := tt.Click("按日期筛选"); err != nil {
		t.Fatal(err)
	}
	monthLabel := fmt.Sprintf("%d年%d月", now.Year(), int(now.Month()))
	waitFor(t, tt, "calendar open", func() bool { return tt.HasText(monthLabel) })

	markedLabel := today + "，有新增词条"
	waitFor(t, tt, "marked today label", func() bool { return tt.HasText(markedLabel) })
	if b, ok := tt.Find(markedLabel); !ok || b.W-b.H > 0.5 || b.H-b.W > 0.5 {
		t.Fatalf("day cell is not square: %+v, found=%v", b, ok)
	}
	if err := tt.Click(markedLabel); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "date selected", func() bool { return value.Get() == today })
	waitFor(t, tt, "popover closed", func() bool { return !tt.HasText(monthLabel) })

	if err := tt.Click("清除日期"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "date cleared", func() bool { return value.Get() == "" })

	if err := tt.Click("按日期筛选"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "calendar reopened", func() bool { return tt.HasText(monthLabel) })
	if err := tt.Click("上个月"); err != nil {
		t.Fatal(err)
	}
	prev := time.Date(now.Year(), now.Month()-1, 1, 12, 0, 0, 0, time.Local)
	prevLabel := fmt.Sprintf("%d年%d月", prev.Year(), int(prev.Month()))
	waitFor(t, tt, "previous month", func() bool {
		return tt.HasText(prevLabel) && !tt.HasText(monthLabel)
	})
	if err := tt.Click("下个月"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "next month", func() bool { return tt.HasText(monthLabel) })
	if err := tt.Click("今天"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "today selected", func() bool { return value.Get() == today })
	waitFor(t, tt, "popover closed after today", func() bool { return !tt.HasText(monthLabel) })

	if err := tt.Click("按日期筛选"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "calendar reopened for escape", func() bool { return tt.HasText(monthLabel) })
	tt.Key(0, ui.KeyEscape)
	waitFor(t, tt, "escape closes", func() bool { return !tt.HasText(monthLabel) })
}
