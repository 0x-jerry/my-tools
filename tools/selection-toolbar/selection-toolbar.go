//go:generate go tool mygo generate .

package selectiontoolbar

import (
	"errors"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/database"
	"my-tools/internal/tool"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"
	"my-tools/tools/selection-toolbar/views/content"
	"my-tools/tools/selection-toolbar/views/runtime"
	"my-tools/tools/selection-toolbar/views/setting"
	"my-tools/tools/selection-toolbar/views/tray"
)

// Tool is the selection-toolbar tool definition registered by tools.
func Tool() tool.Definition {
	var store controller.Store
	return tool.Definition{
		ID:      controller.ToolID,
		Icon:    "text-cursor",
		Name:    locales.SelectionToolbarTitle,
		Summary: locales.SelectionToolbarSummary,
		Tags: func() []string {
			return []string{locales.SelectionToolbarTagSelection(), locales.SelectionToolbarTagToolbar()}
		},
		Settings: controller.QuickSettingsModel{},
		Open: func(env tool.Env) (tool.Controller, error) {
			db, err := env.DB(env.Ctx)
			if err != nil {
				return nil, err
			}
			if err := database.Migrate(env.Ctx, db, controller.ToolID); err != nil {
				return nil, err
			}
			store = controller.NewConfigStore(controller.NewSQLiteStore(db), env.Settings)
			ctrl, err := controller.NewController(env.Ctx, store)
			if err != nil {
				return nil, err
			}
			return ctrl, nil
		},
		Activate: func(ctrl tool.Controller, host tool.Host) (func(), error) {
			c, ok := ctrl.(*controller.Controller)
			if !ok {
				return nil, errors.New("selection-toolbar: unexpected controller")
			}
			return runtime.Activate(c, host)
		},
		ContentView: func(ctrl tool.Controller, host tool.Host) (func(), bool) {
			c, ok := ctrl.(*controller.Controller)
			if !ok {
				return nil, false
			}
			return content.Page(c), true
		},
		SettingView: func(_ *appsettings.Controller) func() {
			return setting.Setting(func() controller.Store { return store })
		},
		TrayView: func(host tool.Host) func() {
			return tray.View(host)
		},
	}
}
