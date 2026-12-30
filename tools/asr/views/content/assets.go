package content

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/asr/adapter"
	"my-tools/tools/asr/controller"
	"my-tools/tools/asr/locales"
)

type assetSignals struct {
	ctrl          *controller.Controller
	specID        string
	order         []string
	installed     map[string]*ui.Signal[bool]
	ready         *ui.Signal[bool]
	downloadAsset *ui.Signal[string]
	progress      *ui.Signal[adapter.Progress]
	actionError   *ui.Signal[string]
}

func newAssetSignals(ctrl *controller.Controller, initial controller.State) *assetSignals {
	spec := ctrl.Spec()
	a := &assetSignals{
		ctrl:          ctrl,
		specID:        spec.ID,
		installed:     map[string]*ui.Signal[bool]{},
		ready:         ui.NewSignal(assetReady(ctrl, ctrl.EngineInstalled())),
		downloadAsset: ui.NewSignal(initial.DownloadAsset),
		progress:      ui.NewSignal(initial.Progress),
		actionError:   ui.NewSignal(initial.ActionError),
	}
	for _, asset := range spec.Assets {
		a.order = append(a.order, asset.ID)
		a.installed[asset.ID] = ui.NewSignal(ctrl.AssetInstalled(asset.ID))
	}
	return a
}

func (a *assetSignals) refresh(ctrl *controller.Controller, st controller.State) {
	spec := ctrl.Spec()
	if a.specID != spec.ID {
		a.specID = spec.ID
		a.order = nil
		a.installed = map[string]*ui.Signal[bool]{}
		for _, asset := range spec.Assets {
			a.order = append(a.order, asset.ID)
			a.installed[asset.ID] = ui.NewSignal(ctrl.AssetInstalled(asset.ID))
		}
	}
	engine := ctrl.EngineInstalled()
	for _, asset := range spec.Assets {
		if sig, ok := a.installed[asset.ID]; ok {
			setSignal(sig, ctrl.AssetInstalled(asset.ID))
		}
	}
	setSignal(a.downloadAsset, st.DownloadAsset)
	setSignal(a.progress, st.Progress)
	setSignal(a.actionError, st.ActionError)
	setSignal(a.ready, assetReady(ctrl, engine))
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

func (a *assetSignals) busy() bool {
	return a.downloadAsset.Get() != ""
}

func assetCard(m locales.Messages, ctrl *controller.Controller, a *assetSignals, locale string) {
	spec := ctrl.Spec()
	uiConfig := ctrl.UI()
	components.Card(func() {
		components.Text(m.AsrAssetsHeading(), components.TextHeading)
		components.Text(m.AsrAssetsDescription(), components.TextMuted)
		ui.Show(func() bool { return a.actionError.Get() != "" }, func() {
			components.Alert(func() string { return m.AsrContentErrorDetail(a.actionError.Get()) }, components.AlertError)
		})
		components.Column(components.Layout{FillWidth: true, Gap: components.SpaceSmall}, func() {
			for _, asset := range spec.Assets {
				title, downloadLabel, deleteLabel := assetLabels(m, spec, asset, uiConfig, locale)
				installed := a.installed[asset.ID]
				assetRow(
					m,
					title,
					installed,
					func() bool { return a.downloadAsset.Get() == asset.ID },
					downloadLabel,
					deleteLabel,
					func() { ctrl.StartInstallAsset(asset.ID) },
					func() error { return ctrl.DeleteAsset(asset.ID) },
					a,
				)
			}
		})
	})
}

func assetLabels(m locales.Messages, spec adapter.Spec, asset adapter.Asset, uiConfig adapter.UI, locale string) (title, downloadLabel, deleteLabel string) {
	if asset.Kind == adapter.AssetEngine {
		return m.AsrEngineLabel(spec.Name), m.AsrDownloadEngineButton(), m.AsrDeleteEngineButton()
	}
	name := asset.Language
	if uiConfig != nil {
		name = uiConfig.LanguageName(locale, asset.Language)
	}
	return m.AsrModelTitle(name), m.AsrDownloadModelButton(name), m.AsrDeleteModelButton(name)
}

func assetRow(
	m locales.Messages,
	title string,
	installed *ui.Signal[bool],
	active func() bool,
	downloadLabel, deleteLabel string,
	download func(), remove func() error,
	a *assetSignals,
) {
	components.Row(components.Layout{FillWidth: true, Gap: components.SpaceSmall, Between: true}, func() {
		components.Row(components.Layout{Gap: components.SpaceSmall}, func() {
			ui.Show(active, func() {
				components.Badge(func() string {
					p := a.progress.Get()
					return m.AsrDownloadingStatus(progressPercent(p.Downloaded, p.Total))
				}, components.BadgeAccent)
			})
			ui.Show(func() bool { return !active() && installed.Get() }, func() {
				components.Badge(m.AsrInstalledBadge(), components.BadgeSuccess)
			})
			ui.Show(func() bool { return !active() && !installed.Get() }, func() {
				components.Badge(m.AsrNotInstalledBadge(), components.BadgeWarning)
			})
			components.Text(title, components.TextBody)
		})
		components.Row(components.Layout{Gap: components.SpaceSmall}, func() {
			ui.Show(active, func() {
				components.Button(components.ButtonProps{
					Label:   m.AsrCancelButton(),
					Variant: components.ButtonSecondary,
					OnClick: func() { a.ctrl.CancelInstall() },
				})
			})
			ui.Show(func() bool { return !active() && installed.Get() }, func() {
				components.Button(components.ButtonProps{
					Label:           m.AsrDeleteAction(),
					AccessibleLabel: deleteLabel,
					Variant:         components.ButtonSecondary,
					Disabled:        a.busy,
					OnClick: func() {
						_ = remove()
					},
				})
			})
			ui.Show(func() bool { return !active() && !installed.Get() }, func() {
				components.Button(components.ButtonProps{
					Label:           m.AsrDownloadAction(),
					AccessibleLabel: downloadLabel,
					Variant:         components.ButtonPrimary,
					Disabled:        a.busy,
					OnClick: func() {
						download()
					},
				})
			})
		})
	})
}

func progressPercent(downloaded, total int64) int {
	if total <= 0 {
		return 0
	}
	return max(min(int(downloaded*100/total), 100), 0)
}
