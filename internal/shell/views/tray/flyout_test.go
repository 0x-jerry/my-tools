package tray

import (
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

func TestTrayWindowActions(t *testing.T) {
	oldVersion := mygo.App.Version()
	mygo.App.SetVersion("9.9.9")
	t.Cleanup(func() { mygo.App.SetVersion(oldVersion) })
	var opened, quit atomic.Int32
	var added atomic.Value
	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			View(Actions{
				OnOpenApp: func() { opened.Add(1) },
				OnAdd:     func(term string) { added.Store(term) },
				OnQuit:    func() { quit.Add(1) },
			})()
		})
	}
	tt := ui.NewTester(view, 320, 220)
	if !tt.HasText("My Tools") || !tt.HasText("生词本") || !tt.HasText("版本 9.9.9") {
		t.Fatalf("tray text missing: %v", tt.Texts())
	}
	if err := tt.Focus("快捷新增词条"); err != nil {
		t.Fatal(err)
	}
	tt.Type("apple")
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
