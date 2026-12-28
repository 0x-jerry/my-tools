package settings

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/settings"
)

func openPage(t *testing.T, ctrl *appsettings.Controller) *ui.Tester {
	t.Helper()
	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			Page(ctrl)()
		})
	}
	return ui.NewTester(view, 1200, 900)
}

func waitFor(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for i := 0; i < 10000; i++ {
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
	if frequency.UnclippedBounds.W < 180 {
		t.Fatalf("frequency select too narrow: %+v", frequency.UnclippedBounds)
	}
}

func TestSettingsPageSwitchesToVocabAndPersists(t *testing.T) {
	dir := t.TempDir()
	store := appsettings.NewStore(dir)
	ctrl := appsettings.NewController(store, appsettings.DefaultPreferences())
	tt := openPage(t, ctrl)

	waitFor(t, tt, "settings page", func() bool {
		return tt.HasText("设置") && tt.HasText("系统") && tt.HasText("生词本") && tt.HasText("外观")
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

	if err := tt.Click("生词本"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "vocab settings", func() bool {
		return tt.HasText("目标语言") && tt.HasText("系统语言") && tt.HasText("启用词典") &&
			tt.HasText("新华词典") && tt.HasText("剑桥词典") && tt.HasText("英语") && tt.HasText("中文")
	})
	if _, ok := tt.Find("外观"); ok {
		t.Fatalf("system settings still visible on vocab tab: %v", tt.Texts())
	}

	if err := tt.Click("目标语言选择"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "target language options", func() bool { return tt.HasText("英语") && tt.HasText("中文") })
	if err := tt.Click("中文"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "saved target language", func() bool {
		return ctrl.VocabTargetLanguage() == appsettings.VocabTargetLanguageChinese
	})

	if err := tt.Click("新华词典"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "saved dictionaries", func() bool {
		ids := ctrl.VocabDictionaries()
		return len(ids) == 1 && ids[0] == appsettings.VocabDictionaryCambridge
	})
	saved, err := store.Load()
	if err != nil || saved.VocabTargetLanguage != appsettings.VocabTargetLanguageChinese ||
		len(saved.VocabDictionaries) != 1 || saved.VocabDictionaries[0] != appsettings.VocabDictionaryCambridge {
		t.Fatalf("saved = %+v, %v", saved, err)
	}

	if err := tt.Click("系统"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "system settings again", func() bool {
		_, hasAppearance := tt.Find("外观")
		_, hasDictionaries := tt.Find("启用词典")
		return hasAppearance && !hasDictionaries
	})
}
