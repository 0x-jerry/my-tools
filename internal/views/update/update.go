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

type buttonKey struct {
	state       updatecontroller.State
	version     string
	unsupported bool
}

func downloadLabel(s updatecontroller.Snapshot) string {
	m := components.Messages()
	if s.Total > 0 {
		return m.DownloadProgress(formatMB(s.Downloaded), formatMB(s.Total))
	}
	return formatMB(s.Downloaded)
}

func versionLabel(version string) string {
	if version == "" {
		return components.Messages().DevVersion()
	}
	return "v" + version
}

func buttonVariant(compact bool) components.ButtonVariant {
	if compact {
		return components.ButtonGhost
	}
	return components.ButtonSecondary
}

func buttonProps(s updatecontroller.Snapshot, ctrl *updatecontroller.Controller, version string, compact bool) components.ButtonProps {
	m := components.Messages()
	props := components.ButtonProps{Variant: buttonVariant(compact)}
	switch s.State {
	case updatecontroller.StateChecking:
		props.Label = m.CheckingUpdates()
		props.Icon = components.LoaderCircleIcon()
		props.IconSpin = true
		props.Disabled = func() bool { return true }
	case updatecontroller.StateAvailable:
		props.Label = m.DownloadVersion(s.Version)
		props.Icon = components.ArrowDownToLineIcon()
		props.OnClick = ctrl.StartDownload
	case updatecontroller.StateDownloading:
		props.Label = downloadLabel(s)
		props.Icon = components.LoaderCircleIcon()
		props.IconSpin = true
		props.Disabled = func() bool { return true }
	case updatecontroller.StateReady:
		props.Label = m.RestartApp()
		props.Icon = components.PowerIcon()
		props.OnClick = ctrl.Relaunch
	default:
		props.Label = versionLabel(version)
		props.AccessibleLabel = m.CheckUpdates()
		props.Icon = components.RotateIcon()
		props.OnClick = ctrl.StartCheck
	}
	return props
}

// Control renders the update button bound to ctrl. compact fits the tray footer.
func Control(ctrl *updatecontroller.Controller, version string, compact bool) ui.Element {
	m := components.Messages()
	if ctrl == nil {
		return components.Button(components.ButtonProps{
			Label:           versionLabel(version),
			AccessibleLabel: m.CheckUpdates(),
			Variant:         buttonVariant(compact),
			Icon:            components.RotateIcon(),
			Disabled:        func() bool { return true },
		})
	}
	revision := ui.NewSignal(0)
	ui.OnCleanup(ctrl.Watch(func() {
		revision.Set(revision.Peek() + 1)
	}))
	return components.Row(components.Layout{GapPX: 0}, func() {
		ui.DynamicOnFunc(func() buttonKey {
			revision.Get()
			s := ctrl.Snapshot()
			return buttonKey{
				state:       s.State,
				version:     s.Version,
				unsupported: s.Err != nil && errors.Is(s.Err, updatecontroller.ErrUnavailable),
			}
		}, func(key buttonKey) {
			if key.unsupported {
				components.Button(components.ButtonProps{
					Label:    versionLabel(version),
					Variant:  buttonVariant(compact),
					Icon:     components.RotateIcon(),
					Disabled: func() bool { return true },
				})
				return
			}
			props := buttonProps(ctrl.Snapshot(), ctrl, version, compact)
			if key.state == updatecontroller.StateDownloading {
				props.Label = ""
				props.LabelFunc = func() string {
					revision.Get()
					return downloadLabel(ctrl.Snapshot())
				}
			}
			components.Button(props)
		}, func(a, b buttonKey) bool { return a == b })
	})
}

// Status renders the update notice or error line, if any.
func Status(ctrl *updatecontroller.Controller, onViewError ...func()) ui.Element {
	if ctrl == nil {
		return components.Row(components.Layout{GapPX: 0}, func() {})
	}
	viewError := ctrl.ShowErrorDetails
	if len(onViewError) > 0 && onViewError[0] != nil {
		viewError = onViewError[0]
	}
	revision := ui.NewSignal(0)
	ui.OnCleanup(ctrl.Watch(func() {
		revision.Set(revision.Peek() + 1)
	}))
	return components.Row(components.Layout{GapPX: 8}, func() {
		ui.DynamicOn(revision.Get, func(int) {
			s := ctrl.Snapshot()
			if s.Err != nil {
				components.Button(components.ButtonProps{
					Label:   components.Messages().ViewErrorDetails(),
					Variant: components.ButtonDangerGhost,
					OnClick: viewError,
				})
				return
			}
			if s.Notice == updatecontroller.NoticeUpToDate {
				components.Text(components.Messages().UpToDate(), components.TextMuted)
			}
		})
	})
}

// ErrorDetails renders the current update error for the details dialog.
func ErrorDetails(ctrl *updatecontroller.Controller) ui.Element {
	if ctrl == nil {
		return components.Row(components.Layout{GapPX: 0}, func() {})
	}
	message, _ := statusText(ctrl.Snapshot())
	if message == "" {
		return components.Row(components.Layout{GapPX: 0}, func() {})
	}
	return components.Alert(message, components.AlertError)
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
