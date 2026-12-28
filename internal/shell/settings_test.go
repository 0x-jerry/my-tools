package shell

import (
	"context"
	"testing"

	"github.com/egoist/mygo/ui"

	appsettings "my-tools/internal/settings"
	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab/controller"
	vocabview "my-tools/internal/tools/vocab/views"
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
	s.router.Transition = ui.PageNone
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
	waitUI(t, tt, "about page", func() bool { return tt.HasText("软件更新") })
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
	s.router.Transition = ui.PageNone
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

func TestSettingsPageShowsToolOwnedVocabSection(t *testing.T) {
	dir := t.TempDir()
	store := appsettings.NewStore(dir)
	ctrl := appsettings.NewController(store, appsettings.DefaultPreferences())
	reg, err := tool.NewRegistry(vocabview.Tool())
	if err != nil {
		t.Fatal(err)
	}
	s := New(reg, tool.Env{Ctx: context.Background()}, ctrl, nil)
	s.router.Transition = ui.PageNone
	tt := ui.NewTester(s.View(), 1200, 900)

	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "settings page", func() bool {
		return tt.HasText("外观") && tt.HasText("生词本设置")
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
	if err := tt.Click("生词本设置"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "vocab settings", func() bool {
		return tt.HasText("目标语言") && tt.HasText("启用词典") &&
			tt.HasText("新华词典") && tt.HasText("剑桥词典")
	})
	if _, ok := tt.Find("外观"); ok {
		t.Fatalf("system settings still visible on vocab tab: %v", tt.Texts())
	}
	if err := tt.Click("目标语言选择"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "target language options", func() bool { return tt.HasText("英语") && tt.HasText("中文") })
	if err := tt.Click("中文"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "saved target language", func() bool {
		settings, err := controller.ParseSettings(ctrl.ToolSettings("vocab"))
		return err == nil && settings.TargetLanguage == controller.TargetLanguageChinese
	})
	if err := tt.Click("新华词典"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "saved dictionaries", func() bool {
		settings, err := controller.ParseSettings(ctrl.ToolSettings("vocab"))
		return err == nil && len(settings.Dictionaries) == 1 && settings.Dictionaries[0] == controller.DictionaryCambridge
	})
	saved, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	settings, err := controller.ParseSettings(saved.ToolSettings["vocab"])
	if err != nil || settings.TargetLanguage != controller.TargetLanguageChinese ||
		len(settings.Dictionaries) != 1 || settings.Dictionaries[0] != controller.DictionaryCambridge {
		t.Fatalf("saved vocab settings = %+v, %v", settings, err)
	}
	if err := tt.Click("系统"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "system settings again", func() bool {
		_, hasAppearance := tt.Find("外观")
		_, hasDictionaries := tt.Find("启用词典")
		return hasAppearance && !hasDictionaries
	})
}
