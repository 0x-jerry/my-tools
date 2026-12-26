package confirm

import (
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/button"
	"my-tools/internal/components/theme"
)

func TestConfirmDialogCancelConfirmAndEscape(t *testing.T) {
	open := ui.NewSignal(false)
	req := ui.NewSignal(Request{})
	var confirmed atomic.Int32
	view := func() {
		ui.Themed(theme.DarkTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			ui.Column().Style(style.Of(
				style.Width(style.Fill),
				style.Height(style.Fill),
				style.Padding(20),
			)).Children(func() {
				button.Button(button.ButtonProps{
					Label:   "打开确认框",
					Variant: button.ButtonPrimary,
					OnClick: func() { open.Set(true) },
				})
				Dialog(DialogProps{
					Open:    open,
					Request: req.Get,
					OnConfirm: func() {
						confirmed.Add(1)
					},
				})
			})
		})
	}
	tt := ui.NewTester(view, 700, 500)
	wait := func(what string, cond func() bool) {
		t.Helper()
		for i := 0; i < 200; i++ {
			tt.Frame()
			if cond() {
				return
			}
		}
		t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
	}

	req.Set(Request{Title: "删除词条", Message: "确定删除吗？", ConfirmLabel: "删除", Danger: true})
	if err := tt.Click("打开确认框"); err != nil {
		t.Fatal(err)
	}
	wait("dialog open", func() bool {
		return tt.HasText("删除词条") && tt.HasText("确定删除吗？")
	})
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	wait("cancel closes", func() bool { return !tt.HasText("删除词条") })
	if confirmed.Load() != 0 || open.Get() {
		t.Fatalf("cancel confirmed=%d open=%v", confirmed.Load(), open.Get())
	}

	if err := tt.Click("打开确认框"); err != nil {
		t.Fatal(err)
	}
	wait("dialog reopened", func() bool { return tt.HasText("删除词条") })
	if err := tt.Click("删除"); err != nil {
		t.Fatal(err)
	}
	wait("confirm closes", func() bool { return !tt.HasText("删除词条") })
	if confirmed.Load() != 1 || open.Get() {
		t.Fatalf("confirm confirmed=%d open=%v", confirmed.Load(), open.Get())
	}

	req.Set(Request{Title: "离开工具", Message: "确定离开吗？"})
	if err := tt.Click("打开确认框"); err != nil {
		t.Fatal(err)
	}
	wait("default label open", func() bool {
		return tt.HasText("离开工具") && tt.HasText("确定")
	})
	tt.Key(0, ui.KeyEscape)
	wait("escape closes", func() bool { return !tt.HasText("离开工具") })
	if confirmed.Load() != 1 || open.Get() {
		t.Fatalf("escape confirmed=%d open=%v", confirmed.Load(), open.Get())
	}
}
