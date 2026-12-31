package settings

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
)

type systemSettings struct {
	tools        []ToolToggle
	restart      func()
	prefs        preferenceSignals
	startup      *Startup
	startupValue *ui.Signal[bool]
	startupError *ui.Signal[string]
	data         *DataActions
	dataSuccess  *ui.Signal[string]
	dataError    *ui.Signal[string]
	dataBusy     *ui.Signal[bool]
}

func (s systemSettings) render() {
	m := components.Messages()
	if len(s.tools) > 0 {
		toolsCard(s.tools, s.restart)
	}
	languageRow(s.prefs.language)
	components.SettingRowCard(components.SettingRowCardProps{
		Title:       m.AppearanceHeading(),
		Description: m.AppearanceDescription(),
		Suffix: func() {
			components.Segmented(components.SegmentedProps{
				Value: s.prefs.theme,
				Label: m.ThemeSelectLabel(),
				Options: []components.SegmentedOption{
					{Value: string(appsettings.ThemeSystem), Label: m.ThemeSystem()},
					{Value: string(appsettings.ThemeLight), Label: m.ThemeLight()},
					{Value: string(appsettings.ThemeDark), Label: m.ThemeDark()},
				},
			})
		},
		Children: func() {
			themePickerRow(s.prefs.light, s.prefs.dark)
			accentRow(s.prefs.accent)
		},
	})
	fontRow(s.prefs.font)
	fontSizeRow(s.prefs.fontSize)
	if s.startup != nil {
		startupRow(s.startupValue)
		ui.Show(func() bool { return s.startupError.Get() != "" }, func() {
			components.Alert(func() string { return m.SettingsStartupFailed(s.startupError.Get()) }, components.AlertError)
		})
	}
	components.SettingRowCard(components.SettingRowCardProps{
		Title:       m.UpdatesFrequencyHeading(),
		Description: m.UpdatesFrequencyDescription(),
		Suffix: func() {
			components.Select(components.SelectProps{
				Value: s.prefs.frequency,
				Label: m.UpdatesFrequencySelectLabel(),
				Options: []components.SelectOption{
					{Value: string(appsettings.UpdateFrequencyDaily), Label: m.UpdateFrequencyDaily()},
					{Value: string(appsettings.UpdateFrequencyWeekly), Label: m.UpdateFrequencyWeekly()},
					{Value: string(appsettings.UpdateFrequencyMonthly), Label: m.UpdateFrequencyMonthly()},
				},
			})
		},
	})
	if s.data != nil {
		dataCard(*s.data, s.dataSuccess, s.dataError, s.dataBusy)
		ui.Show(func() bool { return s.dataSuccess.Get() != "" }, func() {
			components.Alert(func() string { return s.dataSuccess.Get() }, components.AlertInfo)
		})
		ui.Show(func() bool { return s.dataError.Get() != "" }, func() {
			components.Alert(func() string { return s.dataError.Get() }, components.AlertError)
		})
	}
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
	components.Row(components.Layout{FillWidth: true}, func() {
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
