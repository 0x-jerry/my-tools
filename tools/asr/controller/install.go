package controller

import (
	"context"
	"errors"

	"my-tools/tools/asr/assets"
)

// StartInstallEngine downloads the shared Wasm, language ID and VAD files.
func (c *Controller) StartInstallEngine() {
	c.startInstall(true, "", func(ctx context.Context, progress func(assets.Progress)) error {
		return c.assets.InstallEngine(ctx, progress)
	})
}

// StartInstallModel downloads one language model.
func (c *Controller) StartInstallModel(lang string) {
	if _, ok := c.Catalog().Models[lang]; !ok {
		return
	}
	c.startInstall(false, lang, func(ctx context.Context, progress func(assets.Progress)) error {
		return c.assets.InstallModel(ctx, lang, progress)
	})
}

func (c *Controller) startInstall(downloadEngine bool, lang string, run func(context.Context, func(assets.Progress)) error) {
	c.mu.Lock()
	if c.closed || c.cancel != nil || c.assets == nil {
		c.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(c.ctx)
	c.cancel = cancel
	c.state.DownloadEngine = downloadEngine
	c.state.DownloadLanguage = lang
	c.state.Progress = assets.Progress{}
	c.state.ActionError = ""
	c.mu.Unlock()
	c.notify()

	go func() {
		err := run(ctx, func(p assets.Progress) {
			c.mu.Lock()
			if !c.closed && c.state.DownloadEngine == downloadEngine && c.state.DownloadLanguage == lang {
				c.state.Progress = p
				c.mu.Unlock()
				c.notify()
				return
			}
			c.mu.Unlock()
		})
		c.mu.Lock()
		c.cancel = nil
		if c.closed {
			c.mu.Unlock()
			return
		}
		active := c.state.DownloadEngine == downloadEngine && c.state.DownloadLanguage == lang
		if active {
			c.state.DownloadEngine = false
			c.state.DownloadLanguage = ""
			c.state.Progress = assets.Progress{}
			if err != nil && !errors.Is(err, context.Canceled) {
				c.state.ActionError = err.Error()
			}
		}
		c.mu.Unlock()
		if active && err == nil {
			notifyAssetChange()
		} else {
			c.notify()
		}
	}()
}

// CancelInstall cancels an active download.
func (c *Controller) CancelInstall() {
	c.mu.RLock()
	cancel := c.cancel
	c.mu.RUnlock()
	if cancel != nil {
		cancel()
	}
}

// DeleteEngine removes the shared engine files.
func (c *Controller) DeleteEngine() error {
	if c.assets == nil {
		return assets.ErrIncomplete
	}
	if err := c.assets.DeleteEngine(); err != nil {
		c.setActionError(err)
		return err
	}
	c.clearActionError()
	notifyAssetChange()
	return nil
}

// DeleteModel removes one language model.
func (c *Controller) DeleteModel(lang string) error {
	if c.assets == nil {
		return assets.ErrIncomplete
	}
	if err := c.assets.DeleteModel(lang); err != nil {
		c.setActionError(err)
		return err
	}
	c.clearActionError()
	notifyAssetChange()
	return nil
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
}
