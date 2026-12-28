package content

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
		mountForm(ctrl, func(st *formState, m locales.Messages) {
			components.Page(func() {
				components.PageHeader(components.PageHeaderProps{
					Title:    m.SelectionToolbarTitle(),
					Subtitle: m.SelectionToolbarSummary(),
					Actions: func() {
						renderAddButton(st, m)
					},
				})
				components.PageScroll(func() {
					renderContentForm(st, m)
				})
			})
		})()
	}
}
