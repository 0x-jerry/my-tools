package about

import (
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

func TestAboutPageActions(t *testing.T) {
	updates := 0
	oldCheck := checkForUpdates
	checkForUpdates = func() { updates++ }
	t.Cleanup(func() { checkForUpdates = oldCheck })

	logOpened := 0
	oldOpen := openLogFolder
	openLogFolder = func() { logOpened++ }
	t.Cleanup(func() { openLogFolder = oldOpen })

	oldVersion := mygo.App.Version()
	mygo.App.SetVersion("9.9.9")
	t.Cleanup(func() { mygo.App.SetVersion(oldVersion) })

	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			About()
		})
	}
	tt := ui.NewTester(view, 1200, 1200)
	waitUI := func(t *testing.T, what string, cond func() bool) {
		t.Helper()
		for i := 0; i < 10000; i++ {
			tt.Frame()
			if cond() {
				return
			}
		}
		t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
	}
	waitUI(t, "about page", func() bool {
		return tt.HasText("版本 9.9.9") && tt.HasText("app.mytools.desktop") && tt.HasText("软件更新") && tt.HasText("日志")
	})
	if tt.HasText("MIT License") || tt.HasText("MyGo — MIT 许可证") {
		t.Fatalf("expanded panels visible before click: %v", tt.Texts())
	}
	tt.SetClipboard("before")
	if err := tt.Click("复制应用标识符"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "app.mytools.desktop" {
		t.Fatalf("clipboard = %q", got)
	}
	if err := tt.Click("查看许可证"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, "license details", func() bool { return tt.HasText("MIT License") })
	if err := tt.Click("查看组件"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, "notices", func() bool { return tt.HasText("MyGo — MIT 许可证") })
	if err := tt.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	if updates != 1 {
		t.Fatalf("update checks = %d", updates)
	}
	if err := tt.Click("打开日志文件夹"); err != nil {
		t.Fatal(err)
	}
	if logOpened != 1 {
		t.Fatalf("log folder opens = %d", logOpened)
	}
}
