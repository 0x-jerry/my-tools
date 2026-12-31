package shell

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
)

func TestSettingsPageFromSidebarAppliesAndPersistsTheme(t *testing.T) {
	dir := t.TempDir()
	store := appsettings.NewStore(dir)
	ctrl := appsettings.NewController(store, appsettings.DefaultPreferences())
	reg, err := tool.NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	var applied []appsettings.Preferences
	s := New(reg, tool.Env{Ctx: context.Background()}, ctrl, func(prefs appsettings.Preferences) {
		applied = append(applied, prefs)
	})
	s.core.router.Transition = ui.PageNone
	tt := ui.NewTester(s.View(), 1000, 700)

	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "settings page", func() bool {
		return tt.HasText("外观") && tt.HasText("跟随系统")
	})
	if err := tt.Click("深色"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "theme applied", func() bool { return ctrl.Theme() == appsettings.ThemeDark })
	if len(applied) != 1 || applied[0].Theme != appsettings.ThemeDark {
		t.Fatalf("applied = %v", applied)
	}
	saved, err := store.Load()
	if err != nil || saved.Theme != appsettings.ThemeDark {
		t.Fatalf("saved = %+v, %v", saved, err)
	}
	if err := tt.Click("关于"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "about page", func() bool { return tt.HasText("检查更新") })
}

func TestSettingsPageFromSidebarAppliesAndPersistsBeigeTheme(t *testing.T) {
	dir := t.TempDir()
	store := appsettings.NewStore(dir)
	ctrl := appsettings.NewController(store, appsettings.DefaultPreferences())
	reg, err := tool.NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	var applied []appsettings.Preferences
	s := New(reg, tool.Env{Ctx: context.Background()}, ctrl, func(prefs appsettings.Preferences) {
		applied = append(applied, prefs)
	})
	s.core.router.Transition = ui.PageNone
	tt := ui.NewTester(s.View(), 1000, 700)

	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "settings page", func() bool {
		return tt.HasText("外观") && tt.HasText("米色")
	})
	if err := tt.Click("浅色米色"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "beige theme applied", func() bool { return ctrl.LightTheme() == appsettings.LightThemeBeige })
	if len(applied) != 1 || applied[0].LightTheme != appsettings.LightThemeBeige {
		t.Fatalf("applied = %v", applied)
	}
	saved, err := store.Load()
	if err != nil || saved.LightTheme != appsettings.LightThemeBeige {
		t.Fatalf("saved = %+v, %v", saved, err)
	}
}

func fakeSettingsTool() tool.Definition {
	return tool.Definition{
		ID:      "fake",
		Name:    func() string { return "假工具" },
		Summary: func() string { return "假工具说明" },
		Open: func(tool.Env) (tool.Controller, error) {
			return &fakeController{name: "假"}, nil
		},
		ContentView: fakeViewBuilder("假工具页面", nil),
		SettingView: func(*appsettings.Controller) func() {
			return func() {
				components.Card(func() {
					components.Text("假工具设置内容", components.TextBody)
				})
			}
		},
	}
}

func TestSettingsPageShowsToolOwnedSection(t *testing.T) {
	dir := t.TempDir()
	store := appsettings.NewStore(dir)
	ctrl := appsettings.NewController(store, appsettings.DefaultPreferences())
	reg, err := tool.NewRegistry(fakeSettingsTool())
	if err != nil {
		t.Fatal(err)
	}
	s := New(reg, tool.Env{Ctx: context.Background()}, ctrl, nil)
	s.core.router.Transition = ui.PageNone
	tt := ui.NewTester(s.View(), 1200, 900)

	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "settings page", func() bool {
		_, hasSection := tt.AccessByRole(ui.RoleRadio, "假工具")
		return tt.HasText("外观") && hasSection
	})
	group, ok := tt.AccessByRole(ui.RoleRadioGroup, "设置分组")
	if !ok {
		t.Fatal("settings section segment not found")
	}
	title, ok := tt.Find("设置")
	if !ok {
		t.Fatal("settings title not found")
	}
	if title.X+title.W >= group.UnclippedBounds.X {
		t.Fatalf("section segment not at the right of the title: title=%+v segment=%+v", title, group.UnclippedBounds)
	}
	sectionOption, ok := tt.AccessByRole(ui.RoleRadio, "假工具")
	if !ok {
		t.Fatal("fake tool settings section not found")
	}
	tt.ClickAt(sectionOption.UnclippedBounds.Center())
	waitUI(t, tt, "fake tool settings", func() bool {
		_, hasFake := tt.Find("假工具设置内容")
		_, hasAppearance := tt.Find("外观")
		return hasFake && !hasAppearance
	})
	if err := tt.Click("系统"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "system settings again", func() bool {
		_, hasAppearance := tt.Find("外观")
		_, hasFake := tt.Find("假工具设置内容")
		return hasAppearance && !hasFake
	})
}

func TestToolEnableTakesEffectOnNextLaunch(t *testing.T) {
	dir := t.TempDir()
	store := appsettings.NewStore(dir)
	ctrl := appsettings.NewController(store, appsettings.DefaultPreferences())
	var opens atomic.Int32
	def := fakeSettingsTool()
	def.Open = func(tool.Env) (tool.Controller, error) {
		opens.Add(1)
		return &fakeController{name: "假"}, nil
	}
	reg, err := tool.NewRegistry(def)
	if err != nil {
		t.Fatal(err)
	}
	s := New(reg, tool.Env{Ctx: context.Background()}, ctrl, nil)
	s.core.router.Transition = ui.PageNone
	tt := ui.NewTester(s.View(), 1200, 900)

	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "tool enable card", func() bool {
		return tt.HasText("工具启用") && tt.HasText("假工具") && tt.HasText("下次启动")
	})
	if err := tt.Click("启用 假工具"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "tool disabled saved", func() bool { return ctrl.ToolDisabled("fake") })
	saved, err := store.Load()
	if err != nil || len(saved.DisabledTools) != 1 || saved.DisabledTools[0] != "fake" {
		t.Fatalf("saved disabled tools = %v, %v", saved.DisabledTools, err)
	}
	if err := tt.Click("首页"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("假工具说明") {
		t.Fatalf("disabled tool vanished in current session: %v", tt.Texts())
	}
	if opens.Load() != 0 {
		t.Fatalf("current session loaded tool: %d", opens.Load())
	}

	nextCtrl := appsettings.NewController(store, saved)
	nextReg, err := tool.NewRegistry(def)
	if err != nil {
		t.Fatal(err)
	}
	next := New(nextReg, tool.Env{Ctx: context.Background()}, nextCtrl, nil)
	next.core.router.Transition = ui.PageNone
	nextTT := ui.NewTester(next.View(), 1200, 900)
	if nextTT.HasText("假工具说明") || nextTT.HasText("假工具") {
		t.Fatalf("disabled tool shown after restart: %v", nextTT.Texts())
	}
	next.core.router.Push("/tools/fake")
	nextTT.Frame()
	waitUI(t, nextTT, "disabled tool page", func() bool {
		return nextTT.HasText("此工具已停用") && nextTT.HasText("前往设置")
	})
	if opens.Load() != 0 {
		t.Fatalf("disabled tool loaded after restart: %d", opens.Load())
	}

	prefs := saved
	prefs.DisabledTools = nil
	enabledCtrl := appsettings.NewController(store, prefs)
	enabledReg, err := tool.NewRegistry(def)
	if err != nil {
		t.Fatal(err)
	}
	enabled := New(enabledReg, tool.Env{Ctx: context.Background()}, enabledCtrl, nil)
	enabled.core.router.Transition = ui.PageNone
	enabledTT := ui.NewTester(enabled.View(), 1200, 900)
	if !enabledTT.HasText("假工具说明") {
		t.Fatalf("re-enabled tool missing after restart: %v", enabledTT.Texts())
	}
}

func TestToolRestartButtonRelaunchesWhenToolsChanged(t *testing.T) {
	dir := t.TempDir()
	store := appsettings.NewStore(dir)
	ctrl := appsettings.NewController(store, appsettings.DefaultPreferences())
	reg, err := tool.NewRegistry(fakeSettingsTool())
	if err != nil {
		t.Fatal(err)
	}
	s := New(reg, tool.Env{Ctx: context.Background()}, ctrl, nil)
	relaunched := 0
	s.actions.relaunch = func() { relaunched++ }
	s.core.router.Transition = ui.PageNone
	tt := ui.NewTester(s.View(), 1200, 900)

	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "tool enable card", func() bool {
		return tt.HasText("工具启用") && tt.HasText("重启")
	})
	if info, ok := tt.AccessByRole(ui.RoleButton, "重启"); !ok || !info.Disabled {
		t.Fatalf("restart initially enabled: %+v, found=%v", info, ok)
	}
	if err := tt.Click("启用 假工具"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "tool disabled and restart enabled", func() bool {
		info, ok := tt.AccessByRole(ui.RoleButton, "重启")
		return ctrl.ToolDisabled("fake") && ok && !info.Disabled
	})
	if err := tt.Click("重启"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "relaunch called", func() bool { return relaunched == 1 })
}

func TestOpenSettingsSelectsToolSection(t *testing.T) {
	store := appsettings.NewStore(t.TempDir())
	ctrl := appsettings.NewController(store, appsettings.DefaultPreferences())
	def := fakeSettingsTool()
	def.ContentView = func(_ tool.Controller, host tool.Host) (func(), bool) {
		return func() {
			components.Button(components.ButtonProps{
				Label:   "打开假工具设置",
				Variant: components.ButtonSecondary,
				OnClick: func() { host.OpenSettings("fake") },
			})
		}, true
	}
	reg, err := tool.NewRegistry(def)
	if err != nil {
		t.Fatal(err)
	}
	s := New(reg, tool.Env{Ctx: context.Background()}, ctrl, nil)
	s.core.router.Transition = ui.PageNone
	tt := ui.NewTester(s.View(), 1200, 900)
	s.core.router.Push("/tools/fake")
	waitUI(t, tt, "tool page", func() bool { return tt.HasText("打开假工具设置") })
	if err := tt.Click("打开假工具设置"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "tool settings section", func() bool {
		_, hasFake := tt.Find("假工具设置内容")
		_, hasAppearance := tt.Find("外观")
		return s.core.router.Path() == "/settings" && s.core.router.Location() == "/settings?section=fake" && hasFake && !hasAppearance
	})
}
