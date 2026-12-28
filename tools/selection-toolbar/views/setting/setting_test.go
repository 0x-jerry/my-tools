package setting

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/database"
	"my-tools/tools/selection-toolbar/controller"
)

func openSettingStore(t *testing.T) (*controller.ConfigStore, *appsettings.Controller) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(context.Background(), db, controller.ToolID); err != nil {
		t.Fatal(err)
	}
	quick := appsettings.NewController(appsettings.NewStore(t.TempDir()), appsettings.DefaultPreferences())
	return controller.NewConfigStore(controller.NewSQLiteStore(db), quick), quick
}

func openSetting(t *testing.T) (*controller.ConfigStore, *appsettings.Controller, *ui.Tester) {
	t.Helper()
	store, quick := openSettingStore(t)
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			Setting(func() controller.Store { return store })()
		})
	}
	return store, quick, ui.NewTester(view, 900, 1600)
}

func waitSetting(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for range 2000 {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
}

func TestSettingShowsOnlyTriggerConfigAndSaves(t *testing.T) {
	store, quick, tt := openSetting(t)
	waitSetting(t, tt, "trigger form", func() bool {
		return tt.HasText("触发方式") && tt.HasText("自动触发") && tt.HasText("鼠标拖选") && tt.HasText("启用全局快捷键")
	})
	for _, text := range []string{"工具栏项目", "工具栏预览", "加入生词本"} {
		if tt.HasText(text) {
			t.Fatalf("settings view should not render %q", text)
		}
	}
	if err := tt.Click("鼠标拖选"); err != nil {
		t.Fatal(err)
	}
	waitSetting(t, tt, "trigger toggled", func() bool { return tt.HasText("有未保存的修改") })
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitSetting(t, tt, "trigger saved", func() bool {
		settings, err := store.Load(context.Background())
		return err == nil && !settings.MouseGesture && tt.HasText("配置已保存")
	})
	settings, err := store.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(settings.Items) != 1 || settings.Items[0].Label != "加入生词本" {
		t.Fatalf("items not preserved: %+v", settings.Items)
	}
	raw := string(quick.ToolSettings(controller.ToolID))
	if !strings.Contains(raw, `"mouseGesture":false`) || strings.Contains(raw, "items") {
		t.Fatalf("quick settings = %s", raw)
	}
}

func TestSettingShowsSharedShortcutError(t *testing.T) {
	store, _, tt := openSetting(t)
	waitSetting(t, tt, "trigger form", func() bool { return tt.HasText("触发方式") })
	runtimeCtrl, err := controller.NewController(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	defer runtimeCtrl.Close()
	runtimeCtrl.SetShortcutError("已占用")
	waitSetting(t, tt, "shortcut error", func() bool { return tt.HasText("快捷键注册失败：已占用") })
}
