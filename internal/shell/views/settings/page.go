package settings

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/settings"
)

// Page builds the settings page for one controller.
func Page(ctrl *appsettings.Controller) func() {
	components.SelectLanguage(string(ctrl.Language()))
	return func() {
		theme := ui.NewSignal(string(ctrl.Theme()))
		lightTheme := ui.NewSignal(string(ctrl.LightTheme()))
		darkTheme := ui.NewSignal(string(ctrl.DarkTheme()))
		accent := ui.NewSignal(string(ctrl.Accent()))
		font := ui.NewSignal(ctrl.Font())
		fontSize := ui.NewSignal(strconv.Itoa(ctrl.FontSize()))
		language := ui.NewSignal(string(ctrl.Language()))
		frequency := ui.NewSignal(string(ctrl.UpdateFrequency()))
		vocabLanguage := ui.NewSignal(string(ctrl.VocabTargetLanguage()))
		dictionaryToggles := newDictionaryToggles(ctrl.VocabDictionaries())
		message := ui.NewSignal(ctrl.Message())
		section := ui.NewSignal("system")
		unwatch := ctrl.Watch(func() {
			prefs := ctrl.Preferences()
			if value := string(prefs.Theme); value != theme.Peek() {
				theme.Set(value)
			}
			if value := string(prefs.LightTheme); value != lightTheme.Peek() {
				lightTheme.Set(value)
			}
			if value := string(prefs.DarkTheme); value != darkTheme.Peek() {
				darkTheme.Set(value)
			}
			if value := string(prefs.Accent); value != accent.Peek() {
				accent.Set(value)
			}
			if value := prefs.Font; value != font.Peek() {
				font.Set(value)
			}
			if value := strconv.Itoa(prefs.FontSize); value != fontSize.Peek() {
				fontSize.Set(value)
			}
			if value := string(prefs.UpdateFrequency); value != frequency.Peek() {
				frequency.Set(value)
			}
			if value := string(prefs.Language); value != language.Peek() {
				language.Set(value)
			}
			components.SelectLanguage(string(prefs.Language))
			if value := string(prefs.VocabTargetLanguage); value != vocabLanguage.Peek() {
				vocabLanguage.Set(value)
			}
			for _, toggle := range dictionaryToggles {
				if on := containsString(prefs.VocabDictionaries, toggle.id); on != toggle.checked.Peek() {
					toggle.checked.Set(on)
				}
			}
			if value := ctrl.Message(); value != message.Peek() {
				message.Set(value)
			}
		})
		ui.OnCleanup(unwatch)
		ui.Watch(theme.Get, func(value, _ string) {
			if string(ctrl.Theme()) == value {
				return
			}
			if err := ctrl.SetTheme(appsettings.Theme(value)); err != nil {
				theme.Set(string(ctrl.Theme()))
			}
		})
		ui.Watch(lightTheme.Get, func(value, _ string) {
			if string(ctrl.LightTheme()) == value {
				return
			}
			if err := ctrl.SetLightTheme(appsettings.LightTheme(value)); err != nil {
				lightTheme.Set(string(ctrl.LightTheme()))
			}
		})
		ui.Watch(darkTheme.Get, func(value, _ string) {
			if string(ctrl.DarkTheme()) == value {
				return
			}
			if err := ctrl.SetDarkTheme(appsettings.DarkTheme(value)); err != nil {
				darkTheme.Set(string(ctrl.DarkTheme()))
			}
		})
		ui.Watch(accent.Get, func(value, _ string) {
			if string(ctrl.Accent()) == value {
				return
			}
			if err := ctrl.SetAccent(appsettings.AccentColor(value)); err != nil {
				accent.Set(string(ctrl.Accent()))
			}
		})
		ui.Watch(font.Get, func(value, _ string) {
			if ctrl.Font() == value {
				return
			}
			if err := ctrl.SetFont(value); err != nil {
				font.Set(ctrl.Font())
			}
		})
		ui.Watch(fontSize.Get, func(value, _ string) {
			size, err := strconv.Atoi(value)
			if err != nil || ctrl.FontSize() == size {
				return
			}
			if err := ctrl.SetFontSize(size); err != nil {
				fontSize.Set(strconv.Itoa(ctrl.FontSize()))
			}
		})
		ui.Watch(frequency.Get, func(value, _ string) {
			if string(ctrl.UpdateFrequency()) == value {
				return
			}
			if err := ctrl.SetUpdateFrequency(appsettings.UpdateFrequency(value)); err != nil {
				frequency.Set(string(ctrl.UpdateFrequency()))
			}
		})
		ui.Watch(language.Get, func(value, _ string) {
			if string(ctrl.Language()) == value {
				return
			}
			if err := ctrl.SetLanguage(appsettings.Language(value)); err != nil {
				language.Set(string(ctrl.Language()))
			}
		})
		ui.Watch(vocabLanguage.Get, func(value, _ string) {
			if string(ctrl.VocabTargetLanguage()) == value {
				return
			}
			if err := ctrl.SetVocabTargetLanguage(appsettings.VocabTargetLanguage(value)); err != nil {
				vocabLanguage.Set(string(ctrl.VocabTargetLanguage()))
			}
		})
		for _, toggle := range dictionaryToggles {
			toggle := toggle
			ui.Watch(toggle.checked.Get, func(value, _ bool) {
				ids := enabledDictionaryIDs(dictionaryToggles)
				if sameStrings(ids, ctrl.VocabDictionaries()) {
					return
				}
				if err := ctrl.SetVocabDictionaries(ids); err != nil {
					toggle.checked.Set(!value)
				}
			})
		}
		ui.DynamicOn(components.SelectedLanguage, func(string) {
			m := components.Messages()
			components.PageScroll(func() {
				components.PageHeader(components.PageHeaderProps{
					Title:    m.SettingsTitle(),
					Subtitle: m.SettingsSubtitle(),
					Actions: func() {
						components.Segmented(components.SegmentedProps{
							Value: section,
							Label: m.SettingsSectionLabel(),
							Options: []components.SegmentedOption{
								{Value: "system", Label: m.SettingsSectionSystem()},
								{Value: "vocab", Label: m.SettingsSectionVocab()},
							},
						})
					},
				})
				components.Column(components.Layout{
					FillWidth: true,
					Gap:       components.SpaceMedium,
				}, func() {
					ui.Show(func() bool { return section.Get() == "system" }, func() {
						components.Card(func() {
							languageRow(language)
						})
						components.Card(func() {
							components.Column(components.Layout{
								FillWidth: true,
								Gap:       components.SpaceMedium,
							}, func() {
								appearanceRow(theme)
								themePickerRow(lightTheme, darkTheme)
								accentRow(accent)
							})
						})
						components.Card(func() {
							fontRow(font)
						})
						components.Card(func() {
							fontSizeRow(fontSize)
						})
						components.Card(func() {
							components.Row(components.Layout{
								FillWidth: true,
								Gap:       components.SpaceLarge,
							}, func() {
								components.Column(components.Layout{
									Grow: true,
									Gap:  components.SpaceSmall,
								}, func() {
									components.Text(m.UpdatesFrequencyHeading(), components.TextHeading)
									components.Text(m.UpdatesFrequencyDescription(), components.TextMuted)
								})
								components.Column(components.Layout{
									Gap: components.SpaceSmall,
								}, func() {
									components.CustomSelect(components.CustomSelectProps{
										Value:    frequency,
										Label:    m.UpdatesFrequencySelectLabel(),
										MinWidth: 180,
										Options: []components.SelectOption{
											{Value: string(appsettings.UpdateFrequencyDaily), Label: m.UpdateFrequencyDaily()},
											{Value: string(appsettings.UpdateFrequencyWeekly), Label: m.UpdateFrequencyWeekly()},
											{Value: string(appsettings.UpdateFrequencyMonthly), Label: m.UpdateFrequencyMonthly()},
										},
									})
								})
							})
						})
					})
					ui.Show(func() bool { return section.Get() == "vocab" }, func() {
						components.Card(func() {
							targetLanguageRow(vocabLanguage)
						})
						components.Card(func() {
							dictionariesRow(dictionaryToggles)
						})
					})
					ui.Show(func() bool { return message.Get() != "" }, func() {
						components.Alert(func() string { return message.Get() }, components.AlertError)
					})
				})
			})
		})
	}
}

func appearanceRow(theme *ui.Signal[string]) {
	m := components.Messages()
	components.Row(components.Layout{
		FillWidth: true,
		Gap:       components.SpaceLarge,
	}, func() {
		components.Column(components.Layout{
			Grow: true,
			Gap:  components.SpaceSmall,
		}, func() {
			components.Text(m.AppearanceHeading(), components.TextHeading)
			components.Text(m.AppearanceDescription(), components.TextMuted)
		})
		components.Segmented(components.SegmentedProps{
			Value: theme,
			Label: m.ThemeSelectLabel(),
			Options: []components.SegmentedOption{
				{Value: string(appsettings.ThemeSystem), Label: m.ThemeSystem()},
				{Value: string(appsettings.ThemeLight), Label: m.ThemeLight()},
				{Value: string(appsettings.ThemeDark), Label: m.ThemeDark()},
			},
		})
	})
}

func themePickerRow(lightTheme, darkTheme *ui.Signal[string]) {
	m := components.Messages()
	components.Row(components.Layout{
		FillWidth: true,
		Gap:       components.SpaceLarge,
		Between:   true,
	}, func() {
		components.ThemePicker(components.ThemePickerProps{
			Value:   lightTheme,
			Label:   m.LightThemeSelectLabel(),
			Options: lightThemeOptions(),
		})
		components.ThemePicker(components.ThemePickerProps{
			Value:   darkTheme,
			Label:   m.DarkThemeSelectLabel(),
			Options: darkThemeOptions(),
		})
	})
}

func accentRow(accent *ui.Signal[string]) {
	components.Row(components.Layout{
		FillWidth: true,
	}, func() {
		components.Spacer()
		components.AccentPicker(components.AccentPickerProps{
			Value: accent,
			Label: components.Messages().AccentSelectLabel(),
		})
	})
}

func lightThemeOptions() []components.ThemeOption {
	m := components.Messages()
	return themeOptions(false, []components.ThemeOption{
		{Value: components.ThemeIDLight, Label: m.ThemeStandard(), Name: m.ThemeNameLightStandard()},
		{Value: components.ThemeIDBeige, Label: m.ThemeBeige(), Name: m.ThemeNameLightBeige()},
	})
}

func darkThemeOptions() []components.ThemeOption {
	m := components.Messages()
	return themeOptions(true, []components.ThemeOption{
		{Value: components.ThemeIDDark, Label: m.ThemeStandard(), Name: m.ThemeNameDarkStandard()},
	})
}

func themeOptions(dark bool, options []components.ThemeOption) []components.ThemeOption {
	for i := range options {
		def, ok := components.ThemeByID(options[i].Value)
		if !ok || def.Theme().Dark != dark {
			continue
		}
		options[i].Theme = def.Theme()
	}
	return options
}
