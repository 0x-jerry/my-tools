package content

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"
	"my-tools/tools/selection-toolbar/views/toolbar"
)

func previewCard(st *formState, m locales.Messages) {
	components.Card(func() {
		components.Column(components.Layout{
			FillWidth: true,
			Gap:       components.SpaceMedium,
		}, func() {
			components.Row(components.Layout{
				FillWidth: true,
				Between:   true,
				Gap:       components.SpaceMedium,
			}, func() {
				components.Column(components.Layout{
					Grow: true,
					Gap:  components.SpaceSmall,
				}, func() {
					components.Text(m.SelectionToolbarConfigPreview(), components.TextHeading)
					components.Text(m.SelectionToolbarConfigPreviewHint(), components.TextMuted)
				})
				components.Checkbox(components.CheckboxProps{
					Checked: st.showLabels,
					Label:   m.SelectionToolbarConfigPreviewShowLabel(),
					OnChange: func() {
						st.setShowToolbarLabel(st.showLabels.Peek())
					},
				})
			})
			ui.DynamicOn(st.previewVersion.Get, func(int) {
				settings := st.previewValue
				enabled := make([]controller.Item, 0, len(settings.Items))
				for _, item := range settings.Items {
					if item.Enabled {
						enabled = append(enabled, item)
					}
				}
				if len(enabled) > controller.MaxItems {
					enabled = enabled[:controller.MaxItems]
				}
				ui.DynamicOn(st.showLabels.Get, func(showToolbarLabel bool) {
					toolbar.Surface(func() {
						resolved := make([]previewItem, 0, len(enabled))
						for _, item := range enabled {
							info, ok := findAction(st.catalog, item.Action)
							if !ok {
								continue
							}
							resolved = append(resolved, previewItem{Item: item, Info: info})
						}
						if len(resolved) == 0 {
							toolbar.Message(m.SelectionToolbarConfigPreviewEmpty())
							return
						}
						toolbar.Panel(func() {
							for i, item := range resolved {
								if i > 0 {
									toolbar.Divider()
								}
								label := buttonLabel(item.Info, item.Label)
								var icon *ui.SVG
								glyph := ""
								if item.Icon != "" && components.IconExists(item.Icon) {
									icon = components.IconByName(item.Icon)
								} else {
									glyph = firstRune(label)
								}
								toolbar.Item(toolbar.ItemProps{
									Label:       label,
									Description: actionDescription(item.Info),
									Icon:        icon,
									Glyph:       glyph,
									HideLabel:   !showToolbarLabel,
								})
							}
						})
					})
				})
			})
		})
	})
}

func saveErrorAlert(st *formState) {
	ui.Show(func() bool { return st.saveErr.Get() != "" }, func() {
		components.Alert(func() string { return st.saveErr.Get() }, components.AlertError)
	})
}

func mountForm(ctrl *controller.Controller, catalog tool.ActionCatalog, render func(*formState, locales.Messages)) func() {
	return func() {
		st := newState(ctrl, catalog)
		c := ui.Current()
		st.attach(func(fn func()) { c.Post(fn) })
		ui.OnCleanup(st.close)
		ui.DynamicOn(components.SelectedLanguage, func(string) {
			m := locales.In(components.CurrentLocale())
			render(st, m)
		})
	}
}
