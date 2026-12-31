package settings

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
)

// ToolSection is a tool-owned settings section on the settings page.
type ToolSection struct {
	ID    string
	Label func() string
	View  func(*appsettings.Controller) func()
}

// PageProps describes the settings page content.
type PageProps struct {
	Controller *appsettings.Controller
	Sections   []ToolSection
	Tools      []ToolToggle
	Startup    *Startup
	Data       *DataActions
	Restart    func()
	Section    func() string
}

// Page builds the settings page for one controller.
func Page(p PageProps) func() {
	ctrl := p.Controller
	sections := p.Sections
	tools := p.Tools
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
		message := ui.NewSignal(ctrl.Message())
		startup := ui.NewSignal(startupInitialValue(p.Startup))
		startupError := ui.NewSignal("")
		dataSuccess := ui.NewSignal("")
		dataError := ui.NewSignal("")
		dataBusy := ui.NewSignal(false)
		initialSection := "system"
		if p.Section != nil {
			initialSection = resolveSection(sections, ui.Untrack(p.Section))
		}
		section := ui.NewSignal(initialSection)
		if p.Section != nil {
			ui.Watch(p.Section, func(next, _ string) {
				section.Set(resolveSection(sections, next))
			})
		}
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
			if value := ctrl.Message(); value != message.Peek() {
				message.Set(value)
			}
			for _, tool := range tools {
				if enabled := !ctrl.ToolDisabled(tool.ID); enabled != tool.Enabled.Peek() {
					tool.Enabled.Set(enabled)
				}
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
		if p.Startup != nil && p.Startup.Set != nil {
			current := startup.Peek()
			ui.Watch(startup.Get, func(value, _ bool) {
				if value == current {
					return
				}
				if err := p.Startup.Set(value); err != nil {
					startupError.Set(err.Error())
					startup.Set(current)
					return
				}
				current = value
				startupError.Set("")
			})
		}
		for _, tool := range tools {
			ui.Watch(tool.Enabled.Get, func(value, _ bool) {
				if ctrl.ToolDisabled(tool.ID) == !value {
					return
				}
				if tool.OnChange != nil {
					tool.OnChange(value)
				}
			})
		}
		ui.DynamicOn(components.SelectedLanguage, func(string) {
			m := components.Messages()
			components.Page(func() {
				var actions func()
				if len(sections) > 0 {
					actions = func() {
						options := []components.SegmentedOption{
							{Value: "system", Label: m.SettingsSectionSystem()},
						}
						for _, toolSection := range sections {
							label := toolSection.ID
							if toolSection.Label != nil {
								label = toolSection.Label()
							}
							options = append(options, components.SegmentedOption{
								Value: toolSection.ID,
								Label: label,
							})
						}
						components.Segmented(components.SegmentedProps{
							Value:   section,
							Label:   m.SettingsSectionLabel(),
							Options: options,
						})
					}
				}
				components.PageHeader(components.PageHeaderProps{
					Title:    m.SettingsTitle(),
					Subtitle: m.SettingsSubtitle(),
					Actions:  actions,
				})
				components.Scroll(components.Layout{
					PadRight: 14,
				}, func() {
					components.Column(components.Layout{
						FillWidth: true,
						Gap:       components.SpaceMedium,
					}, func() {
						ui.Show(func() bool { return section.Get() == "system" }, func() {
							if len(tools) > 0 {
								toolsCard(tools, p.Restart)
							}
							languageRow(language)
							components.SettingRowCard(components.SettingRowCardProps{
								Title:       m.AppearanceHeading(),
								Description: m.AppearanceDescription(),
								Suffix: func() {
									components.Segmented(components.SegmentedProps{
										Value: theme,
										Label: m.ThemeSelectLabel(),
										Options: []components.SegmentedOption{
											{Value: string(appsettings.ThemeSystem), Label: m.ThemeSystem()},
											{Value: string(appsettings.ThemeLight), Label: m.ThemeLight()},
											{Value: string(appsettings.ThemeDark), Label: m.ThemeDark()},
										},
									})
								},
								Children: func() {
									themePickerRow(lightTheme, darkTheme)
									accentRow(accent)
								},
							})
							fontRow(font)
							fontSizeRow(fontSize)
							if p.Startup != nil {
								startupRow(startup)
								ui.Show(func() bool { return startupError.Get() != "" }, func() {
									components.Alert(func() string { return m.SettingsStartupFailed(startupError.Get()) }, components.AlertError)
								})
							}
							components.SettingRowCard(components.SettingRowCardProps{
								Title:       m.UpdatesFrequencyHeading(),
								Description: m.UpdatesFrequencyDescription(),
								Suffix: func() {
									components.Select(components.SelectProps{
										Value: frequency,
										Label: m.UpdatesFrequencySelectLabel(),
										Options: []components.SelectOption{
											{Value: string(appsettings.UpdateFrequencyDaily), Label: m.UpdateFrequencyDaily()},
											{Value: string(appsettings.UpdateFrequencyWeekly), Label: m.UpdateFrequencyWeekly()},
											{Value: string(appsettings.UpdateFrequencyMonthly), Label: m.UpdateFrequencyMonthly()},
										},
									})
								},
							})
							if p.Data != nil {
								dataCard(*p.Data, dataSuccess, dataError, dataBusy)
								ui.Show(func() bool { return dataSuccess.Get() != "" }, func() {
									components.Alert(func() string { return dataSuccess.Get() }, components.AlertInfo)
								})
								ui.Show(func() bool { return dataError.Get() != "" }, func() {
									components.Alert(func() string { return dataError.Get() }, components.AlertError)
								})
							}
						})
						for _, toolSection := range sections {
							ui.Show(func() bool { return section.Get() == toolSection.ID }, func() {
								toolSection.View(ctrl)()
							})
						}
						ui.Show(func() bool { return message.Get() != "" }, func() {
							components.Alert(func() string { return message.Get() }, components.AlertError)
						})
					})
				})
			})
		})
	}
}

func resolveSection(sections []ToolSection, id string) string {
	for _, section := range sections {
		if section.ID == id {
			return id
		}
	}
	return "system"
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
