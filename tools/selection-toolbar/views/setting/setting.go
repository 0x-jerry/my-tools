package setting

import (
	"context"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"
	"my-tools/tools/selection-toolbar/views/config"
)

// Setting builds the selection-toolbar trigger form for the app settings page.
func Setting(provider func() controller.Store) func() {
	return func() {
		var store controller.Store
		if provider != nil {
			store = provider()
		}
		ctrl, err := controller.NewController(context.Background(), store)
		if err != nil {
			ui.DynamicOn(components.SelectedLanguage, func(string) {
				m := locales.In(components.CurrentLocale())
				components.Alert(func() string { return m.SelectionToolbarErrorSave(err.Error()) }, components.AlertError)
			})
			return
		}
		ui.OnCleanup(func() { _ = ctrl.Close() })
		config.Triggers(ctrl)()
	}
}
