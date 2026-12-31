package setting

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/tools/input-visualizer/controller"
)

func openSettings(t *testing.T, settings *appsettings.Controller) *ui.Tester {
	t.Helper()
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			Setting(settings)()
		})
	}
	return ui.NewTester(view, 900, 700)
}

func waitSettings(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for range 3000 {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
}

func TestSettingPersistsAllOptions(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	settings := appsettings.NewController(appsettings.NewStore(t.TempDir()), appsettings.DefaultPreferences())
	tt := openSettings(t, settings)
	waitSettings(t, tt, "settings page", func() bool {
		return tt.HasText("显示键盘按键") && tt.HasText("显示鼠标操作") && tt.HasText("选择悬浮面板位置")
	})
	if err := tt.Click("显示键盘按键"); err != nil {
		t.Fatal(err)
	}
	waitSettings(t, tt, "keyboard saved", func() bool {
		got, err := controller.ParseSettings(settings.ToolSettings(controller.ToolID))
		return err == nil && !got.ShowKeyboard
	})
	if err := tt.Click("显示鼠标操作"); err != nil {
		t.Fatal(err)
	}
	waitSettings(t, tt, "mouse saved", func() bool {
		got, err := controller.ParseSettings(settings.ToolSettings(controller.ToolID))
		return err == nil && !got.ShowMouse
	})
	if err := tt.Click("选择悬浮面板位置"); err != nil {
		t.Fatal(err)
	}
	waitSettings(t, tt, "anchor options", func() bool { return tt.HasText("右上角") })
	if err := tt.Click("右上角"); err != nil {
		t.Fatal(err)
	}
	waitSettings(t, tt, "anchor saved", func() bool {
		got, err := controller.ParseSettings(settings.ToolSettings(controller.ToolID))
		return err == nil && got.Position == controller.PositionTopRight && !got.Enabled
	})
}

func TestSettingRollsBackOnSaveFailure(t *testing.T) {
	dir := t.TempDir()
	blocked := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blocked, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	settings := appsettings.NewController(appsettings.NewStore(blocked), appsettings.DefaultPreferences())
	tt := openSettings(t, settings)
	waitSettings(t, tt, "settings page", func() bool { return tt.HasText("显示键盘按键") })
	if err := tt.Click("显示键盘按键"); err != nil {
		t.Fatal(err)
	}
	waitSettings(t, tt, "save error", func() bool { return tt.HasText("保存失败：") })
	got, err := controller.ParseSettings(settings.ToolSettings(controller.ToolID))
	if err != nil {
		t.Fatal(err)
	}
	if !got.ShowKeyboard {
		t.Fatal("failed save changed show keyboard")
	}
}
