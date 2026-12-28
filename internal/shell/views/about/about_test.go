package about

import (
	"testing"
	"time"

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
		for range 10000 {
			tt.Frame()
			if cond() {
				return
			}
		}
		t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
	}
	waitUI(t, "about page", func() bool {
		return tt.HasText("版本 9.9.9") && tt.HasText("软件更新") && tt.HasText("日志")
	})
	if tt.HasText("app.mytools.desktop") || tt.HasText("复制应用标识符") {
		t.Fatalf("identifier visible: %v", tt.Texts())
	}
	if tt.HasText("MIT License") || tt.HasText("MyGo — MIT 许可证") {
		t.Fatalf("expanded panels visible before click: %v", tt.Texts())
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

func TestAboutHeaderStaysWhileScrolling(t *testing.T) {
	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			Page(PageProps{Version: "9.9.9"})
		})
	}
	tt := ui.NewTester(view, 1200, 400)
	defer tt.Close()
	waitUI := func(t *testing.T, what string, cond func() bool) {
		t.Helper()
		for range 10000 {
			tt.Frame()
			if cond() {
				return
			}
		}
		t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
	}
	waitUI(t, "about page", func() bool { return tt.HasText("软件更新") })
	header, ok := tt.Find("关于")
	if !ok {
		t.Fatal("header not found")
	}
	body, ok := tt.Find("软件更新")
	if !ok {
		t.Fatal("body not found")
	}
	tt.Wheel(ui.Point{X: 600, Y: 300}, 0, 300, false, 0)
	tt.Advance(time.Second)
	headerAfter, ok := tt.Find("关于")
	if !ok || headerAfter.Y != header.Y {
		t.Fatalf("header moved on scroll: before=%+v after=%+v found=%v", header, headerAfter, ok)
	}
	bodyAfter, ok := tt.Find("软件更新")
	if !ok || bodyAfter.Y >= body.Y {
		t.Fatalf("body did not scroll: before=%+v after=%+v found=%v", body, bodyAfter, ok)
	}
}
