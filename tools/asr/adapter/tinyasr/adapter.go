//go:generate go tool mygo generate .

package tinyasr

import (
	"context"
	"strings"

	"my-tools/tools/asr/adapter"
	_ "my-tools/tools/asr/adapter/tinyasr/locales"
	"my-tools/tools_kit/downloader"
)

type Adapter struct {
	spec adapter.Spec
	mgr  *Manager
	ui   adapter.UI
}

func New(mgr *Manager, ui ...adapter.UI) *Adapter {
	var config adapter.UI
	if len(ui) > 0 {
		config = ui[0]
	}
	return &Adapter{spec: DefaultSpec(), mgr: mgr, ui: config}
}

func (a *Adapter) Spec() adapter.Spec { return a.spec }

func (a *Adapter) UI() adapter.UI { return a.ui }

func (a *Adapter) AssetInstalled(id string) bool {
	if id == AssetEngine {
		return a.mgr.EngineInstalled()
	}
	if lang, ok := strings.CutPrefix(id, "model:"); ok {
		return a.mgr.ModelInstalled(lang)
	}
	return false
}

func (a *Adapter) InstallAsset(ctx context.Context, id string, progress func(adapter.Progress)) error {
	if id == AssetEngine {
		return a.mgr.InstallEngine(ctx, progress)
	}
	if lang, ok := strings.CutPrefix(id, "model:"); ok {
		return a.mgr.InstallModel(ctx, lang, progress)
	}
	return adapter.ErrLanguage
}

func (a *Adapter) DeleteAsset(id string) error {
	if id == AssetEngine {
		return a.mgr.DeleteEngine()
	}
	if lang, ok := strings.CutPrefix(id, "model:"); ok {
		return a.mgr.DeleteModel(lang)
	}
	return adapter.ErrLanguage
}

func (a *Adapter) NewEngine() adapter.Engine { return newEngine(a.mgr, a.spec) }

type Factory struct {
	UI adapter.UI
}

func (Factory) Spec() adapter.Spec { return DefaultSpec() }

func (f Factory) Open(dataDir string) (adapter.Adapter, error) {
	return New(NewManager(dataDir, DefaultCatalog()), f.UI), nil
}

func (a *Adapter) Downloader() *downloader.Manager { return a.mgr.Downloader() }
