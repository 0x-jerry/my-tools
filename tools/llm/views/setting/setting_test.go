package setting

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/tools/llm/controller"
)

func openSettings(t *testing.T, ctrl *appsettings.Controller) *ui.Tester {
	t.Helper()
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			Setting(ctrl)()
		})
	}
	return ui.NewTester(view, 900, 700)
}

func waitSettings(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for range 10000 {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
}

func TestSettingPersistsPinChat(t *testing.T) {
	dir := t.TempDir()
	store := appsettings.NewStore(dir)
	ctrl := appsettings.NewController(store, appsettings.DefaultPreferences())
	tt := openSettings(t, ctrl)
	waitSettings(t, tt, "pin setting", func() bool { return tt.HasText("聊天浮窗默认固定") })
	if err := tt.Click("聊天浮窗默认固定"); err != nil {
		t.Fatal(err)
	}
	waitSettings(t, tt, "saved pin", func() bool {
		settings, err := controller.ParseSettings(ctrl.ToolSettings(controller.ToolID))
		return err == nil && settings.PinChat
	})
	saved, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	var settings controller.Settings
	if err := json.Unmarshal(saved.ToolSettings[controller.ToolID], &settings); err != nil {
		t.Fatal(err)
	}
	if !settings.PinChat {
		t.Fatal("pin setting not persisted")
	}
}

func TestSettingPersistsSendMode(t *testing.T) {
	dir := t.TempDir()
	ctrl := appsettings.NewController(appsettings.NewStore(dir), appsettings.DefaultPreferences())
	tt := openSettings(t, ctrl)
	waitSettings(t, tt, "send mode setting", func() bool {
		return tt.HasText("发送方式") && tt.HasText("Enter")
	})
	if err := tt.Click("发送方式"); err != nil {
		t.Fatal(err)
	}
	waitSettings(t, tt, "send mode options", func() bool { return tt.HasText("Alt + Enter") })
	if err := tt.Click("Alt + Enter"); err != nil {
		t.Fatal(err)
	}
	waitSettings(t, tt, "saved send mode", func() bool {
		settings, err := controller.ParseSettings(ctrl.ToolSettings(controller.ToolID))
		return err == nil && settings.SendMode == controller.SendModeAltEnter
	})
}

func TestSettingRollsBackOnSaveFailure(t *testing.T) {
	dir := t.TempDir()
	blocked := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blocked, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	prefs := appsettings.DefaultPreferences()
	ctrl := appsettings.NewController(appsettings.NewStore(blocked), prefs)
	tt := openSettings(t, ctrl)
	waitSettings(t, tt, "pin setting", func() bool { return tt.HasText("聊天浮窗默认固定") })
	if err := tt.Click("聊天浮窗默认固定"); err != nil {
		t.Fatal(err)
	}
	waitSettings(t, tt, "save error", func() bool { return ctrl.Message() != "" })
	settings, err := controller.ParseSettings(ctrl.ToolSettings(controller.ToolID))
	if err != nil {
		t.Fatal(err)
	}
	if settings.PinChat {
		t.Fatal("pin changed after failed save")
	}
}
