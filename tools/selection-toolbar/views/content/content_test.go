package content

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/database"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/views/toolbar"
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

func configTester(ctrl *controller.Controller, width, height float32) *ui.Tester {
	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			components.Install(ui.Current())
			Page(ctrl)()
		})
	}
	return ui.NewTester(view, width, height)
}

func openConfig(t *testing.T) (*controller.Controller, *controller.ConfigStore, *ui.Tester) {
	t.Helper()
	store := openConfigStore(t)
	ctrl, err := controller.NewController(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ctrl.Close() })
	return ctrl, store, configTester(ctrl, 980, 1800)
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

func TestPreviewNamesToggle(t *testing.T) {
	ctrl, store, tt := openConfig(t)
	waitConfig(t, tt, "preview", func() bool { return tt.HasText("工具栏预览") })

	box, ok := tt.AccessByRole(ui.RoleCheckBox, "显示名称")
	if !ok {
		t.Fatal("preview names checkbox not found")
	}
	if box.Checked || ctrl.Settings().ShowToolbarLabel {
		t.Fatal("preview names checkbox should default to unchecked")
	}
	compact, ok := tt.AccessByRole(ui.RoleButton, "加入生词本")
	if !ok {
		t.Fatal("preview toolbar item not found")
	}
	if compact.UnclippedBounds.W >= toolbar.ItemHeight*2 {
		t.Fatalf("unchecked preview should only show the icon: %+v", compact.UnclippedBounds)
	}

	if err := tt.Click("显示名称"); err != nil {
		t.Fatal(err)
	}
	waitConfig(t, tt, "names shown", func() bool {
		info, ok := tt.AccessByRole(ui.RoleCheckBox, "显示名称")
		if !ok || !info.Checked || !ctrl.Settings().ShowToolbarLabel {
			return false
		}
		settings, err := store.Load(context.Background())
		return err == nil && settings.ShowToolbarLabel
	})
	expanded, ok := tt.AccessByRole(ui.RoleButton, "加入生词本")
	if !ok {
		t.Fatal("preview toolbar item missing after toggle")
	}
	if expanded.UnclippedBounds.W <= compact.UnclippedBounds.W {
		t.Fatalf("toolbar item did not widen with its name: compact=%+v expanded=%+v",
			compact.UnclippedBounds, expanded.UnclippedBounds)
	}
}

func TestConfigCardsScrollWithFixedPreview(t *testing.T) {
	store := openConfigStore(t)
	settings := controller.Defaults()
	settings.Items = nil
	for i := range 8 {
		settings.Items = append(settings.Items, controller.Item{
			Label:   fmt.Sprintf("项目 %d", i+1),
			Icon:    "book",
			Link:    "mytools://tool/vocab?action=add&word={selection}",
			Enabled: true,
		})
	}
	if err := store.Save(context.Background(), settings); err != nil {
		t.Fatal(err)
	}
	ctrl, err := controller.NewController(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ctrl.Close() })
	tt := configTester(ctrl, 980, 560)
	waitConfig(t, tt, "items and preview", func() bool {
		return tt.HasText("工具栏预览") && tt.HasText("项目 8")
	})

	if tt.HasText("链接模板") {
		t.Fatal("card should not show the link template row")
	}
	up, ok1 := tt.Find("上移 1")
	down, ok2 := tt.Find("下移 1")
	edit, ok3 := tt.Find("编辑 1")
	del, ok4 := tt.Find("删除项目 1")
	if !ok1 || !ok2 || !ok3 || !ok4 {
		t.Fatalf("row actions missing: up=%v down=%v edit=%v delete=%v", ok1, ok2, ok3, ok4)
	}
	for _, action := range []ui.Rect{down, edit, del} {
		if action.Y != up.Y {
			t.Fatalf("row actions are not on one line: up=%+v action=%+v", up, action)
		}
	}
	label, ok := tt.Find("项目 1")
	if !ok || edit.X <= label.X {
		t.Fatalf("row action not placed to the right of text: label=%+v ok=%v edit=%+v", label, ok, edit)
	}

	preview, ok := tt.Find("工具栏预览")
	if !ok {
		t.Fatal("preview title not found")
	}
	first, ok := tt.Find("编辑 1")
	if !ok {
		t.Fatal("first card action not found")
	}
	tt.Wheel(ui.Point{X: 500, Y: 220}, 0, 200, false, 0)
	tt.Advance(time.Second)
	previewAfter, ok := tt.Find("工具栏预览")
	if !ok {
		t.Fatal("preview title missing after scroll")
	}
	if diff := previewAfter.Y - preview.Y; diff > 0.5 || diff < -0.5 {
		t.Fatalf("preview moved with scrolling: before=%+v after=%+v", preview, previewAfter)
	}
	firstAfter, ok := tt.Find("编辑 1")
	if !ok || firstAfter.Y >= first.Y {
		t.Fatalf("middle list did not scroll: before=%+v after=%+v found=%v", first, firstAfter, ok)
	}
}

func TestPreviewTooltipShowsName(t *testing.T) {
	_, _, tt := openConfig(t)
	waitConfig(t, tt, "preview", func() bool { return tt.HasText("工具栏预览") })

	info, ok := tt.AccessByRole(ui.RoleButton, "加入生词本")
	if !ok {
		t.Fatal("preview toolbar item not found")
	}
	count := func() int {
		total := 0
		for _, text := range tt.Texts() {
			if text == "加入生词本" {
				total++
			}
		}
		return total
	}
	before := count()
	rect := info.UnclippedBounds
	tt.MoveTo(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	tt.Advance(time.Second)
	if after := count(); after <= before {
		t.Fatalf("tooltip did not show the item name: before=%d after=%d texts=%v", before, after, tt.Texts())
	}
}
