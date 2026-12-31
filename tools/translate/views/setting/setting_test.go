package setting

import (
	"encoding/json"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/tools/translate/adapter"
	"my-tools/tools/translate/adapter/tinytranslate"
	"my-tools/tools/translate/controller"
)

func TestSettingUnloadDelay(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	settings := appsettings.NewController(appsettings.NewStore(t.TempDir()), appsettings.DefaultPreferences())
	registry, err := adapter.NewRegistry(tinytranslate.NewFactory())
	if err != nil {
		t.Fatal(err)
	}
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			View(settings, controller.SettingsModel{Registry: registry})()
		})
	}
	tt := ui.NewTester(view, 900, 400)
	wait := func(what string, cond func() bool) {
		t.Helper()
		for range 2000 {
			tt.Frame()
			if cond() {
				return
			}
		}
		t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
	}
	wait("unload setting", func() bool {
		return tt.HasText("空闲后释放") && tt.HasText("空闲释放延迟") && tt.HasText("5 分钟")
	})
	if err := tt.Click("空闲释放延迟"); err != nil {
		t.Fatal(err)
	}
	wait("unload options", func() bool {
		return tt.HasText("1 分钟") && tt.HasText("10 分钟") && tt.HasText("30 分钟")
	})
	if err := tt.Click("10 分钟"); err != nil {
		t.Fatal(err)
	}
	wait("saved delay", func() bool {
		raw := settings.ToolSettings(controller.ToolID)
		var got controller.Settings
		return json.Unmarshal(raw, &got) == nil && got.UnloadMinutes == 10
	})
	raw := settings.ToolSettings(controller.ToolID)
	var got controller.Settings
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.Engine != "tinytranslate" || got.From != "en" || got.To != "zh" {
		t.Fatalf("lost existing settings: %+v", got)
	}
}
