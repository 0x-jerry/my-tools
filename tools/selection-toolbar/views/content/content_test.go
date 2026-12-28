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
	"my-tools/internal/tool"
	"my-tools/tools/selection-toolbar/controller"
)

type fakeCatalog struct {
	actions []tool.ActionInfo
}

func (c fakeCatalog) Actions() []tool.ActionInfo { return c.actions }
func (c fakeCatalog) Invoke(string, tool.ActionRequest) error {
	return nil
}

func testCatalog() fakeCatalog {
	return fakeCatalog{actions: []tool.ActionInfo{
		{ID: controller.DeepLinkActionID, Name: func() string { return "打开外部链接" }, Description: func() string { return "使用模板打开其他应用" }},
		{ID: "system/copy", Name: func() string { return "复制" }, Description: func() string { return "复制选中文字" }},
	}}
}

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

func configTester(ctrl *controller.Controller, catalog tool.ActionCatalog) *ui.Tester {
	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			components.Install(ui.Current())
			Page(ctrl, catalog)()
		})
	}
	return ui.NewTester(view, 980, 1800)
}

func openConfig(t *testing.T) (*controller.Controller, *controller.ConfigStore, fakeCatalog, *ui.Tester) {
	t.Helper()
	store := openConfigStore(t)
	ctrl, err := controller.NewController(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ctrl.Close() })
	catalog := testCatalog()
	return ctrl, store, catalog, configTester(ctrl, catalog)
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

func TestConfigAddsActionAndValidatesTemplate(t *testing.T) {
	ctrl, store, _, tt := openConfig(t)
	waitConfig(t, tt, "empty form", func() bool {
		return tt.HasText("工具栏预览") && tt.HasText("没有已启用的工具栏项目")
	})
	if tt.HasText("加入生词本") || tt.HasText("新增工具栏") {
		t.Fatal("default toolbar item should not exist")
	}

	if err := tt.Click("新增"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "add dialog", func() bool { return tt.HasText("新增工具栏") })
	if err := tt.Click("选择动作"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "action option", func() bool { return tt.HasText("打开外部链接") })
	if err := tt.Click("打开外部链接"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "template field", func() bool { return tt.HasText("外部链接模板") })
	if err := tt.Focus("外部链接模板输入框"); err != nil {
		t.Fatal(err)
	}
	tt.Type("https://example.com/search?q={selection}")
	if err := tt.Focus("名称输入框"); err != nil {
		t.Fatal(err)
	}
	tt.Type("搜索")
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "item saved", func() bool {
		settings, err := store.Load(context.Background())
		return err == nil && !ctrl.Dirty() && len(settings.Items) == 1 &&
			settings.Items[0].Action == controller.DeepLinkActionID &&
			settings.Items[0].Label == "搜索" &&
			controller.DeepLinkTemplate(settings.Items[0].Config) == "https://example.com/search?q={selection}"
	})

	if err := tt.Click("编辑 1"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "edit dialog", func() bool { return tt.HasText("编辑工具栏") })
	if err := tt.Focus("外部链接模板输入框"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("file:///tmp/{selection}")
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "invalid template", func() bool {
		return len(ctrl.Draft().Items) == 1 && ctrl.SaveError() != nil && tt.Texts() != nil
	})

	if err := tt.Click("删除项目 1"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "item removed", func() bool {
		settings, err := store.Load(context.Background())
		return err == nil && len(settings.Items) == 0
	})
}

func TestConfigKeepsUnavailableAction(t *testing.T) {
	store := openConfigStore(t)
	ctrl, err := controller.NewController(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	defer ctrl.Close()
	ctrl.AddItem(controller.Item{Action: "tool/missing/run", Label: "旧按钮", Icon: "book", Config: []byte(`{}`), Enabled: true})
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	tt := configTester(ctrl, testCatalog())
	waitConfig(t, tt, "unavailable item", func() bool {
		return tt.HasText("旧按钮") && tt.HasText("动作不可用")
	})
	if err := tt.Click("删除项目 1"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "unavailable item removed", func() bool { return len(ctrl.Draft().Items) == 0 })
}
