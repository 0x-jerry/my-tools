package settings

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/settings"
)

// Page builds the settings page for one controller.
func Page(ctrl *appsettings.Controller) func() {
	return func() {
		theme := ui.NewSignal(string(ctrl.Theme()))
		lightTheme := ui.NewSignal(string(ctrl.LightTheme()))
		darkTheme := ui.NewSignal(string(ctrl.DarkTheme()))
		accent := ui.NewSignal(string(ctrl.Accent()))
		font := ui.NewSignal(ctrl.Font())
		fontSize := ui.NewSignal(strconv.Itoa(ctrl.FontSize()))
		frequency := ui.NewSignal(string(ctrl.UpdateFrequency()))
		message := ui.NewSignal(ctrl.Message())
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
		components.PageScroll(func() {
			components.PageHeader(components.PageHeaderProps{
				Title:    "设置",
				Subtitle: "调整应用的外观与行为。",
			})
			components.Column(components.Layout{
				FillWidth: true,
				Gap:       components.SpaceMedium,
			}, func() {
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
							components.Text("更新", components.TextHeading)
							components.Text("自动检查更新会在后台运行；频率修改后下次启动生效。", components.TextMuted)
						})
						components.Column(components.Layout{
							Gap: components.SpaceSmall,
						}, func() {
							components.CustomSelect(components.CustomSelectProps{
								Value:    frequency,
								Label:    "更新频率选择",
								MinWidth: 180,
								Options: []components.SelectOption{
									{Value: string(appsettings.UpdateFrequencyDaily), Label: "每天"},
									{Value: string(appsettings.UpdateFrequencyWeekly), Label: "每周"},
									{Value: string(appsettings.UpdateFrequencyMonthly), Label: "每月"},
								},
							})
						})
					})
				})
				ui.Show(func() bool { return message.Get() != "" }, func() {
					components.Alert(func() string { return message.Get() }, components.AlertError)
				})
			})
		})
	}
}

func appearanceRow(theme *ui.Signal[string]) {
	components.Row(components.Layout{
		FillWidth: true,
		Gap:       components.SpaceLarge,
	}, func() {
		components.Column(components.Layout{
			Grow: true,
			Gap:  components.SpaceSmall,
		}, func() {
			components.Text("外观", components.TextHeading)
			components.Text("主题会立即应用并保存，下次启动继续使用。", components.TextMuted)
		})
		components.Segmented(components.SegmentedProps{
			Value: theme,
			Label: "主题选择",
			Options: []components.SegmentedOption{
				{Value: string(appsettings.ThemeSystem), Label: "跟随系统"},
				{Value: string(appsettings.ThemeLight), Label: "浅色"},
				{Value: string(appsettings.ThemeDark), Label: "深色"},
			},
		})
	})
}

func themePickerRow(lightTheme, darkTheme *ui.Signal[string]) {
	components.Row(components.Layout{
		FillWidth: true,
		Gap:       components.SpaceLarge,
		Between:   true,
	}, func() {
		components.ThemePicker(components.ThemePickerProps{
			Value:   lightTheme,
			Label:   "浅色主题选择",
			Options: lightThemeOptions(),
		})
		components.ThemePicker(components.ThemePickerProps{
			Value:   darkTheme,
			Label:   "深色主题选择",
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
			Label: "主题色选择",
		})
	})
}

func lightThemeOptions() []components.ThemeOption {
	return themeOptions(false, map[string]string{
		components.ThemeIDLight: "标准",
		components.ThemeIDBeige: "米色",
	}, "浅色")
}

func darkThemeOptions() []components.ThemeOption {
	return themeOptions(true, map[string]string{
		components.ThemeIDDark: "标准",
	}, "深色")
}

func themeOptions(dark bool, labels map[string]string, prefix string) []components.ThemeOption {
	var options []components.ThemeOption
	for _, def := range components.Themes() {
		if def.Theme().Dark != dark {
			continue
		}
		label, ok := labels[def.ID]
		if !ok {
			continue
		}
		options = append(options, components.ThemeOption{
			Value: def.ID,
			Label: label,
			Name:  prefix + label,
			Theme: def.Theme(),
		})
	}
	return options
}
