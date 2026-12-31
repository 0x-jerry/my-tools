package setting

import (
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/tools/input-visualizer/controller"
	"my-tools/tools/input-visualizer/locales"
)

// Setting builds the input visualizer settings section.
func Setting(settings *appsettings.Controller) func() {
	return func() {
		ctrl := controller.New(settings)
		view(ctrl)()
		ui.OnCleanup(func() { _ = ctrl.Close() })
	}
}

func view(ctrl *controller.Controller) func() {
	return func() {
		initial := ctrl.Settings()
		showKeyboard := ui.NewSignal(initial.ShowKeyboard)
		showMouse := ui.NewSignal(initial.ShowMouse)
		position := ui.NewSignal(initial.Position)
		saveErr := ui.NewSignal("")
		var disposed atomic.Bool
		c := ui.Current()

		refresh := func() {
			if disposed.Load() {
				return
			}
			s := ctrl.Settings()
			setBool(showKeyboard, s.ShowKeyboard)
			setBool(showMouse, s.ShowMouse)
			setString(position, s.Position)
		}
		unwatch := ctrl.WatchSettings(func() {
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
			components.Column(components.Layout{FillWidth: true, Gap: components.SpaceMedium}, func() {
				ui.Show(func() bool { return saveErr.Get() != "" }, func() {
					components.Alert(func() string { return m.IvContentSaveError(saveErr.Get()) }, components.AlertError)
				})
				components.SettingRowCard(components.SettingRowCardProps{
					Title:       m.IvSettingsKeyboardHeading(),
					Description: m.IvSettingsKeyboardDescription(),
					Suffix: func() {
						components.Switch(components.SwitchProps{
							Checked: showKeyboard,
							Label:   m.IvSettingsKeyboardLabel(),
							OnChange: func() {
								if err := ctrl.SetShowKeyboard(showKeyboard.Peek()); err != nil {
									setString(saveErr, err.Error())
									refresh()
									return
								}
								setString(saveErr, "")
							},
						})
					},
				})
				components.SettingRowCard(components.SettingRowCardProps{
					Title:       m.IvSettingsMouseHeading(),
					Description: m.IvSettingsMouseDescription(),
					Suffix: func() {
						components.Switch(components.SwitchProps{
							Checked: showMouse,
							Label:   m.IvSettingsMouseLabel(),
							OnChange: func() {
								if err := ctrl.SetShowMouse(showMouse.Peek()); err != nil {
									setString(saveErr, err.Error())
									refresh()
									return
								}
								setString(saveErr, "")
							},
						})
					},
				})
				components.SettingRowCard(components.SettingRowCardProps{
					Title:       m.IvSettingsPositionHeading(),
					Description: m.IvSettingsPositionDescription(),
					Suffix: func() {
						components.Select(components.SelectProps{
							Value:   position,
							Label:   m.IvSettingsPositionLabel(),
							Options: positionOptions(m),
							OnChange: func() {
								if err := ctrl.SetPosition(position.Peek()); err != nil {
									setString(saveErr, err.Error())
									refresh()
									return
								}
								setString(saveErr, "")
							},
						})
					},
				})
				components.Text(m.IvSettingsNote(), components.TextMuted)
			})
		})
	}
}

func setBool(sig *ui.Signal[bool], v bool) {
	if sig.Peek() != v {
		sig.Set(v)
	}
}

func setString(sig *ui.Signal[string], v string) {
	if sig.Peek() != v {
		sig.Set(v)
	}
}

func positionOptions(m locales.Messages) []components.SelectOption {
	return []components.SelectOption{
		{Value: controller.PositionTop, Label: m.IvPositionTop()},
		{Value: controller.PositionTopRight, Label: m.IvPositionTopRight()},
		{Value: controller.PositionRight, Label: m.IvPositionRight()},
		{Value: controller.PositionBottomRight, Label: m.IvPositionBottomRight()},
		{Value: controller.PositionBottom, Label: m.IvPositionBottom()},
		{Value: controller.PositionBottomLeft, Label: m.IvPositionBottomLeft()},
		{Value: controller.PositionLeft, Label: m.IvPositionLeft()},
		{Value: controller.PositionTopLeft, Label: m.IvPositionTopLeft()},
	}
}
