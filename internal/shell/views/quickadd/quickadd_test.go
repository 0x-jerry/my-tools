package quickadd

import (
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

func TestQuickAddActions(t *testing.T) {
	var opened, quit atomic.Int32
	var added atomic.Value
	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			View(Props{
				OnOpenApp: func() { opened.Add(1) },
				OnAdd:     func(term string) { added.Store(term) },
				OnQuit:    func() { quit.Add(1) },
			})()
		})
	}
	tt := ui.NewTester(view, 400, 220)
	if !tt.HasText("生词本") || !tt.HasText("快捷新增词条") {
		t.Fatalf("panel text missing: %v", tt.Texts())
	}
	_ = tt.Click("添加")
	if got := added.Load(); got != nil {
		t.Fatalf("empty term submitted: %v", got)
	}
	if err := tt.Focus("快捷新增词条"); err != nil {
		t.Fatal(err)
	}
	tt.Type("  apple  ")
	if err := tt.Click("添加"); err != nil {
		t.Fatal(err)
	}
	if got, _ := added.Load().(string); got != "apple" {
		t.Fatalf("added = %q", got)
	}
	if err := tt.Click("打开应用"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("退出"); err != nil {
		t.Fatal(err)
	}
	if opened.Load() != 1 || quit.Load() != 1 {
		t.Fatalf("opened=%d quit=%d", opened.Load(), quit.Load())
	}
}

func TestQuickAddSubmitsOnEnter(t *testing.T) {
	var added atomic.Value
	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			View(Props{OnAdd: func(term string) { added.Store(term) }})()
		})
	}
	tt := ui.NewTester(view, 400, 220)
	if err := tt.Focus("快捷新增词条"); err != nil {
		t.Fatal(err)
	}
	tt.Type("word")
	tt.Key(0, ui.KeyEnter)
	if got, _ := added.Load().(string); got != "word" {
		t.Fatalf("added = %q", got)
	}
}
