package runtime

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/selection-toolbar/controller"
)

func toolbarTester(r *Runtime) *ui.Tester {
	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			r.render()
		})
	}
	return ui.NewTester(view, 480, 200)
}

func waitToolbar(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for range 10000 {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
}

func TestToolbarViewEmptyFallbackAndErrors(t *testing.T) {
	r := &Runtime{state: NewState()}
	r.state.Show(nil, "sel")
	tt := toolbarTester(r)
	waitToolbar(t, tt, "empty message", func() bool { return tt.HasText("没有可用的工具栏项目") })

	r.state.Show([]controller.Item{
		{Label: "翻译", Icon: "", Link: "mytools://tool/a", Enabled: true},
		{Label: "查词", Icon: "book", Link: "mytools://tool/b", Enabled: true},
	}, "sel")
	waitToolbar(t, tt, "items and glyph", func() bool {
		return tt.HasText("翻译") && tt.HasText("翻") && tt.HasText("查词")
	})
	r.state.SetMessage("无法打开链接")
	waitToolbar(t, tt, "error bar", func() bool { return tt.HasText("无法打开链接") })
}

func TestToolbarViewKeyboardClickAndFailureFeedback(t *testing.T) {
	r := &Runtime{state: NewState()}
	win := &fakeWindow{visible: true}
	r.win = win
	var opened []int
	hidden := 0
	fail := false
	r.state.SetCallbacks(func(index int, _ controller.Item) string {
		opened = append(opened, index)
		if fail {
			return "失败提示"
		}
		return ""
	}, func() { hidden++ }, nil)
	r.state.Show([]controller.Item{
		{Label: "第一项", Link: "mytools://tool/a", Enabled: true},
		{Label: "第二项", Link: "mytools://tool/b", Enabled: true},
	}, "sel")
	tt := toolbarTester(r)
	waitToolbar(t, tt, "toolbar", func() bool { return tt.HasText("第一项") && tt.HasText("第二项") })

	// Arrow then Enter opens the selected item and hides on success.
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	waitToolbar(t, tt, "enter opened first", func() bool { return len(opened) == 1 && opened[0] == 0 && hidden == 1 })

	// Number key opens the indexed item.
	tt.Key(0, ui.Key2)
	waitToolbar(t, tt, "digit opened second", func() bool { return len(opened) == 2 && opened[1] == 1 && hidden == 2 })

	// Click opens the clicked item.
	if err := tt.Click("第一项"); err != nil {
		t.Fatal(err)
	}
	waitToolbar(t, tt, "click opened", func() bool { return len(opened) == 3 && opened[2] == 0 })

	// Failure keeps the toolbar and shows the returned message.
	fail = true
	tt.Key(0, ui.Key1)
	waitToolbar(t, tt, "failure message", func() bool { return tt.HasText("失败提示") && hidden == 3 })

	// Escape hides without opening.
	win.visible = true
	tt.Key(0, ui.KeyEscape)
	waitToolbar(t, tt, "escape hides", func() bool { return !win.IsVisible() && hidden == 3 })
}
