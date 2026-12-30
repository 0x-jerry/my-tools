package setting

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/tools/asr/adapter/tinyasr"
	tinyasrviews "my-tools/tools/asr/adapter/tinyasr/views"
	"my-tools/tools/asr/controller"
)

func newSettingTester(t *testing.T, ctrl *controller.Controller) *ui.Tester {
	t.Helper()
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			View(ctrl)()
		})
	}
	return ui.NewTester(view, 900, 1600)
}

func waitSetting(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for range 2000 {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
}

func TestSettingLanguageAndHotkeyOnly(t *testing.T) {
	store := appsettings.NewStore(t.TempDir())
	settings := appsettings.NewController(store, appsettings.DefaultPreferences())
	ctrl := controller.New(context.Background(), settings, tinyasr.New(tinyasr.NewManager(t.TempDir(), tinyasr.DefaultCatalog()), tinyasrviews.New()))
	defer ctrl.Close()
	tt := newSettingTester(t, ctrl)
	waitSetting(t, tt, "settings", func() bool {
		return tt.HasText("识别语言") && tt.HasText("按住说话的快捷键") && tt.HasText("空闲后卸载") &&
			tt.HasText("Ctrl+Alt+Space") && tt.HasText("自动（仅使用已下载的模型）") && tt.HasText("5 分钟")
	})
	for _, forbidden := range []string{"引擎和模型", "下载引擎", "下载 中文（普通话） 模型"} {
		if tt.HasText(forbidden) {
			t.Fatalf("settings page still shows %q", forbidden)
		}
	}
	if err := tt.Click("语音识别语言"); err != nil {
		t.Fatal(err)
	}
	waitSetting(t, tt, "language options", func() bool {
		return tt.HasText("English") && tt.HasText("中文（普通话）")
	})
	if err := tt.Click("English"); err != nil {
		t.Fatal(err)
	}
	waitSetting(t, tt, "language saved", func() bool {
		raw := settings.ToolSettings(controller.ToolID)
		return strings.Contains(string(raw), `"language":"en"`)
	})
	var got controller.Settings
	if err := json.Unmarshal(settings.ToolSettings(controller.ToolID), &got); err != nil {
		t.Fatal(err)
	}
	if got.Language != "en" || got.Hotkey != "Ctrl+Alt+Space" || got.UnloadMinutes != 5 {
		t.Fatalf("saved settings = %+v", got)
	}
	if err := tt.Click("空闲卸载延迟"); err != nil {
		t.Fatal(err)
	}
	waitSetting(t, tt, "unload options", func() bool {
		return tt.HasText("1 分钟") && tt.HasText("10 分钟") && tt.HasText("30 分钟")
	})
	if err := tt.Click("10 分钟"); err != nil {
		t.Fatal(err)
	}
	waitSetting(t, tt, "unload saved", func() bool {
		raw := settings.ToolSettings(controller.ToolID)
		return strings.Contains(string(raw), `"unload_minutes":10`)
	})
	if err := json.Unmarshal(settings.ToolSettings(controller.ToolID), &got); err != nil {
		t.Fatal(err)
	}
	if got.UnloadMinutes != 10 {
		t.Fatalf("saved settings = %+v", got)
	}
	if err := tt.Click("语音识别语言"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("自动（仅使用已下载的模型）"); err != nil {
		t.Fatal(err)
	}
	waitSetting(t, tt, "auto saved", func() bool {
		raw := settings.ToolSettings(controller.ToolID)
		return strings.Contains(string(raw), `"language":"auto"`)
	})
}
