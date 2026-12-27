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

func TestSettingsPageChangesThemeAndPersists(t *testing.T) {
	dir := t.TempDir()
	store := appsettings.NewStore(dir)
	ctrl := appsettings.NewController(store, appsettings.DefaultPreferences())
	tt := openPage(t, ctrl)

	waitFor(t, tt, "settings page", func() bool {
		return tt.HasText("设置") && tt.HasText("跟随系统")
	})
	if err := tt.Click("主题选择"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "theme options", func() bool { return tt.HasText("深色") && tt.HasText("浅色") })
	if err := tt.Click("深色"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "saved theme", func() bool { return ctrl.Theme() == appsettings.ThemeDark })
	if !tt.HasText("深色") {
		t.Fatalf("selected theme not shown: %v", tt.Texts())
	}
	saved, err := store.Load()
	if err != nil || saved.Theme != appsettings.ThemeDark {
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
	if err := tt.Click("主题选择"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "theme options", func() bool { return tt.HasText("深色") })
	if err := tt.Click("深色"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "save error", func() bool { return ctrl.Message() != "" && tt.HasText(ctrl.Message()) })
	if ctrl.Theme() != appsettings.ThemeLight {
		t.Fatalf("theme changed to %q after failed save", ctrl.Theme())
	}
	if !tt.HasText("浅色") {
		t.Fatalf("old theme not shown: %v", tt.Texts())
	}
}
