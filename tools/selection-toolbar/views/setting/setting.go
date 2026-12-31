package setting

import (
	"context"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"
)

// Setting builds the selection-toolbar trigger form for the app settings page.
func Setting(provider func() controller.Store, listProcesses func() []Process) func() {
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
		st := newState(ctrl, listProcesses)
		c := ui.Current()
		st.attach(func(fn func()) { c.Post(fn) })
		ui.OnCleanup(func() {
			st.close()
			_ = ctrl.Close()
		})
		ui.DynamicOn(components.SelectedLanguage, func(string) {
			m := locales.In(components.CurrentLocale())
			st.render(m)
		})
	}
}
