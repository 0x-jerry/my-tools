package content

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/tts/controller"
	"my-tools/tools/tts/locales"
	"my-tools/tools_kit/downloader"
	downloaderview "my-tools/tools_kit/downloader/views"
)

func newEngineController(ctrl *controller.Controller, host tool.Host, notice *ui.Signal[string]) *downloaderview.Controller {
	return downloaderview.NewController(downloaderview.Options{
		Manager:   ctrl.Downloader,
		Subscribe: ctrl.Watch,
		Config: func() downloaderview.Config {
			m := locales.In(components.CurrentLocale())
			total := int64(0)
			if mgr := ctrl.Downloader(); mgr != nil {
				for _, st := range mgr.States() {
					total += st.Total
				}
			}
			return downloaderview.Config{
				Title:       m.TtsEngineHeading(),
				Description: m.TtsEngineDescription(mb(total)),
				Disabled: func(id string, st downloader.State) bool {
					return st.Status != downloader.StatusDownloading && busy(ctrl.Snapshot().Phase)
				},
			}
		},
		Download: func(id string) {
			if err := ctrl.StartInstallAsset(id); err != nil {
				locale := locales.In(components.CurrentLocale())
				notice.Set(localError(locale, err))
			} else {
				notice.Set("")
			}
		},
		Cancel: func(id string) { ctrl.CancelInstallAsset(id) },
		Delete: func(id string) {
			if host == nil {
				return
			}
			locale := locales.In(components.CurrentLocale())
			host.Confirm(tool.ConfirmRequest{
				Title:        locale.TtsDeleteTitle(),
				Message:      locale.TtsDeleteMessage(),
				ConfirmLabel: locale.TtsDeleteConfirm(),
				Danger:       true,
			}, func() {
				if err := ctrl.DeleteAsset(id); err != nil {
					notice.Set(localError(locale, err))
				}
			})
		},
	})
}
