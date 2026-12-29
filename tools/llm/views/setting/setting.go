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
		initial := current()
		pin := ui.NewSignal(initial.PinChat)
		sendMode := ui.NewSignal(initial.SendMode)
		save := func(settings controller.Settings) error {
			if ctrl == nil {
				return nil
			}
			raw, err := json.Marshal(settings)
			if err != nil {
				return err
			}
			return ctrl.SetToolSettings(controller.ToolID, raw, controller.SettingsModel{}.Normalize)
		}
		if ctrl != nil {
			unwatch := ctrl.Watch(func() {
				next := current()
				if next.PinChat != pin.Peek() {
					pin.Set(next.PinChat)
				}
				if next.SendMode != sendMode.Peek() {
					sendMode.Set(next.SendMode)
				}
			})
			ui.OnCleanup(unwatch)
		}
		ui.Watch(pin.Get, func(value, prev bool) {
			settings := current()
			if value == settings.PinChat {
				return
			}
			settings.PinChat = value
			if err := save(settings); err != nil {
				saveErr.Set(err.Error())
				pin.Set(prev)
				return
			}
			saveErr.Set("")
		})
		ui.Watch(sendMode.Get, func(value, prev string) {
			settings := current()
			if value == settings.SendMode {
				return
			}
			settings.SendMode = controller.NormalizeSendMode(value)
			if err := save(settings); err != nil {
				saveErr.Set(err.Error())
				sendMode.Set(prev)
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
			components.SettingRowCard(components.SettingRowCardProps{
				Title: m.LlmSettingsSendModeTitle(), Description: m.LlmSettingsSendModeDescription(),
				Suffix: func() {
					components.Select(components.SelectProps{
						Value: sendMode, Label: m.LlmSettingsSendModeTitle(),
						Options: []components.SelectOption{
							{Value: controller.SendModeEnter, Label: m.LlmSettingsSendModeEnter()},
							{Value: controller.SendModeAltEnter, Label: m.LlmSettingsSendModeAltEnter()},
						},
					})
				},
			})
			ui.Show(func() bool { return saveErr.Get() != "" }, func() {
				components.Alert(m.LlmSettingsSaveError(), components.AlertError)
			})
		})
	}
}
