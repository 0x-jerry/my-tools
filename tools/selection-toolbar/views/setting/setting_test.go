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
	return openSettingWithProcesses(t, []string{"notepad.exe", "chrome.exe", "Code.exe"})
}

func openSettingWithProcesses(t *testing.T, processes []string) (*controller.ConfigStore, *appsettings.Controller, *ui.Tester) {
	t.Helper()
	store, quick := openSettingStore(t)
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			Setting(func() controller.Store { return store }, func() []Process {
				out := make([]Process, 0, len(processes))
				for _, name := range processes {
					out = append(out, Process{Name: name})
				}
				return out
			})()
		})
	}
	return store, quick, ui.NewTester(view, 900, 1600)
}

func countText(tt *ui.Tester, text string) int {
	count := 0
	for _, value := range tt.Texts() {
		if value == text {
			count++
		}
	}
	return count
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
		return tt.HasText("是否开启") && !tt.HasText("监听剪贴板")
	})
	for _, text := range []string{"工具栏项目", "工具栏预览", "加入生词本", "触发方式", "键盘选择", "保存", "放弃更改", "保存后立即生效"} {
		if tt.HasText(text) {
			t.Fatalf("settings view should not render %q", text)
		}
	}
	if err := tt.Click("是否开启"); err != nil {
		t.Fatal(err)
	}
	waitSetting(t, tt, "trigger saved automatically", func() bool {
		settings, err := store.Load(context.Background())
		return err == nil && !settings.AutoTrigger
	})
	settings, err := store.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(settings.Items) != 0 {
		t.Fatalf("default items should stay empty: %+v", settings.Items)
	}
	raw := string(quick.ToolSettings(controller.ToolID))
	if !strings.Contains(raw, `"autoTrigger":false`) || !strings.Contains(raw, `"fallbackWhitelist":[]`) || strings.Contains(raw, "mouseGesture") || strings.Contains(raw, "items") {
		t.Fatalf("quick settings = %s", raw)
	}
}

func TestSettingWhitelistAddsAndRemovesRunningProcesses(t *testing.T) {
	store, quick, tt := openSetting(t)
	waitSetting(t, tt, "whitelist card", func() bool {
		return tt.HasText("fallback 白名单") && tt.HasText("尚未添加应用，当前对所有应用生效。")
	})
	if err := tt.Click("添加应用"); err != nil {
		t.Fatal(err)
	}
	waitSetting(t, tt, "process picker", func() bool {
		return tt.HasText("选择应用") && tt.HasText("notepad.exe") && tt.HasText("chrome.exe") && tt.HasText("Code.exe")
	})
	if err := tt.Focus("搜索进程"); err != nil {
		t.Fatal(err)
	}
	tt.Type("CHR")
	waitSetting(t, tt, "filtered processes", func() bool {
		return tt.HasText("chrome.exe") && !tt.HasText("Code.exe")
	})
	if err := tt.Click("chrome.exe"); err != nil {
		t.Fatal(err)
	}
	waitSetting(t, tt, "first process saved", func() bool {
		settings, err := store.Load(context.Background())
		return err == nil && len(settings.FallbackWhitelist) == 1 && settings.FallbackWhitelist[0] == "chrome.exe" && tt.HasText("chrome.exe")
	})
	raw := string(quick.ToolSettings(controller.ToolID))
	if !strings.Contains(raw, `"fallbackWhitelist":["chrome.exe"]`) || strings.Contains(raw, "items") {
		t.Fatalf("quick settings = %s", raw)
	}

	if err := tt.Click("添加应用"); err != nil {
		t.Fatal(err)
	}
	waitSetting(t, tt, "picker reopened", func() bool {
		return tt.HasText("选择应用") && tt.HasText("notepad.exe")
	})
	if countText(tt, "chrome.exe") != 1 {
		t.Fatalf("already added process should appear only in whitelist: %v", tt.Texts())
	}
	if err := tt.Click("notepad.exe"); err != nil {
		t.Fatal(err)
	}
	waitSetting(t, tt, "second process saved", func() bool {
		settings, err := store.Load(context.Background())
		return err == nil && len(settings.FallbackWhitelist) == 2 &&
			settings.FallbackWhitelist[0] == "chrome.exe" && settings.FallbackWhitelist[1] == "notepad.exe"
	})

	if err := tt.Click("移除 chrome.exe"); err != nil {
		t.Fatal(err)
	}
	waitSetting(t, tt, "process removed", func() bool {
		settings, err := store.Load(context.Background())
		return err == nil && len(settings.FallbackWhitelist) == 1 && settings.FallbackWhitelist[0] == "notepad.exe"
	})
	if err := tt.Click("移除 notepad.exe"); err != nil {
		t.Fatal(err)
	}
	waitSetting(t, tt, "whitelist empty", func() bool {
		settings, err := store.Load(context.Background())
		return err == nil && len(settings.FallbackWhitelist) == 0 && tt.HasText("尚未添加应用，当前对所有应用生效。")
	})
}

func TestSettingWhitelistPickerEmptyAndLimit(t *testing.T) {
	_, _, tt := openSettingWithProcesses(t, nil)
	waitSetting(t, tt, "whitelist card", func() bool { return tt.HasText("添加应用") })
	if err := tt.Click("添加应用"); err != nil {
		t.Fatal(err)
	}
	waitSetting(t, tt, "empty picker", func() bool {
		return tt.HasText("选择应用") && tt.HasText("没有可添加的进程")
	})
}

func TestSettingWhitelistMaxReachedDisablesAdd(t *testing.T) {
	store, _, tt := openSetting(t)
	full := make([]string, controller.MaxFallbackWhitelist)
	for i := range full {
		full[i] = "app" + strings.Repeat("x", i) + ".exe"
	}
	ctrl, err := controller.NewController(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	ctrl.SetFallbackWhitelist(full)
	if err := ctrl.Save(); err != nil {
		_ = ctrl.Close()
		t.Fatal(err)
	}
	_ = ctrl.Close()
	waitSetting(t, tt, "full whitelist", func() bool {
		settings, err := store.Load(context.Background())
		return err == nil && len(settings.FallbackWhitelist) == controller.MaxFallbackWhitelist &&
			!tt.HasText("尚未添加应用，当前对所有应用生效。")
	})
	if err := tt.Click("添加应用"); err != nil {
		t.Fatal(err)
	}
	for range 100 {
		tt.Frame()
	}
	if tt.HasText("选择应用") {
		t.Fatal("add button should be disabled at the limit")
	}
}
