package update

import (
	"errors"
	"fmt"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	updatecontroller "my-tools/internal/controller/update"
)

func formatMB(bytes int64) string {
	if bytes < 0 {
		bytes = 0
	}
	return fmt.Sprintf("%.1fMB", float64(bytes)/(1024*1024))
}

func buttonProps(s updatecontroller.Snapshot, ctrl *updatecontroller.Controller, compact bool) components.ButtonProps {
	m := components.Messages()
	variant := components.ButtonPrimary
	if compact {
		variant = components.ButtonGhost
	}
	props := components.ButtonProps{Variant: variant}
	switch s.State {
	case updatecontroller.StateChecking:
		props.Label = m.CheckingUpdates()
		props.Disabled = func() bool { return true }
	case updatecontroller.StateAvailable:
		props.Label = m.DownloadVersion(s.Version)
		props.OnClick = ctrl.StartDownload
	case updatecontroller.StateDownloading:
		if s.Total > 0 {
			props.Label = m.DownloadProgress(formatMB(s.Downloaded), formatMB(s.Total))
		} else {
			props.Label = formatMB(s.Downloaded)
		}
		props.Disabled = func() bool { return true }
	case updatecontroller.StateReady:
		props.Label = m.RestartApp()
		props.OnClick = ctrl.Relaunch
	default:
		props.Label = m.CheckUpdates()
		props.OnClick = ctrl.StartCheck
		if !compact {
			props.Icon = components.RotateIcon()
		}
	}
	return props
}

// Control renders the update button bound to ctrl. compact fits the tray footer.
func Control(ctrl *updatecontroller.Controller, compact bool) ui.Element {
	m := components.Messages()
	if ctrl == nil {
		variant := components.ButtonPrimary
		if compact {
			variant = components.ButtonGhost
		}
		return components.Button(components.ButtonProps{
			Label:    m.CheckUpdates(),
			Variant:  variant,
			Disabled: func() bool { return true },
		})
	}
	revision := ui.NewSignal(0)
	ui.OnCleanup(ctrl.Watch(func() {
		revision.Set(revision.Peek() + 1)
	}))
	return components.Row(components.Layout{GapPX: 0}, func() {
		ui.DynamicOn(revision.Get, func(int) {
			s := ctrl.Snapshot()
			if s.Err != nil && errors.Is(s.Err, updatecontroller.ErrUnavailable) {
				return
			}
			components.Button(buttonProps(s, ctrl, compact))
		})
	})
}

// Status renders the update notice or error line, if any.
func Status(ctrl *updatecontroller.Controller) ui.Element {
	if ctrl == nil {
		return components.Row(components.Layout{GapPX: 0}, func() {})
	}
	revision := ui.NewSignal(0)
	ui.OnCleanup(ctrl.Watch(func() {
		revision.Set(revision.Peek() + 1)
	}))
	return components.Row(components.Layout{GapPX: 0}, func() {
		ui.DynamicOn(revision.Get, func(int) {
			s := ctrl.Snapshot()
			if message, variant := statusText(s); message != "" {
				components.Text(message, variant)
			}
		})
	})
}

func statusText(s updatecontroller.Snapshot) (string, components.TextVariant) {
	m := components.Messages()
	switch {
	case s.Err != nil && errors.Is(s.Err, updatecontroller.ErrUnavailable):
		return m.UpdateUnavailable(), components.TextError
	case s.Err != nil && s.ErrorKind == updatecontroller.ErrorInstall:
		return m.UpdateInstallFailed(s.Err.Error()), components.TextError
	case s.Err != nil:
		return m.UpdateCheckFailed(s.Err.Error()), components.TextError
	case s.Notice == updatecontroller.NoticeUpToDate:
		return m.UpToDate(), components.TextMuted
	}
	return "", components.TextMuted
}
