package settings

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/settings"
)

// Page builds the settings page for one controller.
func Page(ctrl *appsettings.Controller) func() {
	return func() {
		theme := ui.NewSignal(string(ctrl.Theme()))
		message := ui.NewSignal(ctrl.Message())
		unwatch := ctrl.Watch(func() {
			if value := string(ctrl.Theme()); value != theme.Peek() {
				theme.Set(value)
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
					components.Text("外观", components.TextHeading)
					components.Text("主题会立即应用并保存，下次启动继续使用。", components.TextMuted)
					components.Field(components.FieldProps{
						Label: "主题",
						Children: func() {
							components.CustomSelect(components.CustomSelectProps{
								Value: theme,
								Label: "主题选择",
								Options: []components.SelectOption{
									{Value: string(appsettings.ThemeSystem), Label: "跟随系统"},
									{Value: string(appsettings.ThemeLight), Label: "浅色"},
									{Value: string(appsettings.ThemeDark), Label: "深色"},
								},
							})
						},
					})
					ui.Show(func() bool { return message.Get() != "" }, func() {
						components.Alert(func() string { return message.Get() }, components.AlertError)
					})
				})
			})
		})
	}
}
