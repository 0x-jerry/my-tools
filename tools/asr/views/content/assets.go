package content

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/asr/controller"
	"my-tools/tools/asr/locales"
	downloaderview "my-tools/tools_kit/downloader/views"
)

func newAssetController(ctrl *controller.Controller, actionError *ui.Signal[string]) *downloaderview.Controller {
	return downloaderview.NewController(downloaderview.Options{
		Manager:   ctrl.Downloader,
		Subscribe: ctrl.Subscribe,
		Config: func() downloaderview.Config {
			m := locales.In(components.CurrentLocale())
			return downloaderview.Config{
				Title:       m.AsrAssetsHeading(),
				Description: m.AsrAssetsDescription(),
			}
		},
		Download: func(id string) { ctrl.StartInstallAsset(id) },
		Cancel:   func(id string) { ctrl.CancelInstallAsset(id) },
		Delete:   func(id string) { _ = ctrl.DeleteAsset(id) },
	})
}

func assetReady(ctrl *controller.Controller, engine bool) bool {
	if !engine {
		return false
	}
	lang := ctrl.Settings().Language
	if lang == controller.LanguageAuto {
		return len(ctrl.InstalledModels()) > 0
	}
	return ctrl.ModelInstalled(lang)
}

func assetCard(m locales.Messages, downloads *downloaderview.Controller, actionError *ui.Signal[string]) {
	components.Column(components.Layout{FillWidth: true, Gap: components.SpaceSmall}, func() {
		downloaderview.Card(downloads)
		ui.Show(func() bool { return actionError.Get() != "" }, func() {
			components.Alert(func() string { return m.AsrContentErrorDetail(actionError.Get()) }, components.AlertError)
		})
	})
}
