package shell

import (
	"context"
	"testing"

	"github.com/egoist/mygo/ui"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
)

func TestShellLanguageSwitchesSidebarAndPages(t *testing.T) {
	store := appsettings.NewStore(t.TempDir())
	ctrl := appsettings.NewController(store, appsettings.DefaultPreferences())
	reg, err := tool.NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	s := New(reg, tool.Env{Ctx: context.Background()}, ctrl, nil)
	s.core.router.Transition = ui.PageNone
	tt := ui.NewTester(s.View(), 1200, 700)

	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "settings page", func() bool {
		return tt.HasText("设置") && tt.HasText("系统语言")
	})
	if err := tt.Click("语言选择"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "language options", func() bool { return tt.HasText("English") })
	if err := tt.Click("English"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "english shell", func() bool {
		return ctrl.Language() == appsettings.LanguageEnglish &&
			tt.HasText("Home") && tt.HasText("Settings") && tt.HasText("About") &&
			tt.HasText("Font size")
	})
	if err := tt.Click("About"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "english about page", func() bool {
		return tt.HasText("Check for updates") && tt.HasText("Open log folder")
	})
}
