package settings

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
)

func openPage(t *testing.T, ctrl *appsettings.Controller) *ui.Tester {
	t.Helper()
	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			Page(PageProps{Controller: ctrl})()
		})
	}
	return ui.NewTester(view, 1200, 900)
}

func waitFor(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for range 10000 {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
}

func TestSettingsPageShowsThreeThemePaletteOptions(t *testing.T) {
	dir := t.TempDir()
	ctrl := appsettings.NewController(appsettings.NewStore(dir), appsettings.DefaultPreferences())
	tt := openPage(t, ctrl)

	waitFor(t, tt, "settings page", func() bool {
		return tt.HasText("米色") && tt.HasText("标准")
	})
	lightGroup, ok := tt.AccessByRole(ui.RoleRadioGroup, "浅色主题选择")
	if !ok || lightGroup.UnclippedBounds.W <= 0 {
		t.Fatal("light theme selector not found")
	}
	darkGroup, ok := tt.AccessByRole(ui.RoleRadioGroup, "深色主题选择")
	if !ok || darkGroup.UnclippedBounds.W <= 0 {
		t.Fatal("dark theme selector not found")
	}
	if lightGroup.UnclippedBounds.X+lightGroup.UnclippedBounds.W >= darkGroup.UnclippedBounds.X {
		t.Fatalf("light themes should be left of dark themes: light=%+v dark=%+v", lightGroup.UnclippedBounds, darkGroup.UnclippedBounds)
	}
	accentGroup, ok := tt.AccessByRole(ui.RoleRadioGroup, "主题色选择")
	if !ok || accentGroup.UnclippedBounds.W <= 0 {
		t.Fatal("accent color selector not found")
	}
	if accentGroup.UnclippedBounds.Y <= lightGroup.UnclippedBounds.Y {
		t.Fatalf("accent colors should be below theme choices: accent=%+v light=%+v", accentGroup.UnclippedBounds, lightGroup.UnclippedBounds)
	}
	for label, want := range map[string]bool{
		"浅色标准": true,
		"浅色米色": false,
		"深色标准": true,
	} {
		info, ok := tt.AccessByRole(ui.RoleRadio, label)
		if !ok || info.Checked != want {
			t.Fatalf("%s checked = %v (found=%v), want %v", label, info.Checked, ok, want)
		}
		if info.UnclippedBounds.W < 100 || info.UnclippedBounds.H < 60 {
			t.Fatalf("%s preview tile too small: %+v", label, info.UnclippedBounds)
		}
	}
}

func TestSettingsPageSelectsAccentColor(t *testing.T) {
	dir := t.TempDir()
	store := appsettings.NewStore(dir)
	ctrl := appsettings.NewController(store, appsettings.DefaultPreferences())
	tt := openPage(t, ctrl)

	waitFor(t, tt, "settings page", func() bool {
		return tt.HasText("米色") && tt.HasText("标准")
	})
	if err := tt.Click("蓝色"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "saved accent", func() bool {
		return ctrl.Accent() == appsettings.AccentColor("#2563EB")
	})
	if info, ok := tt.AccessByRole(ui.RoleRadio, "蓝色"); !ok || !info.Checked {
		t.Fatalf("accent option not checked: %+v", info)
	}
	saved, err := store.Load()
	if err != nil || saved.Accent != appsettings.AccentColor("#2563EB") {
		t.Fatalf("saved = %+v, %v", saved, err)
	}
}

func TestSettingsPageChangesThemeAndPersists(t *testing.T) {
	dir := t.TempDir()
	store := appsettings.NewStore(dir)
	ctrl := appsettings.NewController(store, appsettings.DefaultPreferences())
	tt := openPage(t, ctrl)

	waitFor(t, tt, "settings page", func() bool {
		return tt.HasText("设置") && tt.HasText("跟随系统")
	})
	if err := tt.Click("深色"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "saved theme", func() bool { return ctrl.Theme() == appsettings.ThemeDark })
	if info, ok := tt.AccessByRole(ui.RoleRadio, "深色"); !ok || !info.Checked {
		t.Fatalf("selected theme not shown: %+v", info)
	}
	saved, err := store.Load()
	if err != nil || saved.Theme != appsettings.ThemeDark {
		t.Fatalf("saved = %+v, %v", saved, err)
	}
}

func TestSettingsPageSelectsBeigeTheme(t *testing.T) {
	dir := t.TempDir()
	store := appsettings.NewStore(dir)
	ctrl := appsettings.NewController(store, appsettings.DefaultPreferences())
	tt := openPage(t, ctrl)

	waitFor(t, tt, "settings page", func() bool {
		return tt.HasText("跟随系统") && tt.HasText("浅色") && tt.HasText("米色") && tt.HasText("深色")
	})
	if err := tt.Click("浅色米色"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "saved beige theme", func() bool { return ctrl.LightTheme() == appsettings.LightThemeBeige })
	if info, ok := tt.AccessByRole(ui.RoleRadio, "浅色米色"); !ok || !info.Checked {
		t.Fatalf("selected theme not shown: %+v", info)
	}
	saved, err := store.Load()
	if err != nil || saved.LightTheme != appsettings.LightThemeBeige {
		t.Fatalf("saved = %+v, %v", saved, err)
	}
}

func TestSettingsPageKeepsThemeOnSaveFailure(t *testing.T) {
	dir := t.TempDir()
	blocked := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blocked, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctrl := appsettings.NewController(appsettings.NewStore(blocked), appsettings.Preferences{Theme: appsettings.ThemeLight})
	tt := openPage(t, ctrl)

	waitFor(t, tt, "settings page", func() bool { return tt.HasText("浅色") })
	if err := tt.Click("深色"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "save error", func() bool { return ctrl.Message() != "" && tt.HasText(ctrl.Message()) })
	if ctrl.Theme() != appsettings.ThemeLight {
		t.Fatalf("theme changed to %q after failed save", ctrl.Theme())
	}
	if info, ok := tt.AccessByRole(ui.RoleRadio, "浅色"); !ok || !info.Checked {
		t.Fatalf("old theme not shown: %+v", info)
	}
}

func TestSettingsPageChangesUpdatePreferencesAndPersists(t *testing.T) {
	dir := t.TempDir()
	store := appsettings.NewStore(dir)
	ctrl := appsettings.NewController(store, appsettings.DefaultPreferences())
	tt := openPage(t, ctrl)

	waitFor(t, tt, "settings page", func() bool {
		return tt.HasText("更新") && tt.HasText("每天")
	})
	if err := tt.Click("更新频率选择"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "frequency options", func() bool { return tt.HasText("每周") && tt.HasText("每月") })
	if err := tt.Click("每周"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "saved frequency", func() bool {
		return ctrl.UpdateFrequency() == appsettings.UpdateFrequencyWeekly
	})
	saved, err := store.Load()
	if err != nil || saved.UpdateFrequency != appsettings.UpdateFrequencyWeekly {
		t.Fatalf("saved = %+v, %v", saved, err)
	}
}

func TestSettingsPageKeepsUpdatePreferencesOnSaveFailure(t *testing.T) {
	dir := t.TempDir()
	blocked := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blocked, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctrl := appsettings.NewController(appsettings.NewStore(blocked), appsettings.Preferences{
		Theme:           appsettings.ThemeLight,
		UpdateFrequency: appsettings.UpdateFrequencyMonthly,
	})
	tt := openPage(t, ctrl)

	waitFor(t, tt, "settings page", func() bool { return tt.HasText("每月") })
	if err := tt.Click("更新频率选择"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "frequency options", func() bool { return tt.HasText("每天") })
	if err := tt.Click("每天"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "save error", func() bool { return ctrl.Message() != "" && tt.HasText(ctrl.Message()) })
	if ctrl.UpdateFrequency() != appsettings.UpdateFrequencyMonthly {
		t.Fatalf("frequency changed to %q after failed save", ctrl.UpdateFrequency())
	}
	if !tt.HasText("每月") {
		t.Fatalf("old frequency not shown: %v", tt.Texts())
	}
}

func TestSettingsPageChangesFontAndFontSize(t *testing.T) {
	dir := t.TempDir()
	store := appsettings.NewStore(dir)
	ctrl := appsettings.NewController(store, appsettings.Preferences{
		Theme:    appsettings.ThemeSystem,
		Font:     "测试字体",
		FontSize: 14,
	})
	tt := openPage(t, ctrl)

	waitFor(t, tt, "font settings", func() bool {
		return tt.HasText("字体") && tt.HasText("字体大小") && tt.HasText("测试字体")
	})
	if err := tt.Click("字体选择"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "font options", func() bool { return tt.HasText("系统默认") })
	if err := tt.Click("系统默认"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "cleared font", func() bool { return ctrl.Font() == "" })

	if err := tt.Click("字体大小选择"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "font size options", func() bool { return tt.HasText("16") })
	if err := tt.Click("16"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "saved font size", func() bool { return ctrl.FontSize() == 16 })
	saved, err := store.Load()
	if err != nil || saved.Font != "" || saved.FontSize != 16 {
		t.Fatalf("saved = %+v, %v", saved, err)
	}
}

func TestSettingsPageUsesRowLayoutWithControlsOnRight(t *testing.T) {
	dir := t.TempDir()
	ctrl := appsettings.NewController(appsettings.NewStore(dir), appsettings.DefaultPreferences())
	tt := openPage(t, ctrl)

	waitFor(t, tt, "settings page", func() bool {
		return tt.HasText("外观") && tt.HasText("更新") && tt.HasText("每天")
	})
	appearance, ok := tt.Find("外观")
	if !ok {
		t.Fatal("appearance title not found")
	}
	themeGroup, ok := tt.AccessByRole(ui.RoleRadioGroup, "主题选择")
	if !ok {
		t.Fatal("theme segmented control not found")
	}
	if appearance.X+appearance.W >= themeGroup.UnclippedBounds.X {
		t.Fatalf("theme control not on the right: title=%+v control=%+v", appearance, themeGroup.UnclippedBounds)
	}
	update, ok := tt.Find("更新")
	if !ok {
		t.Fatal("update title not found")
	}
	frequency, ok := tt.AccessNamed("更新频率选择")
	if !ok {
		t.Fatal("frequency select not found")
	}
	if update.X+update.W >= frequency.UnclippedBounds.X {
		t.Fatalf("update control not on the right: title=%+v select=%+v", update, frequency.UnclippedBounds)
	}
	if frequency.UnclippedBounds.W <= 0 || frequency.UnclippedBounds.W > 120 {
		t.Fatalf("frequency select should fit its selected label: %+v", frequency.UnclippedBounds)
	}
}

func TestSettingsPageHidesSectionSwitcherWithoutTools(t *testing.T) {
	dir := t.TempDir()
	ctrl := appsettings.NewController(appsettings.NewStore(dir), appsettings.DefaultPreferences())
	tt := openPage(t, ctrl)

	waitFor(t, tt, "settings page", func() bool {
		return tt.HasText("设置") && tt.HasText("外观")
	})
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, "设置分组"); ok {
		t.Fatal("section switcher shown without tool sections")
	}
}

func TestSettingsPageHeaderStaysWhileScrolling(t *testing.T) {
	dir := t.TempDir()
	ctrl := appsettings.NewController(appsettings.NewStore(dir), appsettings.DefaultPreferences())
	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			Page(PageProps{Controller: ctrl})()
		})
	}
	tt := ui.NewTester(view, 1200, 400)
	defer tt.Close()
	waitFor(t, tt, "settings page", func() bool {
		return tt.HasText("设置") && tt.HasText("外观")
	})
	header, ok := tt.Find("设置")
	if !ok {
		t.Fatal("header not found")
	}
	body, ok := tt.Find("外观")
	if !ok {
		t.Fatal("body not found")
	}
	tt.Wheel(ui.Point{X: 600, Y: 300}, 0, 80, false, 0)
	tt.Advance(time.Second)
	headerAfter, ok := tt.Find("设置")
	if !ok || headerAfter.Y != header.Y {
		t.Fatalf("header moved on scroll: before=%+v after=%+v found=%v", header, headerAfter, ok)
	}
	bodyAfter, ok := tt.Find("外观")
	if !ok || bodyAfter.Y >= body.Y {
		t.Fatalf("body did not scroll: before=%+v after=%+v found=%v", body, bodyAfter, ok)
	}
}

func TestSettingsPageDataCardActions(t *testing.T) {
	dir := t.TempDir()
	ctrl := appsettings.NewController(appsettings.NewStore(dir), appsettings.DefaultPreferences())
	exported := 0
	imported := 0
	data := &DataActions{
		Export: func(string) (string, error) {
			exported++
			return "/tmp/my-tools-backup.zip", nil
		},
		Import: func(string) (func(), error) {
			imported++
			return nil, os.ErrInvalid
		},
	}
	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			Page(PageProps{Controller: ctrl, Data: data})()
		})
	}
	tt := ui.NewTester(view, 1200, 1400)
	waitFor(t, tt, "data card", func() bool {
		return tt.HasText("数据") && tt.HasText("导入") && tt.HasText("导出")
	})
	if err := tt.Click("导出"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "export success", func() bool {
		return exported == 1 && tt.HasText("已导出到 /tmp/my-tools-backup.zip")
	})
	if err := tt.Click("导入"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "import error", func() bool {
		return imported == 1 && tt.HasText("导入数据失败："+os.ErrInvalid.Error())
	})
}

func TestSettingsPageRestartButtonTracksToolChanges(t *testing.T) {
	dir := t.TempDir()
	store := appsettings.NewStore(dir)
	ctrl := appsettings.NewController(store, appsettings.DefaultPreferences())
	restarts := 0
	tool := ToolToggle{
		ID:             "fake",
		Name:           func() string { return "假工具" },
		Summary:        func() string { return "假工具说明" },
		Enabled:        ui.NewSignal(true),
		SessionEnabled: true,
		OnChange: func(enabled bool) {
			_ = ctrl.SetToolEnabled("fake", enabled)
		},
	}
	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			Page(PageProps{
				Controller: ctrl,
				Tools:      []ToolToggle{tool},
				Restart:    func() { restarts++ },
			})()
		})
	}
	tt := ui.NewTester(view, 1200, 1000)
	waitFor(t, tt, "tool card", func() bool {
		return tt.HasText("工具启用") && tt.HasText("重启")
	})
	if info, ok := tt.AccessByRole(ui.RoleButton, "重启"); !ok || !info.Disabled {
		t.Fatalf("restart initially enabled: %+v, found=%v", info, ok)
	}
	if err := tt.Click("启用 假工具"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "tool disabled saved", func() bool {
		info, ok := tt.AccessByRole(ui.RoleButton, "重启")
		return ctrl.ToolDisabled("fake") && ok && !info.Disabled
	})
	if err := tt.Click("重启"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "restart called", func() bool { return restarts == 1 })
	if err := tt.Click("启用 假工具"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "restart disabled again", func() bool {
		info, ok := tt.AccessByRole(ui.RoleButton, "重启")
		return !ctrl.ToolDisabled("fake") && ok && info.Disabled
	})
}
