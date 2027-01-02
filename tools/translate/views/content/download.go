package content

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/translate/controller"
	"my-tools/tools/translate/locales"
	"my-tools/tools_kit/downloader"
	downloaderview "my-tools/tools_kit/downloader/views"
)

func newDownloadController(ctrl *controller.Controller, host tool.Host, notice *ui.Signal[string]) *downloaderview.Controller {
	return downloaderview.NewController(downloaderview.Options{
		Manager:   ctrl.Downloader,
		Subscribe: ctrl.Watch,
		Config: func() downloaderview.Config {
			m := locales.In(components.CurrentLocale())
			return downloaderview.Config{
				Title:       m.TranslateModelHeading(),
				Description: m.TranslateModelDescription(),
				Visible: func(id string, st downloader.State) bool {
					if st.Status != downloader.StatusMissing {
						return true
					}
					plan := ctrl.Snapshot().Plan
					for _, asset := range plan.Missing {
						if asset.ID == id || (id == "wasm" && asset.ID == "engine") {
							return true
						}
					}
					return false
				},
				Disabled: func(id string, st downloader.State) bool {
					return ctrl.Snapshot().Translating && st.Status != downloader.StatusDownloading
				},
			}
		},
		Download: func(id string) {
			if err := ctrl.StartInstallAsset(id); err != nil {
				notice.Set(locales.TranslateErrorBusy())
				return
			}
			notice.Set("")
		},
		Cancel: func(id string) { ctrl.CancelInstallAsset(id) },
		Delete: func(id string) {
			if host == nil {
				return
			}
			locale := locales.In(components.CurrentLocale())
			host.Confirm(tool.ConfirmRequest{
				Title:        locale.TranslateDeleteTitle(),
				Message:      locale.TranslateDeleteMessage(),
				ConfirmLabel: locale.TranslateDeleteConfirm(),
				Danger:       true,
			}, func() {
				if err := ctrl.DeleteModels(); err != nil {
					notice.Set(locale.TranslateErrorDelete(err.Error()))
				}
			})
		},
	})
}

func downloadCard(downloads *downloaderview.Controller, notice *ui.Signal[string]) {
	components.Column(components.Layout{FillWidth: true, Gap: components.SpaceSmall}, func() {
		downloaderview.Card(downloads)
		ui.Show(func() bool { return notice.Get() != "" }, func() {
			components.Alert(func() string { return notice.Get() }, components.AlertError)
		})
	})
}
