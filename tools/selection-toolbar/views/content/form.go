package content

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"
)

func previewCard(st *formState, m locales.Messages) {
	components.Card(func() {
		components.Column(components.Layout{
			FillWidth: true,
			Gap:       components.SpaceMedium,
		}, func() {
			components.Column(components.Layout{
				FillWidth: true,
				Gap:       components.SpaceSmall,
			}, func() {
				components.Text(m.SelectionToolbarConfigPreview(), components.TextHeading)
				components.Text(m.SelectionToolbarConfigPreviewHint(), components.TextMuted)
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
				components.ToolbarSurface(func() {
					if len(enabled) == 0 {
						components.ToolbarMessage(m.SelectionToolbarConfigPreviewEmpty())
						return
					}
					components.ToolbarPanel(func() {
						for i, item := range enabled {
							if i > 0 {
								components.ToolbarDivider()
							}
							var icon *ui.SVG
							glyph := ""
							if item.Icon != "" && components.IconExists(item.Icon) {
								icon = components.IconByName(item.Icon)
							} else {
								glyph = firstRune(item.Label)
							}
							components.ToolbarItem(components.ToolbarItemProps{
								Label:       item.Label,
								Description: item.Description,
								Icon:        icon,
								Glyph:       glyph,
							})
						}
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

func renderContentForm(st *formState, m locales.Messages) {
	components.Column(components.Layout{
		FillWidth: true,
		Gap:       components.SpaceMedium,
	}, func() {
		saveErrorAlert(st)
		renderItems(st, m)
		previewCard(st, m)
		renderEditorDialog(st, m)
	})
}

func mountForm(ctrl *controller.Controller, render func(*formState, locales.Messages)) func() {
	return func() {
		st := newState(ctrl)
		c := ui.Current()
		st.attach(func(fn func()) { c.Post(fn) })
		ui.OnCleanup(st.close)
		ui.DynamicOn(components.SelectedLanguage, func(string) {
			m := locales.In(components.CurrentLocale())
			render(st, m)
		})
	}
}

// Content builds the toolbar items and preview form for the tool page.
func Content(ctrl *controller.Controller) func() {
	return mountForm(ctrl, renderContentForm)
}
