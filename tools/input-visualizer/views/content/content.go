package content

import (
	stdruntime "runtime"
	"sync/atomic"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/components/inputvisual"
	"my-tools/internal/tool"
	"my-tools/tools/input-visualizer/controller"
	"my-tools/tools/input-visualizer/locales"
)

// Page builds the input visualizer tool page.
func Page(ctrl *controller.Controller, host tool.Host) func() {
	return func() {
		initial := ctrl.Settings()
		enabled := ui.NewSignal(initial.Enabled)
		status := ui.NewSignal(controller.StatusOff)
		statusErr := ui.NewSignal("")
		saveErr := ui.NewSignal("")
		var disposed atomic.Bool
		c := ui.Current()

		refresh := func() {
			if disposed.Load() {
				return
			}
			setBool(enabled, ctrl.Settings().Enabled)
			st, errMsg := ctrl.Status()
			setStatus(status, st)
			setString(statusErr, errMsg)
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
				}, func() {
					controlCard(m, ctrl, enabled, status, statusErr, saveErr)
					privacyCard(m)
					previewCard(m)
				})
			})
		})
	}
}

func controlCard(m locales.Messages, ctrl *controller.Controller, enabled *ui.Signal[bool],
	status *ui.Signal[controller.Status], statusErr, saveErr *ui.Signal[string]) {
	supported := stdruntime.GOOS == "windows"
	components.SettingRowCard(components.SettingRowCardProps{
		Title:       m.IvContentEnableLabel(),
		Description: m.IvContentEnableDescription(),
		Suffix: func() {
			components.Switch(components.SwitchProps{
				Checked: enabled,
				Label:   m.IvContentEnableLabel(),
				Disabled: func() bool {
					return !supported || status.Get() == controller.StatusUnsupported
				},
				OnChange: func() {
					desired := enabled.Peek()
					if err := ctrl.SetEnabled(desired); err != nil {
						setBool(enabled, ctrl.Settings().Enabled)
						setString(saveErr, err.Error())
						return
					}
					setString(saveErr, "")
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
			components.Row(components.Layout{FillWidth: true, Gap: components.SpaceSmall, Between: true}, func() {
				components.Text(m.IvContentStatusHeading(), components.TextHeading)
				ui.DynamicOn(status.Get, func(s controller.Status) {
					components.Badge(statusLabel(m, s), statusTone(s))
				})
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

func privacyCard(m locales.Messages) {
	components.Card(func() {
		components.Text(m.IvContentPrivacyHeading(), components.TextHeading)
		components.Text(m.IvContentPrivacyBody(), components.TextMuted)
	})
}

func previewCard(m locales.Messages) {
	components.Card(func() {
		components.Text(m.IvContentPreviewHeading(), components.TextHeading)
		components.Text(m.IvContentPreviewDescription(), components.TextMuted)
		components.Column(components.Layout{GapPX: 10, AlignTop: true}, func() {
			components.Text(m.IvContentPreviewCompleted(), components.TextCaption)
			components.Column(components.Layout{GapPX: 6, AlignTop: true}, func() {
				components.Row(components.Layout{GapPX: 6, Wrap: true}, func() {
					inputvisual.Keycap("Ctrl", true)
					inputvisual.Keycap("Shift", true)
					inputvisual.Keycap("A", true)
				})
				components.Row(components.Layout{GapPX: 6, Wrap: true}, func() {
					inputvisual.Keycap("E", false)
					inputvisual.Keycap("N", false)
					inputvisual.Keycap("T", false)
				})
				components.Row(components.Layout{GapPX: 8, Wrap: true}, func() {
					inputvisual.MouseIcon(inputvisual.MouseIconProps{
						Size: 72, Label: m.IvMouseIdle(),
					})
					inputvisual.MouseIcon(inputvisual.MouseIconProps{
						State: inputvisual.MouseIconState{Scrolling: true, Scroll: inputvisual.ScrollUp},
						Size:  72, Label: m.IvScrollUp(),
					})
					inputvisual.MouseIcon(inputvisual.MouseIconProps{
						State: inputvisual.MouseIconState{Middle: true},
						Size:  72, Label: m.IvMouseMiddle(),
					})
					inputvisual.MouseIcon(inputvisual.MouseIconProps{
						State: inputvisual.MouseIconState{Left: true},
						Size:  72, Label: m.IvMouseLeft(),
					})
				})
			})
		})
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

func statusTone(s controller.Status) components.BadgeTone {
	switch s {
	case controller.StatusRunning:
		return components.BadgeSuccess
	case controller.StatusFailed, controller.StatusUnsupported:
		return components.BadgeDanger
	case controller.StatusNoContent:
		return components.BadgeWarning
	}
	return components.BadgeNeutral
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

func setStatus(sig *ui.Signal[controller.Status], v controller.Status) {
	if sig.Peek() != v {
		sig.Set(v)
	}
}
