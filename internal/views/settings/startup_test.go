package settings

import (
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"

	appsettings "my-tools/internal/controller/settings"
)

func TestSettingsPageTogglesStartup(t *testing.T) {
	dir := t.TempDir()
	ctrl := appsettings.NewController(appsettings.NewStore(dir), appsettings.DefaultPreferences())
	enabled := true
	setCalls := 0
	startup := &Startup{
		Enabled: func() bool { return enabled },
		Set: func(value bool) error {
			setCalls++
			enabled = value
			return nil
		},
	}
	view := func() {
		Page(PageProps{Controller: ctrl, Startup: startup})()
	}
	tt := ui.NewTester(view, 1200, 900)
	waitFor(t, tt, "startup card", func() bool { return tt.HasText("开机启动") })
	info, ok := tt.AccessByRole(ui.RoleSwitch, "开机启动")
	if !ok || !info.Checked {
		t.Fatalf("startup switch initially unchecked: %+v, found=%v", info, ok)
	}
	if err := tt.Click("开机启动"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "startup disabled", func() bool { return !enabled && setCalls == 1 })
	info, ok = tt.AccessByRole(ui.RoleSwitch, "开机启动")
	if !ok || info.Checked {
		t.Fatalf("startup switch did not turn off: %+v, found=%v", info, ok)
	}
}

func TestSettingsPageKeepsStartupOnFailure(t *testing.T) {
	dir := t.TempDir()
	ctrl := appsettings.NewController(appsettings.NewStore(dir), appsettings.DefaultPreferences())
	enabled := false
	startup := &Startup{
		Enabled: func() bool { return enabled },
		Set:     func(bool) error { return errors.New("denied") },
	}
	view := func() {
		Page(PageProps{Controller: ctrl, Startup: startup})()
	}
	tt := ui.NewTester(view, 1200, 900)
	waitFor(t, tt, "startup card", func() bool { return tt.HasText("开机启动") })
	if err := tt.Click("开机启动"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "startup error", func() bool { return tt.HasText("设置开机启动失败：denied") })
	if enabled {
		t.Fatal("failed startup change reached the system")
	}
	info, ok := tt.AccessByRole(ui.RoleSwitch, "开机启动")
	if !ok || info.Checked {
		t.Fatalf("startup switch did not roll back: %+v, found=%v", info, ok)
	}
}
