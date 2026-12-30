package setting

import (
	"context"
	stdruntime "runtime"
	"strconv"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/tools/asr/adapter"
	"my-tools/tools/asr/controller"
	"my-tools/tools/asr/locales"
)

// Setting builds the ASR settings section.
func Setting(settings *appsettings.Controller, specs []adapter.Spec, uiConfig adapter.UI) func() {
	return func() {
		ctrl := controller.NewWithSpecs(context.Background(), settings, specs)
		view(ctrl, specs, uiConfig)()
		ui.OnCleanup(func() { _ = ctrl.Close() })
	}
}

// View renders settings backed by an existing controller.
func View(ctrl *controller.Controller) func() {
	return view(ctrl, ctrl.Engines(), ctrl.UI())
}

func view(ctrl *controller.Controller, specs []adapter.Spec, uiConfig adapter.UI) func() {
	return func() {
		initial := ctrl.Settings()
		lang := ui.NewSignal(initial.Language)
		shortcut := ui.NewSignal(parseShortcut(initial.Hotkey))
		unload := ui.NewSignal(strconv.Itoa(initial.UnloadMinutes))
		actionErr := ui.NewSignal("")
		saveErr := ui.NewSignal("")
		var disposed atomic.Bool
		c := ui.Current()

		refresh := func() {
			if disposed.Load() {
				return
			}
			settings := ctrl.Settings()
			setIf(lang, settings.Language)
			setIf(shortcut, parseShortcut(settings.Hotkey))
			setIf(unload, strconv.Itoa(settings.UnloadMinutes))
			if err := ctrl.SaveError(); err != nil {
				setIf(saveErr, err.Error())
			} else {
				setIf(saveErr, "")
			}
		}
		unwatch := ctrl.Subscribe(func() {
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
			unloadOptions := make([]components.SelectOption, 0, len(controller.UnloadMinutesOptions()))
			for _, minutes := range controller.UnloadMinutesOptions() {
				label := ""
				switch minutes {
				case 1:
					label = m.AsrUnloadOption1()
				case 5:
					label = m.AsrUnloadOption5()
				case 10:
					label = m.AsrUnloadOption10()
				case 30:
					label = m.AsrUnloadOption30()
				}
				unloadOptions = append(unloadOptions, components.SelectOption{Value: strconv.Itoa(minutes), Label: label})
			}
			components.Column(components.Layout{FillWidth: true, Gap: components.SpaceMedium}, func() {
				if stdruntime.GOOS != "windows" {
					components.Alert(func() string { return m.AsrContentUnsupported() }, components.AlertError)
				}
				ui.Show(func() bool { return actionErr.Get() == "hotkey" }, func() {
					components.Alert(func() string { return m.AsrErrorHotkey() }, components.AlertError)
				})
				ui.Show(func() bool { return saveErr.Get() != "" }, func() {
					components.Alert(func() string { return m.AsrErrorSave(saveErr.Get()) }, components.AlertError)
				})
				components.SettingRowCard(components.SettingRowCardProps{
					Title:       m.AsrSettingsLanguageHeading(),
					Description: m.AsrSettingsLanguageDescription(),
					Suffix: func() {
						components.Select(components.SelectProps{
							Value:   lang,
							Label:   m.AsrSettingsLanguageLabel(),
							Options: languageOptions(m, activeSpec(ctrl, specs), uiConfig, components.CurrentLocale()),
							OnChange: func() {
								if err := ctrl.SetLanguage(lang.Peek()); err != nil {
									actionErr.Set("")
									saveErr.Set(err.Error())
								} else {
									actionErr.Set("")
								}
								refresh()
							},
						})
					},
				})
				components.SettingRowCard(components.SettingRowCardProps{
					Title:       m.AsrSettingsHotkeyHeading(),
					Description: m.AsrSettingsHotkeyDescription(),
					Suffix: func() {
						components.ShortcutRecorder(components.ShortcutRecorderProps{
							Value:       shortcut,
							Label:       m.AsrSettingsHotkeyLabel(),
							Placeholder: m.AsrSettingsHotkeyPlaceholder(),
							OnChange: func() {
								if err := ctrl.SetHotkey(shortcut.Peek().Accelerator()); err != nil {
									actionErr.Set("hotkey")
								} else {
									actionErr.Set("")
								}
								refresh()
							},
						})
					},
				})
				components.SettingRowCard(components.SettingRowCardProps{
					Title:       m.AsrSettingsUnloadHeading(),
					Description: m.AsrSettingsUnloadDescription(),
					Suffix: func() {
						components.Select(components.SelectProps{
							Value:   unload,
							Label:   m.AsrSettingsUnloadLabel(),
							Options: unloadOptions,
							OnChange: func() {
								minutes, err := strconv.Atoi(unload.Peek())
								if err == nil {
									err = ctrl.SetUnloadMinutes(minutes)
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

func setIf[T comparable](sig *ui.Signal[T], value T) {
	if sig.Peek() != value {
		sig.Set(value)
	}
}

func parseShortcut(raw string) ui.KeyShortcut {
	sc, err := ui.ParseKeyShortcut(raw)
	if err != nil {
		return ui.KeyShortcut{}
	}
	return sc
}

func activeSpec(ctrl *controller.Controller, specs []adapter.Spec) adapter.Spec {
	engine := ctrl.Settings().Engine
	for _, spec := range specs {
		if spec.ID == engine {
			return spec
		}
	}
	if len(specs) > 0 {
		return specs[0]
	}
	return adapter.Spec{}
}

func languageOptions(m locales.Messages, spec adapter.Spec, uiConfig adapter.UI, locale string) []components.SelectOption {
	options := []components.SelectOption{{Value: controller.LanguageAuto, Label: m.AsrLanguageAuto()}}
	for _, lang := range spec.Languages {
		label := lang.Code
		if uiConfig != nil {
			label = uiConfig.LanguageName(locale, lang.Code)
		}
		options = append(options, components.SelectOption{Value: lang.Code, Label: label})
	}
	return options
}
