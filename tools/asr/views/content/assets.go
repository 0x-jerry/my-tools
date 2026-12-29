package content

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/asr/assets"
	"my-tools/tools/asr/controller"
	"my-tools/tools/asr/locales"
)

type assetSignals struct {
	ctrl           *controller.Controller
	order          []string
	engine         *ui.Signal[bool]
	models         map[string]*ui.Signal[bool]
	ready          *ui.Signal[bool]
	downloadEngine *ui.Signal[bool]
	downloadLang   *ui.Signal[string]
	progress       *ui.Signal[assets.Progress]
	actionError    *ui.Signal[string]
}

func newAssetSignals(ctrl *controller.Controller, initial controller.State) *assetSignals {
	engine := ctrl.EngineInstalled()
	a := &assetSignals{
		ctrl:           ctrl,
		engine:         ui.NewSignal(engine),
		models:         map[string]*ui.Signal[bool]{},
		ready:          ui.NewSignal(assetReady(ctrl, engine)),
		downloadEngine: ui.NewSignal(initial.DownloadEngine),
		downloadLang:   ui.NewSignal(initial.DownloadLanguage),
		progress:       ui.NewSignal(initial.Progress),
		actionError:    ui.NewSignal(initial.ActionError),
	}
	for _, lang := range ctrl.Catalog().Languages() {
		a.order = append(a.order, lang)
		a.models[lang] = ui.NewSignal(ctrl.ModelInstalled(lang))
	}
	return a
}

func (a *assetSignals) refresh(ctrl *controller.Controller, st controller.State) {
	engine := ctrl.EngineInstalled()
	setSignal(a.engine, engine)
	for _, lang := range a.order {
		setSignal(a.models[lang], ctrl.ModelInstalled(lang))
	}
	setSignal(a.downloadEngine, st.DownloadEngine)
	setSignal(a.downloadLang, st.DownloadLanguage)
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
	return a.downloadEngine.Get() || a.downloadLang.Get() != ""
}

func assetCard(m locales.Messages, ctrl *controller.Controller, a *assetSignals) {
	components.Card(func() {
		components.Text(m.AsrAssetsHeading(), components.TextHeading)
		components.Text(m.AsrAssetsDescription(), components.TextMuted)
		ui.Show(func() bool { return a.actionError.Get() != "" }, func() {
			components.Alert(func() string { return m.AsrContentErrorDetail(a.actionError.Get()) }, components.AlertError)
		})
		components.Column(components.Layout{FillWidth: true, Gap: components.SpaceSmall}, func() {
			assetRow(
				m,
				m.AsrEngineLabel(),
				a.engine,
				func() bool { return a.downloadEngine.Get() },
				m.AsrDownloadEngineButton(),
				m.AsrDeleteEngineButton(),
				func() { ctrl.StartInstallEngine() },
				ctrl.DeleteEngine,
				a,
			)
			for _, lang := range a.order {
				assetRow(
					m,
					m.AsrModelTitle(languageName(m, lang)),
					a.models[lang],
					func() bool { return a.downloadLang.Get() == lang },
					m.AsrDownloadModelButton(languageName(m, lang)),
					m.AsrDeleteModelButton(languageName(m, lang)),
					func() { ctrl.StartInstallModel(lang) },
					func() error { return ctrl.DeleteModel(lang) },
					a,
				)
			}
		})
	})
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

func languageName(m locales.Messages, lang string) string {
	switch lang {
	case "zh":
		return m.AsrLanguageZh()
	case "en":
		return m.AsrLanguageEn()
	default:
		return lang
	}
}

func progressPercent(downloaded, total int64) int {
	if total <= 0 {
		return 0
	}
	return max(min(int(downloaded*100/total), 100), 0)
}
