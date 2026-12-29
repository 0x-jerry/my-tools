package setting

import (
	"encoding/json"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/tools/llm/controller"
	"my-tools/tools/llm/locales"
)

func Setting(ctrl *appsettings.Controller) func() {
	return func() {
		saveErr := ui.NewSignal("")
		current := func() controller.Settings {
			if ctrl == nil {
				return controller.DefaultSettings()
			}
			settings, err := controller.ParseSettings(ctrl.ToolSettings(controller.ToolID))
			if err != nil {
				return controller.DefaultSettings()
			}
			return settings
		}
		pin := ui.NewSignal(current().PinChat)
		var unwatch func()
		if ctrl != nil {
			unwatch = ctrl.Watch(func() {
				value := current().PinChat
				if value != pin.Peek() {
					pin.Set(value)
				}
			})
			ui.OnCleanup(func() {
				if unwatch != nil {
					unwatch()
				}
			})
		}
		ui.Watch(pin.Get, func(value, prev bool) {
			if value == current().PinChat {
				return
			}
			if ctrl == nil {
				return
			}
			settings := current()
			settings.PinChat = value
			raw, err := json.Marshal(settings)
			if err == nil {
				err = ctrl.SetToolSettings(controller.ToolID, raw, controller.SettingsModel{}.Normalize)
			}
			if err != nil {
				saveErr.Set(err.Error())
				pin.Set(prev)
				return
			}
			saveErr.Set("")
		})
		ui.DynamicOn(components.SelectedLanguage, func(string) {
			m := locales.In(components.CurrentLocale())
			components.SettingRowCard(components.SettingRowCardProps{
				Title: m.LlmSettingsPinChatTitle(), Description: m.LlmSettingsPinChatDescription(),
				Suffix: func() {
					components.Switch(components.SwitchProps{
						Checked: pin, Label: m.LlmSettingsPinChatTitle(), HideText: true,
					})
				},
			})
			ui.Show(func() bool { return saveErr.Get() != "" }, func() {
				components.Alert(m.LlmSettingsSaveError(), components.AlertError)
			})
		})
	}
}
