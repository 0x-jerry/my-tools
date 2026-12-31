package tray

import (
	"encoding/json"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
	"my-tools/tools/input-visualizer/controller"
)

type trayHost struct {
	store *appsettings.Controller
}

func (h *trayHost) Confirm(tool.ConfirmRequest, func())    {}
func (h *trayHost) OpenTool(string, func(tool.Controller)) {}
func (h *trayHost) Activate()                              {}
func (h *trayHost) CloseTray()                             {}
func (h *trayHost) Audio() tool.AudioPlayer                { return nil }
func (h *trayHost) OpenLink(string) bool                   { return true }
func (h *trayHost) OpenExternal(string) error              { return nil }
func (h *trayHost) ActionCatalog() tool.ActionCatalog      { return nil }
func (h *trayHost) Settings() tool.Settings {
	if h.store == nil {
		return nil
	}
	return h.store
}
func (h *trayHost) OpenSettings(string) {}

func openTrayController(t *testing.T) *appsettings.Controller {
	t.Helper()
	return appsettings.NewController(appsettings.NewStore(t.TempDir()), appsettings.DefaultPreferences())
}

func TestTrayTogglePersistsEnabledOnly(t *testing.T) {
	appStore := openTrayController(t)
	initial := controller.Defaults()
	initial.Position = controller.PositionTopRight
	initial.HighlightColor = "#f97316"
	initial.ShowMouse = false
	raw, err := json.Marshal(initial)
	if err != nil {
		t.Fatal(err)
	}
	if err := appStore.SetToolSettings(controller.ToolID, raw, controller.SettingsModel{}.Normalize); err != nil {
		t.Fatal(err)
	}
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			View(&trayHost{store: appStore})()
		})
	}
	tt := ui.NewTester(view, 420, 360)
	if !tt.HasText("输入可视化") {
		t.Fatalf("tray title missing: %v", tt.Texts())
	}
	if err := tt.Click("开启输入可视化"); err != nil {
		t.Fatal(err)
	}
	for range 200 {
		tt.Frame()
		settings, err := controller.ParseSettings(appStore.ToolSettings(controller.ToolID))
		if err == nil && settings.Enabled &&
			settings.Position == controller.PositionTopRight &&
			settings.HighlightColor == "#f97316" &&
			!settings.ShowMouse && settings.ShowKeyboard {
			return
		}
	}
	t.Fatal("enabled toggle did not persist")
}

func TestTrayReflectsExternalSettingChanges(t *testing.T) {
	appStore := openTrayController(t)
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			View(&trayHost{store: appStore})()
		})
	}
	tt := ui.NewTester(view, 420, 360)
	tt.Frame()
	next := controller.Defaults()
	next.Enabled = true
	raw, err := json.Marshal(next)
	if err != nil {
		t.Fatal(err)
	}
	if err := appStore.SetToolSettings(controller.ToolID, raw, controller.SettingsModel{}.Normalize); err != nil {
		t.Fatal(err)
	}
	for range 500 {
		tt.Frame()
	}
	if err := tt.Click("开启输入可视化"); err != nil {
		t.Fatal(err)
	}
	for range 200 {
		tt.Frame()
		settings, err := controller.ParseSettings(appStore.ToolSettings(controller.ToolID))
		if err == nil && !settings.Enabled {
			return
		}
	}
	t.Fatal("external change not reflected by tray toggle")
}
