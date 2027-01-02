package tinytranslate

import (
	"context"
	"errors"

	"my-tools/tools/translate/adapter"
	"my-tools/tools_kit/downloader"
)

type Factory struct {
	catalog Catalog
}

func NewFactory() Factory {
	catalog, err := LoadCatalog()
	if err != nil {
		panic(err)
	}
	return Factory{catalog: catalog}
}

func (f Factory) Spec() adapter.Spec { return f.catalog.Spec() }

func (f Factory) Supports(from, to string) bool { return f.catalog.supports(from, to) }

func (f Factory) Open(dataDir string) (adapter.Adapter, error) {
	if dataDir == "" {
		return nil, errors.New("tinytranslate: data directory is unavailable")
	}
	return &Adapter{catalog: f.catalog, manager: NewManager(dataDir, f.catalog)}, nil
}

type Adapter struct {
	catalog Catalog
	manager *Manager
}

func (a *Adapter) Spec() adapter.Spec { return a.catalog.Spec() }

func (a *Adapter) Supports(from, to string) bool { return a.catalog.supports(from, to) }

func (a *Adapter) Plan(from, to string) (adapter.Plan, error) {
	return a.manager.Plan(from, to)
}

func (a *Adapter) Install(ctx context.Context, from, to string, progress func(adapter.Progress)) error {
	return a.manager.Install(ctx, from, to, progress)
}

func (a *Adapter) InstallAsset(ctx context.Context, id string, progress func(adapter.Progress)) error {
	return a.manager.InstallAsset(ctx, id, progress)
}

func (a *Adapter) NewEngine(from, to string) (adapter.Engine, error) {
	wasm, files, err := a.manager.Paths(from, to)
	if err != nil {
		return nil, err
	}
	return newEngine(wasm, files), nil
}

func (a *Adapter) DeleteAll() error { return a.manager.DeleteAll() }

func (a *Adapter) Downloader() *downloader.Manager { return a.manager.Downloader() }
