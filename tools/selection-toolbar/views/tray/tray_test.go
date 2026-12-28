package tray

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
	"my-tools/tools/selection-toolbar/controller"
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
func (h *trayHost) Settings() *appsettings.Controller      { return h.store }

func openTrayController(t *testing.T) *appsettings.Controller {
	t.Helper()
	return appsettings.NewController(appsettings.NewStore(t.TempDir()), appsettings.DefaultPreferences())
}

func TestTrayTogglesPersistQuickSettingsOnly(t *testing.T) {
	appStore := openTrayController(t)
	initial := controller.Defaults()
	initial.Shortcut = "Ctrl+Alt+T"
	raw := controller.MarshalQuickSettings(initial)
	if err := appStore.SetToolSettings(controller.ToolID, raw, controller.QuickSettingsModel{}.Normalize); err != nil {
		t.Fatal(err)
	}
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			View(&trayHost{store: appStore})()
		})
	}
	tt := ui.NewTester(view, 420, 360)
	if !tt.HasText("快捷工具栏") || !tt.HasText("自动触发") || !tt.HasText("监听剪贴板") {
		t.Fatalf("tray texts missing: %v", tt.Texts())
	}
	if err := tt.Click("监听剪贴板"); err != nil {
		t.Fatal(err)
	}
	for range 200 {
		tt.Frame()
		settings, err := controller.ParseQuickSettings(appStore.ToolSettings(controller.ToolID))
		if err == nil && settings.ListenClipboard {
			if !settings.AutoTrigger {
				t.Fatal("auto trigger changed unexpectedly")
			}
			if settings.Shortcut != "Ctrl+Alt+T" {
				t.Fatalf("shortcut lost: %q", settings.Shortcut)
			}
			stored := string(appStore.ToolSettings(controller.ToolID))
			if strings.Contains(stored, "items") {
				t.Fatalf("quick settings should not store items: %s", stored)
			}
			return
		}
	}
	t.Fatal("clipboard toggle did not persist")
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
	initial := controller.Defaults()
	initial.AutoTrigger = false
	raw := controller.MarshalQuickSettings(initial)
	if err := appStore.SetToolSettings(controller.ToolID, raw, controller.QuickSettingsModel{}.Normalize); err != nil {
		t.Fatal(err)
	}
	for range 500 {
		tt.Frame()
	}
	if err := tt.Click("自动触发"); err != nil {
		t.Fatal(err)
	}
	for range 200 {
		tt.Frame()
		settings, err := controller.ParseQuickSettings(appStore.ToolSettings(controller.ToolID))
		if err == nil && settings.AutoTrigger {
			return
		}
	}
	t.Fatalf("external change not reflected by tray toggle")
}
