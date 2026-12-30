package shell

import (
	"context"
	"testing"

	"github.com/egoist/mygo/ui"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
)

func TestSettingsPageUsesShellStartupActions(t *testing.T) {
	dir := t.TempDir()
	ctrl := appsettings.NewController(appsettings.NewStore(dir), appsettings.DefaultPreferences())
	reg, err := tool.NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	s := New(reg, tool.Env{Ctx: context.Background()}, ctrl, nil)
	s.core.router.Transition = ui.PageNone
	enabled := false
	calls := 0
	s.SetOpenAtLogin(func() bool { return enabled }, func(value bool) error {
		calls++
		enabled = value
		return nil
	})
	tt := ui.NewTester(s.View(), 1000, 1600)
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "startup card", func() bool { return tt.HasText("开机启动") })
	if info, ok := tt.AccessByRole(ui.RoleSwitch, "开机启动"); !ok {
		t.Fatal("startup switch not found")
	} else {
		tt.ClickAt(info.UnclippedBounds.Center())
	}
	waitUI(t, tt, "startup enabled", func() bool { return enabled && calls == 1 })
}
