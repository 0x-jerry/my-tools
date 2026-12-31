package content

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/input-visualizer/controller"
	"my-tools/tools/input-visualizer/locales"
)

func colorCard(m locales.Messages, highlight *ui.Signal[string]) {
	components.SettingRowCard(components.SettingRowCardProps{
		Title:       m.IvSettingsColorHeading(),
		Description: m.IvSettingsColorDescription(),
		Suffix: func() {
			components.ColorPicker(components.ColorPickerProps{
				Value: highlight,
				Label: m.IvSettingsColorHeading(),
			})
		},
	})
}

func watchHighlightColor(ctrl *controller.Controller, highlight, saveErr *ui.Signal[string]) {
	ui.Watch(highlight.Get, func(value, _ string) {
		current := ctrl.Settings().HighlightColor
		if current == value {
			return
		}
		if err := ctrl.SetHighlightColor(value); err != nil {
			components.SetSignal(saveErr, err.Error())
			components.SetSignal(highlight, current)
			return
		}
		components.SetSignal(saveErr, "")
	})
}
