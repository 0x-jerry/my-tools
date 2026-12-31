package content

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"
)

// Page builds the tool's own configuration page.
func Page(ctrl *controller.Controller, catalog tool.ActionCatalog, host tool.Host) func() {
	return func() {
		mountForm(ctrl, catalog, func(st *formState, m locales.Messages) {
			components.Page(func() {
				components.PageHeader(components.PageHeaderProps{
					Title:    m.SelectionToolbarTitle(),
					Subtitle: m.SelectionToolbarSummary(),
					Actions: func() {
						components.Button(components.ButtonProps{
							Label:   m.SelectionToolbarSettingsButton(),
							Icon:    components.SettingsIcon(),
							Variant: components.ButtonSecondary,
							OnClick: func() {
								if host != nil {
									host.OpenSettings(controller.ToolID)
								}
							},
						})
					},
				})
				ui.DynamicOn(st.itemsVersion.Get, func(int) {
					if len(st.items) == 0 {
						components.Column(components.Layout{
							FillWidth: true,
							Grow:      true,
							Gap:       components.SpaceMedium,
						}, func() {
							saveErrorAlert(st)
							components.Spacer()
							components.EmptyState(components.EmptyStateProps{
								Icon:    components.IconByName("toolbar"),
								Message: m.SelectionToolbarConfigEmptyItems(),
							})
							components.Spacer()
						})
						return
					}
					components.Scroll(components.Layout{
						FillWidth: true,
					}, func() {
						components.Column(components.Layout{
							FillWidth: true,
							Gap:       components.SpaceMedium,
							PadBottom: 8,
						}, func() {
							saveErrorAlert(st)
							renderItems(st, m)
						})
					})
				})
				components.Row(components.Layout{
					FillWidth: true,
					PadTop:    12,
				}, func() {
					renderAddButton(st, m)
					components.Spacer()
				})
				components.Column(components.Layout{
					FillWidth: true,
					PadTop:    12,
				}, func() {
					previewCard(st, m)
				})
				renderEditorDialog(st, m)
			})
		})()
	}
}
