package content

import (
	"context"
	"database/sql"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/database"
	"my-tools/tools/selection-toolbar/controller"
)

func openConfigStore(t *testing.T) *controller.ConfigStore {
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
	return controller.NewConfigStore(controller.NewSQLiteStore(db), quick)
}

func openConfig(t *testing.T) (*controller.Controller, *controller.ConfigStore, *ui.Tester) {
	t.Helper()
	store := openConfigStore(t)
	ctrl, err := controller.NewController(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ctrl.Close() })
	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			components.Install(ui.Current())
			Page(ctrl)()
		})
	}
	return ctrl, store, ui.NewTester(view, 980, 1800)
}

func waitConfig(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for range 10000 {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
}

func TestConfigFormEditsValidatesAutoSaves(t *testing.T) {
	ctrl, store, tt := openConfig(t)
	waitConfig(t, tt, "form", func() bool {
		return tt.HasText("工具栏预览") && tt.HasText("加入生词本") && tt.HasText("新增")
	})
	if tt.HasExactText("触发方式") {
		t.Fatal("trigger configuration belongs in the settings view")
	}
	if tt.HasExactText("保存") || tt.HasText("放弃更改") {
		t.Fatalf("page-level save and discard buttons should be removed: %v", tt.Texts())
	}

	// Add an item through the modal dialog.
	if err := tt.Click("新增"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "add dialog", func() bool { return tt.HasText("新增工具栏") })
	if err := tt.Click("选择图标"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "icon options", func() bool { return tt.HasText("link") })
	if err := tt.Click("link"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Focus("名称输入框"); err != nil {
		t.Fatal(err)
	}
	tt.Type("翻译")
	if err := tt.Focus("描述输入框"); err != nil {
		t.Fatal(err)
	}
	tt.Type("翻译选中的文字")
	if err := tt.Focus("链接模板输入框"); err != nil {
		t.Fatal(err)
	}
	tt.Type("mytools://tool/vocab?action=add&word={selection}")
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "item added", func() bool {
		settings, err := store.Load(context.Background())
		return err == nil && !ctrl.Dirty() && len(settings.Items) == 2 &&
			settings.Items[1].Label == "翻译" && settings.Items[1].Description == "翻译选中的文字" &&
			settings.Items[1].Icon == "link" && settings.Items[1].Link == "mytools://tool/vocab?action=add&word={selection}"
	})

	// Move and delete items from the UI; order persists immediately.
	if err := tt.Click("上移 2"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "moved up", func() bool { return ctrl.Draft().Items[0].Label == "翻译" && !ctrl.Dirty() })
	if err := tt.Click("下移 1"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "moved down", func() bool { return ctrl.Draft().Items[1].Label == "翻译" && !ctrl.Dirty() })

	if err := tt.Click("编辑 2"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "edit dialog", func() bool { return tt.HasText("编辑工具栏") })
	if err := tt.Focus("链接模板输入框"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("mytools://tool/vocab?action=add&word={bad}")
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "invalid link error", func() bool {
		items := ctrl.Draft().Items
		return len(items) == 2 && items[1].Link == "mytools://tool/vocab?action=add&word={bad}" &&
			tt.HasText("链接中只能使用 {selection} 占位符")
	})
	if !ctrl.Dirty() || ctrl.SaveError() == nil {
		t.Fatal("invalid save should keep draft dirty with error")
	}

	if err := tt.Click("删除项目 2"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "item removed", func() bool {
		settings, err := store.Load(context.Background())
		return err == nil && !ctrl.Dirty() && len(settings.Items) == 1 && len(ctrl.Draft().Items) == 1
	})
	if err := tt.Click("新增"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "add dialog reopened", func() bool { return tt.HasText("新增工具栏") })
	if err := tt.Focus("名称输入框"); err != nil {
		t.Fatal(err)
	}
	tt.Type("新项目")
	if err := tt.Focus("描述输入框"); err != nil {
		t.Fatal(err)
	}
	tt.Type("新项目描述")
	if err := tt.Focus("链接模板输入框"); err != nil {
		t.Fatal(err)
	}
	tt.Type("mytools://tool/vocab?action=add&word={selection}")
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "item re-added", func() bool {
		items := ctrl.Draft().Items
		return len(items) == 2 && items[1].Label == "新项目" && items[1].Description == "新项目描述" && !ctrl.Dirty()
	})

	// Edit an existing item through the modal and pick an icon.
	if err := tt.Click("编辑 1"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "edit dialog reopened", func() bool { return tt.HasText("编辑工具栏") })
	if err := tt.Click("选择图标"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "icon options", func() bool { return tt.HasText("link") })
	if err := tt.Click("link"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "icon persisted", func() bool {
		settings, err := store.Load(context.Background())
		return err == nil && !ctrl.Dirty() && len(settings.Items) == 2 &&
			settings.Items[0].Icon == "link" && settings.Items[1].Description == "新项目描述"
	})
	if !tt.HasText("新项目") {
		t.Fatalf("preview missing item: %v", tt.Texts())
	}
	if tt.HasExactText("保存") || tt.HasText("放弃更改") {
		t.Fatalf("page-level save and discard buttons should stay removed: %v", tt.Texts())
	}

	// Toggling enabled state persists immediately.
	if err := tt.Click("启用此项目 1"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "item disabled and saved", func() bool {
		settings, err := store.Load(context.Background())
		return err == nil && !ctrl.Dirty() && !settings.Items[0].Enabled
	})
	if err := tt.Click("启用此项目 1"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "item enabled and saved", func() bool {
		settings, err := store.Load(context.Background())
		return err == nil && !ctrl.Dirty() && settings.Items[0].Enabled
	})
}

func TestConfigFormExternalRefreshAndValidationRecovery(t *testing.T) {
	ctrl, store, tt := openConfig(t)
	waitConfig(t, tt, "form", func() bool { return tt.HasText("加入生词本") })

	// External change while clean refreshes the draft and preview.
	external := controller.Defaults()
	external.Items[0].Label = "外部更新"
	if err := store.Save(context.Background(), external); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "external refresh", func() bool {
		return ctrl.Draft().Items[0].Label == "外部更新" && tt.HasText("外部更新")
	})

	// An invalid edit stays in the draft with an error until fixed.
	if err := tt.Click("编辑 1"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "edit dialog", func() bool { return tt.HasText("编辑工具栏") })
	if err := tt.Focus("链接模板输入框"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("mytools://tool/vocab?action=add&word={bad}")
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "invalid edit saved to draft", func() bool {
		return ctrl.Dirty() && ctrl.SaveError() != nil && tt.HasText("链接中只能使用 {selection} 占位符")
	})

	external.Items[0].Label = "再次更新"
	if err := store.Save(context.Background(), external); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "external applied", func() bool { return ctrl.Settings().Items[0].Label == "再次更新" })
	if !ctrl.Dirty() || ctrl.Draft().Items[0].Label != "外部更新" {
		t.Fatal("external change overwrote dirty draft")
	}

	if err := tt.Click("编辑 1"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "edit dialog reopened", func() bool { return tt.HasText("编辑工具栏") })
	if err := tt.Focus("链接模板输入框"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("mytools://tool/vocab?action=add&word={selection}")
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "recovered and saved", func() bool {
		settings, err := store.Load(context.Background())
		return err == nil && !ctrl.Dirty() && ctrl.SaveError() == nil &&
			settings.Items[0].Label == "外部更新" && settings.Items[0].Link == "mytools://tool/vocab?action=add&word={selection}"
	})

	req := ctrl.LeaveConfirm()
	if req.Title == "" || req.Message == "" {
		t.Fatal("leave confirm missing localized text")
	}
}
