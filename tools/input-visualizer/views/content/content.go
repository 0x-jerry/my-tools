package content

import (
	stdruntime "runtime"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/input-visualizer/controller"
	"my-tools/tools/input-visualizer/locales"
)

// Page builds the input visualizer tool page.
func Page(ctrl *controller.Controller, host tool.Host) func() {
	return func() {
		initial := ctrl.Settings()
		enabled := ui.NewSignal(initial.Enabled)
		showKeyboard := ui.NewSignal(initial.ShowKeyboard)
		showMouse := ui.NewSignal(initial.ShowMouse)
		position := ui.NewSignal(initial.Position)
		highlightColor := ui.NewSignal(initial.HighlightColor)
		status := ui.NewSignal(controller.StatusOff)
		statusErr := ui.NewSignal("")
		saveErr := ui.NewSignal("")
		var disposed atomic.Bool
		c := ui.Current()

		refresh := func() {
			if disposed.Load() {
				return
			}
			s := ctrl.Settings()
			components.SetSignal(enabled, s.Enabled)
			components.SetSignal(showKeyboard, s.ShowKeyboard)
			components.SetSignal(showMouse, s.ShowMouse)
			components.SetSignal(position, s.Position)
			components.SetSignal(highlightColor, s.HighlightColor)
			st, errMsg := ctrl.Status()
			components.SetSignal(status, st)
			components.SetSignal(statusErr, errMsg)
		}
		unwatchStatus := ctrl.WatchStatus(func() {
			if disposed.Load() {
				return
			}
			c.Post(refresh)
		})
		unwatchSettings := ctrl.WatchSettings(func() {
			if disposed.Load() {
				return
			}
			c.Post(refresh)
		})
		ui.OnCleanup(func() {
			disposed.Store(true)
			unwatchStatus()
			unwatchSettings()
		})
		watchHighlightColor(ctrl, highlightColor, saveErr)

		ui.DynamicOn(components.SelectedLanguage, func(string) {
			m := locales.In(components.CurrentLocale())
			components.Page(func() {
				components.PageHeader(components.PageHeaderProps{
					Title:    m.IvTitle(),
					Subtitle: m.IvSummary(),
					MetaIcon: components.IconByName("keyboard"),
					Meta:     func() string { return statusLabel(m, status.Get()) },
				})
				components.Scroll(components.Layout{
					FillWidth: true,
					Grow:      true,
					Gap:       components.SpaceMedium,
					PadRight:  14,
				}, func() {
					controlCard(m, ctrl, enabled, status, statusErr, saveErr)
					displayTypeCard(m, ctrl, showKeyboard, showMouse, saveErr, refresh)
					positionCard(m, ctrl, position, saveErr, refresh)
					colorCard(m, highlightColor)
					previewCard(m, highlightColor)
					privacyCard(m)
				})
			})
		})
	}
}

func controlCard(m locales.Messages, ctrl *controller.Controller, enabled *ui.Signal[bool],
	status *ui.Signal[controller.Status], statusErr, saveErr *ui.Signal[string]) {
	supported := stdruntime.GOOS == "windows"
	components.SettingRowCard(components.SettingRowCardProps{
		Title:       m.IvContentEnableHeading(),
		Description: m.IvContentEnableDescription(),
		Suffix: func() {
			components.Switch(components.SwitchProps{
				Checked:  enabled,
				Label:    m.IvContentEnableLabel(),
				HideText: true,
				Disabled: func() bool {
					return !supported || status.Get() == controller.StatusUnsupported
				},
				OnChange: func() {
					desired := enabled.Peek()
					if err := ctrl.SetEnabled(desired); err != nil {
						components.SetSignal(enabled, ctrl.Settings().Enabled)
						components.SetSignal(saveErr, err.Error())
						return
					}
					components.SetSignal(saveErr, "")
				},
			})
		},
		Children: func() {
			if !supported {
				components.Alert(func() string { return m.IvContentUnsupported() }, components.AlertError)
			}
			ui.Show(func() bool { return saveErr.Get() != "" }, func() {
				components.Alert(func() string { return m.IvContentSaveError(saveErr.Get()) }, components.AlertError)
			})
			ui.Show(func() bool {
				return status.Get() == controller.StatusNoContent
			}, func() {
				components.Text(m.IvContentNoContentNotice(), components.TextMuted)
			})
			ui.Show(func() bool {
				return status.Get() == controller.StatusFailed && statusErr.Get() != ""
			}, func() {
				components.Alert(func() string { return m.IvContentErrorDetail(statusErr.Get()) }, components.AlertError)
				components.Button(components.ButtonProps{
					Label:   m.IvRetryButton(),
					Variant: components.ButtonSecondary,
					OnClick: func() { ctrl.Retry() },
				})
			})
		},
	})
}

func displayTypeCard(m locales.Messages, ctrl *controller.Controller, showKeyboard, showMouse *ui.Signal[bool],
	saveErr *ui.Signal[string], refresh func()) {
	components.SettingRowCard(components.SettingRowCardProps{
		Title:       m.IvContentTypeHeading(),
		Description: m.IvContentTypeDescription(),
		Suffix: func() {
			components.Row(components.Layout{Gap: components.SpaceMedium}, func() {
				components.Checkbox(components.CheckboxProps{
					Checked: showMouse,
					Label:   m.IvSettingsMouseHeading(),
					OnChange: func() {
						saveOption(saveErr, refresh, func() error {
							return ctrl.SetShowMouse(showMouse.Peek())
						})
					},
				})
				components.Checkbox(components.CheckboxProps{
					Checked: showKeyboard,
					Label:   m.IvSettingsKeyboardHeading(),
					OnChange: func() {
						saveOption(saveErr, refresh, func() error {
							return ctrl.SetShowKeyboard(showKeyboard.Peek())
						})
					},
				})
			})
		},
	})
}

func positionCard(m locales.Messages, ctrl *controller.Controller, position *ui.Signal[string],
	saveErr *ui.Signal[string], refresh func()) {
	components.SettingRowCard(components.SettingRowCardProps{
		Title:       m.IvSettingsPositionHeading(),
		Description: m.IvSettingsPositionDescription(),
		Suffix: func() {
			components.Select(components.SelectProps{
				Value:   position,
				Label:   m.IvSettingsPositionLabel(),
				Options: positionOptions(m),
				OnChange: func() {
					saveOption(saveErr, refresh, func() error {
						return ctrl.SetPosition(position.Peek())
					})
				},
			})
		},
	})
}

func saveOption(saveErr *ui.Signal[string], refresh func(), apply func() error) {
	if err := apply(); err != nil {
		components.SetSignal(saveErr, err.Error())
		refresh()
		return
	}
	components.SetSignal(saveErr, "")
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

func privacyCard(m locales.Messages) {
	components.Card(func() {
		components.Text(m.IvContentPrivacyHeading(), components.TextHeading)
		components.Text(m.IvContentPrivacyBody(), components.TextMuted)
	})
}

func statusLabel(m locales.Messages, s controller.Status) string {
	switch s {
	case controller.StatusNoContent:
		return m.IvContentStatusNoContent()
	case controller.StatusRunning:
		return m.IvContentStatusRunning()
	case controller.StatusFailed:
		return m.IvContentStatusFailed()
	case controller.StatusUnsupported:
		return m.IvContentStatusUnsupported()
	}
	return m.IvContentStatusOff()
}
