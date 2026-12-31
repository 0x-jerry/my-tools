package setting

import (
	"encoding/json"
	"strconv"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/tools/translate/controller"
	"my-tools/tools/translate/locales"
)

func View(settings *appsettings.Controller, model controller.SettingsModel) func() {
	return func() {
		initial := loadSettings(settings)
		unload := ui.NewSignal(strconv.Itoa(initial.UnloadMinutes))
		saveErr := ui.NewSignal("")
		var disposed atomic.Bool
		c := ui.Current()

		refresh := func() {
			if disposed.Load() {
				return
			}
			setIf(unload, strconv.Itoa(loadSettings(settings).UnloadMinutes))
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
			options := make([]components.SelectOption, 0, len(controller.UnloadMinutesOptions()))
			for _, minutes := range controller.UnloadMinutesOptions() {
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
									err = saveUnload(settings, model, minutes)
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

func loadSettings(settings *appsettings.Controller) controller.Settings {
	st, err := controller.ParseSettings(settings.ToolSettings(controller.ToolID))
	if err != nil {
		return controller.Defaults()
	}
	return st
}

func saveUnload(settings *appsettings.Controller, model controller.SettingsModel, minutes int) error {
	st := loadSettings(settings)
	st.UnloadMinutes = minutes
	raw, err := json.Marshal(st)
	if err != nil {
		return err
	}
	return settings.SetToolSettings(controller.ToolID, raw, model.Normalize)
}

func setIf[T comparable](sig *ui.Signal[T], value T) {
	if sig.Peek() != value {
		sig.Set(value)
	}
}
