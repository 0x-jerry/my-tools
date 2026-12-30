package controller

import (
	"context"
	"errors"

	"my-tools/tools/asr/adapter"
)

func (c *Controller) assetID(kind adapter.AssetKind, lang string) (string, bool) {
	for _, asset := range c.Spec().Assets {
		if asset.Kind != kind {
			continue
		}
		if kind == adapter.AssetEngine || asset.Language == lang {
			return asset.ID, true
		}
	}
	return "", false
}

// StartInstallAsset downloads one adapter asset.
func (c *Controller) StartInstallAsset(id string) {
	if c.backend == nil {
		return
	}
	found := false
	for _, asset := range c.Spec().Assets {
		if asset.ID == id {
			found = true
			break
		}
	}
	if !found {
		return
	}
	c.startInstall(id, func(ctx context.Context, progress func(adapter.Progress)) error {
		return c.backend.InstallAsset(ctx, id, progress)
	})
}

// StartInstallEngine downloads the adapter's shared engine assets.
func (c *Controller) StartInstallEngine() {
	if id, ok := c.assetID(adapter.AssetEngine, ""); ok {
		c.StartInstallAsset(id)
	}
}

// StartInstallModel downloads one language model.
func (c *Controller) StartInstallModel(lang string) {
	if id, ok := c.assetID(adapter.AssetModel, lang); ok {
		c.StartInstallAsset(id)
	}
}

func (c *Controller) startInstall(assetID string, run func(context.Context, func(adapter.Progress)) error) {
	c.mu.Lock()
	if c.closed || c.backend == nil {
		c.mu.Unlock()
		return
	}
	if _, active := c.cancels[assetID]; active {
		c.mu.Unlock()
		return
	}
	if c.cancels == nil {
		c.cancels = map[string]context.CancelFunc{}
	}
	ctx, cancel := context.WithCancel(c.ctx)
	c.cancels[assetID] = cancel
	if c.state.Downloads == nil {
		c.state.Downloads = map[string]adapter.Progress{}
	}
	c.state.Downloads[assetID] = adapter.Progress{}
	c.state.ActionError = ""
	c.mu.Unlock()
	c.notify()

	go func() {
		err := run(ctx, func(p adapter.Progress) {
			c.mu.Lock()
			if !c.closed {
				if _, active := c.cancels[assetID]; active {
					c.state.Downloads[assetID] = p
					c.mu.Unlock()
					c.notify()
					return
				}
			}
			c.mu.Unlock()
		})
		c.mu.Lock()
		delete(c.cancels, assetID)
		if c.closed {
			c.mu.Unlock()
			return
		}
		delete(c.state.Downloads, assetID)
		if err != nil && !errors.Is(err, context.Canceled) {
			c.state.ActionError = err.Error()
		}
		c.mu.Unlock()
		if err == nil {
			notifyAssetChange()
		} else {
			c.notify()
		}
	}()
}

// CancelInstall cancels all active downloads.
func (c *Controller) CancelInstall() {
	c.mu.RLock()
	cancels := make([]context.CancelFunc, 0, len(c.cancels))
	for _, cancel := range c.cancels {
		cancels = append(cancels, cancel)
	}
	c.mu.RUnlock()
	for _, cancel := range cancels {
		cancel()
	}
}

// CancelInstallAsset cancels one active download.
func (c *Controller) CancelInstallAsset(id string) {
	c.mu.RLock()
	cancel := c.cancels[id]
	c.mu.RUnlock()
	if cancel != nil {
		cancel()
	}
}

// DeleteAsset removes one installed adapter asset.
func (c *Controller) DeleteAsset(id string) error {
	if c.backend == nil {
		return adapter.ErrIncomplete
	}
	if err := c.backend.DeleteAsset(id); err != nil {
		c.setActionError(err)
		return err
	}
	c.clearActionError()
	notifyAssetChange()
	return nil
}

// DeleteEngine removes the adapter's shared engine assets.
func (c *Controller) DeleteEngine() error {
	id, ok := c.assetID(adapter.AssetEngine, "")
	if !ok {
		if c.backend == nil {
			return adapter.ErrIncomplete
		}
		return adapter.ErrLanguage
	}
	return c.DeleteAsset(id)
}

// DeleteModel removes one language model.
func (c *Controller) DeleteModel(lang string) error {
	id, ok := c.assetID(adapter.AssetModel, lang)
	if !ok {
		if c.backend == nil {
			return adapter.ErrIncomplete
		}
		return adapter.ErrLanguage
	}
	return c.DeleteAsset(id)
}

func (c *Controller) setActionError(err error) {
	c.mu.Lock()
	c.state.ActionError = err.Error()
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) clearActionError() {
	c.mu.Lock()
	c.state.ActionError = ""
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) AssetInstalled(id string) bool {
	return c.backend != nil && c.backend.AssetInstalled(id)
}

func (c *Controller) EngineInstalled() bool {
	if c.backend == nil {
		return false
	}
	for _, asset := range c.Spec().Assets {
		if asset.Kind == adapter.AssetEngine && !c.backend.AssetInstalled(asset.ID) {
			return false
		}
	}
	return true
}

func (c *Controller) ModelInstalled(lang string) bool {
	if c.backend == nil {
		return false
	}
	for _, asset := range c.Spec().Assets {
		if asset.Kind == adapter.AssetModel && asset.Language == lang {
			return c.backend.AssetInstalled(asset.ID)
		}
	}
	return false
}

func (c *Controller) InstalledModels() []string {
	if c.backend == nil {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, asset := range c.Spec().Assets {
		if asset.Kind != adapter.AssetModel || seen[asset.Language] {
			continue
		}
		seen[asset.Language] = true
		if c.backend.AssetInstalled(asset.ID) {
			out = append(out, asset.Language)
		}
	}
	return out
}

func (c *Controller) Installed(lang string) bool {
	return c.EngineInstalled() && c.ModelInstalled(lang)
}
