package setting

import (
	"strconv"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/tts/controller"
	"my-tools/tools/tts/locales"
)

func View(settings tool.Settings, model controller.SettingsModel) func() {
	return func() {
		codec := controller.SettingsCodec(model)
		initial := codec.Load(settings)
		unload := ui.NewSignal(strconv.Itoa(initial.UnloadMinutes))
		saveErr := ui.NewSignal("")
		var disposed atomic.Bool
		c := ui.Current()

		refresh := func() {
			if disposed.Load() {
				return
			}
			components.SetSignal(unload, strconv.Itoa(codec.Load(settings).UnloadMinutes))
		}
		unwatch := settings.Watch(func() {
			if disposed.Load() {
				return
			}
			c.Post(refresh)
		})
		ui.OnCleanup(func() {
			disposed.Store(true)
			unwatch()
		})

		ui.DynamicOn(components.SelectedLanguage, func(string) {
			m := locales.In(components.CurrentLocale())
			options := make([]components.SelectOption, 0, len(tool.UnloadMinutesOptions()))
			for _, minutes := range tool.UnloadMinutesOptions() {
				label := ""
				switch minutes {
				case 1:
					label = m.TtsUnloadOption1()
				case 5:
					label = m.TtsUnloadOption5()
				case 10:
					label = m.TtsUnloadOption10()
				case 30:
					label = m.TtsUnloadOption30()
				}
				options = append(options, components.SelectOption{Value: strconv.Itoa(minutes), Label: label})
			}
			components.Column(components.Layout{FillWidth: true, Gap: components.SpaceMedium}, func() {
				ui.Show(func() bool { return saveErr.Get() != "" }, func() {
					components.Alert(func() string { return m.TtsErrorSave(saveErr.Get()) }, components.AlertError)
				})
				components.SettingRowCard(components.SettingRowCardProps{
					Title:       m.TtsSettingsUnloadHeading(),
					Description: m.TtsSettingsUnloadDescription(),
					Suffix: func() {
						components.Select(components.SelectProps{
							Value:   unload,
							Label:   m.TtsSettingsUnloadLabel(),
							Options: options,
							OnChange: func() {
								minutes, err := strconv.Atoi(unload.Peek())
								if err == nil {
									err = codec.Update(settings, func(st *controller.Settings) {
										st.UnloadMinutes = minutes
									})
								}
								if err != nil {
									saveErr.Set(err.Error())
								} else {
									saveErr.Set("")
								}
								refresh()
							},
						})
					},
				})
			})
		})
	}
}
