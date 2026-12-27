package shell

import (
	"context"
	"testing"

	"github.com/egoist/mygo/ui"

	appsettings "my-tools/internal/settings"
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
