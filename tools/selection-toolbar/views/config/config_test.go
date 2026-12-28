package config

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
			components.Page(func() {
				components.PageScroll(func() {
					Content(ctrl)()
				})
			})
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

func TestConfigFormEditsValidatesSavesAndDiscards(t *testing.T) {
	ctrl, store, tt := openConfig(t)
	waitConfig(t, tt, "form", func() bool {
		return tt.HasText("工具栏项目") && tt.HasText("工具栏预览") && tt.HasText("加入生词本")
	})
	if tt.HasText("触发方式") {
		t.Fatal("trigger configuration belongs in the settings view")
	}

	// Add, move, and delete an item from the UI.
	if err := tt.Click("添加项目"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "item added", func() bool { return len(ctrl.Draft().Items) == 2 })
	if err := tt.Click("上移 2"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "moved up", func() bool { return ctrl.Draft().Items[0].Label == "新项目" })
	if err := tt.Click("下移 1"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "moved down", func() bool { return ctrl.Draft().Items[1].Label == "新项目" })

	if err := tt.Focus("链接模板输入框 2"); err != nil {
		t.Fatal(err)
	}
	tt.Type("mytools://tool/vocab?action=add&word={bad}")
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "invalid link error", func() bool {
		return tt.HasText("链接中只能使用 {selection} 占位符")
	})
	if !ctrl.Dirty() || ctrl.SaveError() == nil {
		t.Fatal("invalid save should keep draft dirty with error")
	}

	if err := tt.Click("删除项目 2"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "item removed", func() bool { return len(ctrl.Draft().Items) == 1 })
	if err := tt.Click("添加项目"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "item re-added", func() bool { return len(ctrl.Draft().Items) == 2 })
	if err := tt.Focus("链接模板输入框 2"); err != nil {
		t.Fatal(err)
	}
	tt.Type("mytools://tool/vocab?action=add&word={selection}")
	waitConfig(t, tt, "valid link typed", func() bool {
		items := ctrl.Draft().Items
		return len(items) == 2 && items[1].Link == "mytools://tool/vocab?action=add&word={selection}"
	})

	// Pick an icon through the select.
	if err := tt.Click("图标选择 1"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "icon options", func() bool { return tt.HasText("link") })
	if err := tt.Click("link"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "icon chosen", func() bool { return ctrl.Draft().Items[0].Icon == "link" })

	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "saved", func() bool {
		settings, err := store.Load(context.Background())
		return err == nil && !ctrl.Dirty() && len(settings.Items) == 2 && settings.Items[0].Icon == "link"
	})
	if !tt.HasText("配置已保存") || !tt.HasText("新项目") {
		t.Fatalf("saved status or preview missing: %v", tt.Texts())
	}

	// Toggle an item's enabled state, then discard it.
	if err := tt.Click("启用此项目 1"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "item disabled in draft", func() bool { return !ctrl.Draft().Items[0].Enabled && ctrl.Dirty() })
	if err := tt.Click("放弃更改"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "discarded", func() bool { return !ctrl.Dirty() && ctrl.Draft().Items[0].Enabled })
}

func TestConfigFormExternalRefreshAndDirtyGuard(t *testing.T) {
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

	// Dirty edits survive an external update; applied settings still refresh.
	if err := tt.Click("启用此项目 1"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "dirty edit", func() bool { return !ctrl.Draft().Items[0].Enabled && ctrl.Dirty() })
	external.Items[0].Label = "再次更新"
	if err := store.Save(context.Background(), external); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "external applied", func() bool { return ctrl.Settings().Items[0].Label == "再次更新" })
	if !ctrl.Dirty() || ctrl.Draft().Items[0].Enabled || ctrl.Draft().Items[0].Label != "外部更新" {
		t.Fatal("external change overwrote dirty draft")
	}
	if err := tt.Click("放弃更改"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "restored applied", func() bool {
		return !ctrl.Dirty() && ctrl.Draft().Items[0].Enabled && ctrl.Draft().Items[0].Label == "再次更新"
	})

	req := ctrl.LeaveConfirm()
	if req.Title == "" || req.Message == "" {
		t.Fatal("leave confirm missing localized text")
	}
}
