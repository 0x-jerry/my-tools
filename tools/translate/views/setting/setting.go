package setting

import (
	"strconv"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/translate/controller"
	"my-tools/tools/translate/locales"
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
					label = m.TranslateUnloadOption1()
				case 5:
					label = m.TranslateUnloadOption5()
				case 10:
					label = m.TranslateUnloadOption10()
				case 30:
					label = m.TranslateUnloadOption30()
				}
				options = append(options, components.SelectOption{Value: strconv.Itoa(minutes), Label: label})
			}
			components.Column(components.Layout{FillWidth: true, Gap: components.SpaceMedium}, func() {
				ui.Show(func() bool { return saveErr.Get() != "" }, func() {
					components.Alert(func() string { return m.TranslateErrorSave(saveErr.Get()) }, components.AlertError)
				})
				components.SettingRowCard(components.SettingRowCardProps{
					Title:       m.TranslateSettingsUnloadHeading(),
					Description: m.TranslateSettingsUnloadDescription(),
					Suffix: func() {
						components.Select(components.SelectProps{
							Value:   unload,
							Label:   m.TranslateSettingsUnloadLabel(),
							Options: options,
							OnChange: func() {
								minutes, err := strconv.Atoi(unload.Peek())
								if err == nil {
									err = saveUnload(settings, codec, minutes)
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

func loadSettings(settings tool.Settings, codec tool.SettingsCodec[controller.Settings]) controller.Settings {
	return codec.Load(settings)
}

func saveUnload(settings tool.Settings, codec tool.SettingsCodec[controller.Settings], minutes int) error {
	return codec.Update(settings, func(st *controller.Settings) {
		st.UnloadMinutes = minutes
	})
}
