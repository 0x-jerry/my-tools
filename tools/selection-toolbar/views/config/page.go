package config

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"
)

// Page builds the tool's own configuration page.
func Page(ctrl *controller.Controller) func() {
	return func() {
		components.Install(ui.Current())
		ui.DynamicOn(components.SelectedLanguage, func(string) {
			m := locales.In(components.CurrentLocale())
			components.Page(func() {
				components.PageHeader(components.PageHeaderProps{
					Title:    m.SelectionToolbarTitle(),
					Subtitle: m.SelectionToolbarSummary(),
				})
				components.PageScroll(func() {
					Content(ctrl)()
				})
			})
		})
	}
}
