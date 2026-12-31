package setting

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/llm/controller"
	"my-tools/tools/llm/locales"
)

func Setting(ctrl tool.Settings) func() {
	return func() {
		saveErr := ui.NewSignal("")
		codec := controller.SettingsCodec()
		current := func() controller.Settings {
			return codec.Load(ctrl)
		}
		initial := current()
		pin := ui.NewSignal(initial.PinChat)
		sendMode := ui.NewSignal(initial.SendMode)
		save := func(settings controller.Settings) error {
			return codec.Save(ctrl, settings)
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
