package views

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools_kit/downloader"
	"my-tools/tools_kit/downloader/locales"
)

func Card(ctrl *Controller) ui.Element {
	ctrl.bind()
	return components.Card(func() {
		render(ctrl)
	})
}

func render(ctrl *Controller) {
	cfg := ctrl.config()
	mgr := ctrl.manager()
	if cfg.Title != "" {
		components.Text(cfg.Title, components.TextHeading)
	}
	if cfg.Description != "" {
		components.Text(cfg.Description, components.TextMuted)
	}
	var states []downloader.State
	if mgr != nil {
		states = mgr.States()
	}
	m := locales.In(components.CurrentLocale())
	components.CardRowList(320, func() {
		for _, st := range states {
			initial := st
			ui.Show(func() bool { return ctrl.visible(initial.ID) }, func() {
				row(ctrl, mgr, m, initial)
			})
		}
	})
}

func row(ctrl *Controller, mgr *downloader.Manager, m locales.Messages, st downloader.State) {
	name := ""
	if mgr != nil {
		name = mgr.Name(st.ID, components.CurrentLocale())
	}
	if name == "" {
		name = st.ID
	}
	if len(st.Files) > 1 {
		groupRow(ctrl, m, st, name)
		return
	}
	plainRow(ctrl, m, st, name)
}

func plainRow(ctrl *Controller, m locales.Messages, st downloader.State, name string) {
	components.CardRow(func() {
		components.Row(components.Layout{Gap: components.SpaceSmall}, func() {
			if name != "" {
				components.Text(name, components.TextBody)
			}
			if st.Hash != "" {
				components.Text(downloader.ShortHash(st.Hash), components.TextMuted)
			}
		})
		actionArea(ctrl, m, st.ID)
	})
}

func groupRow(ctrl *Controller, m locales.Messages, st downloader.State, name string) {
	components.CardGroup(components.CardGroupProps{
		Label: name,
		Open:  ctrl.openSignal(st.ID),
		Header: func() {
			components.Text(name, components.TextBody)
		},
		Trailing: func() {
			actionArea(ctrl, m, st.ID)
		},
		Children: func() {
			for i, f := range st.Files {
				fileRow(ctrl, m, st.ID, i, f)
			}
		},
	})
}

func fileRow(ctrl *Controller, m locales.Messages, id string, index int, initial downloader.FileState) {
	components.CardRow(func() {
		components.Row(components.Layout{Gap: components.SpaceSmall}, func() {
			if initial.Name != "" {
				components.Text(initial.Name, components.TextBody)
			}
			if initial.Hash != "" {
				components.Text(downloader.ShortHash(initial.Hash), components.TextMuted)
			}
		})
		components.Text(func() string {
			st := ctrl.state(id)
			if index < len(st.Files) {
				return fileStatusText(m, st.Files[index])
			}
			return fileStatusText(m, initial)
		}, components.TextMuted)
	})
}

func fileStatusText(m locales.Messages, f downloader.FileState) string {
	switch f.Status {
	case downloader.StatusDownloading:
		return m.DownloaderStatusDownloading() + " " + progressText(m, downloader.State{Downloaded: f.Downloaded, Total: f.Total})
	case downloader.StatusInstalled:
		return m.DownloaderStatusInstalled()
	case downloader.StatusFailed:
		return m.DownloaderStatusFailed()
	default:
		return m.DownloaderStatusMissing()
	}
}

func actionArea(ctrl *Controller, m locales.Messages, id string) {
	ui.DynamicOn(func() downloader.Status {
		return ctrl.state(id).Status
	}, func(status downloader.Status) {
		components.Row(components.Layout{Gap: components.SpaceSmall}, func() {
			if status == downloader.StatusDownloading {
				components.Text(func() string {
					return progressText(m, ctrl.state(id))
				}, components.TextMuted)
			}
			switch status {
			case downloader.StatusDownloading:
				action(ctrl, m.DownloaderCancel(), components.ButtonSecondary, id, actionCancel)
			case downloader.StatusInstalled:
				action(ctrl, m.DownloaderDelete(), components.ButtonSecondary, id, actionDelete)
			default:
				action(ctrl, m.DownloaderDownload(), components.ButtonPrimary, id, actionDownload)
			}
		})
	})
}

func progressText(m locales.Messages, st downloader.State) string {
	return m.DownloaderProgress(formatMB(st.Downloaded), formatMB(st.Total))
}

func formatMB(bytes int64) string {
	return fmt.Sprintf("%.1f", float64(bytes)/(1<<20))
}

type actionKind int

const (
	actionDownload actionKind = iota
	actionCancel
	actionDelete
)

func action(ctrl *Controller, text string, variant components.ButtonVariant, id string, kind actionKind) {
	components.Button(components.ButtonProps{
		Label:           text,
		AccessibleLabel: text,
		Variant:         variant,
		Disabled:        func() bool { return ctrl.disabled(id) },
		OnClick: func() {
			switch kind {
			case actionCancel:
				ctrl.Cancel(id)
			case actionDelete:
				ctrl.Delete(id)
			default:
				ctrl.Download(id)
			}
		},
	})
}
