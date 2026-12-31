package content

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

func newPageTester(t *testing.T, ctrl *controller.Controller) *ui.Tester {
	t.Helper()
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			Page(ctrl, nil)()
		})
	}
	return ui.NewTester(view, 1000, 1800)
}

func hasImage(tt *ui.Tester, label string) bool {
	_, ok := tt.AccessByRole(ui.RoleImage, label)
	return ok
}

func waitUI(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for range 3000 {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
}

func newController(t *testing.T) (*controller.Controller, *appsettings.Controller) {
	t.Helper()
	settings := appsettings.NewController(appsettings.NewStore(t.TempDir()), appsettings.DefaultPreferences())
	ctrl := controller.New(settings)
	t.Cleanup(func() { _ = ctrl.Close() })
	return ctrl, settings
}

func TestPageToggleStatusAndRetry(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	ctrl, settings := newController(t)
	tt := newPageTester(t, ctrl)
	waitUI(t, tt, "initial page", func() bool {
		return tt.HasText("输入可视化") && tt.HasText("已关闭") && hasImage(tt, "左键") && hasImage(tt, "向上滚动")
	})
	if err := tt.Click("显示按键和鼠标操作"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "enabled saved", func() bool {
		got, err := controller.ParseSettings(settings.ToolSettings(controller.ToolID))
		return err == nil && got.Enabled
	})
	ctrl.SetStatus(controller.StatusRunning, "")
	waitUI(t, tt, "running", func() bool { return tt.HasText("正在显示") })
	ctrl.SetStatus(controller.StatusNoContent, "")
	waitUI(t, tt, "no content", func() bool { return tt.HasText("没有勾选显示键盘或鼠标") })
	ctrl.SetStatus(controller.StatusFailed, "hook failed")
	waitUI(t, tt, "failed", func() bool {
		return tt.HasText("启动失败") && tt.HasText("错误：hook failed") && tt.HasText("重试")
	})
	if err := tt.Click("重试"); err != nil {
		t.Fatal(err)
	}
	if ctrl.RetryToken() != 1 {
		t.Fatalf("retry token = %d", ctrl.RetryToken())
	}
	ctrl.SetStatus(controller.StatusUnsupported, "")
	waitUI(t, tt, "unsupported", func() bool { return tt.HasText("仅支持 Windows") })
}

func TestPageSaveFailureRollsBack(t *testing.T) {
	dir := t.TempDir()
	blocked := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blocked, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	settings := appsettings.NewController(appsettings.NewStore(blocked), appsettings.DefaultPreferences())
	ctrl := controller.New(settings)
	defer ctrl.Close()
	tt := newPageTester(t, ctrl)
	waitUI(t, tt, "initial page", func() bool { return tt.HasText("显示按键和鼠标操作") })
	if err := tt.Click("显示按键和鼠标操作"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "save error", func() bool { return tt.HasText("保存失败：") })
	if ctrl.Settings().Enabled {
		t.Fatal("failed save changed enabled setting")
	}
}

func TestPageLanguageSwitchPreview(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	ctrl, _ := newController(t)
	tt := newPageTester(t, ctrl)
	waitUI(t, tt, "zh preview", func() bool { return hasImage(tt, "左键") && hasImage(tt, "向上滚动") })
	components.SelectLanguage("en")
	waitUI(t, tt, "en preview", func() bool { return hasImage(tt, "Left") && hasImage(tt, "Scroll up") })
}
