package controller

import (
	"errors"

	"my-tools/tools_kit/downloader"
)

func (c *Controller) Downloader() *downloader.Manager {
	if c.manager == nil {
		return nil
	}
	provider, ok := c.manager.(interface{ Downloader() *downloader.Manager })
	if !ok {
		return nil
	}
	return provider.Downloader()
}

func (c *Controller) watchDownloads() {
	states := c.manager.States()
	c.lastInstalled = map[string]bool{}
	for _, st := range states {
		c.lastInstalled[st.ID] = st.Status == downloader.StatusInstalled
		if st.Status == downloader.StatusDownloading {
			c.installing = true
		}
	}
	c.state.Installing = c.installing
	if c.installing {
		c.state.Phase = PhaseInstalling
	}
	c.unwatchDownload = c.manager.Subscribe(func() {
		c.post(c.downloadsChanged)
	})
}

func (c *Controller) downloadsChanged() {
	voice := c.applied.Voice
	states := c.manager.States()
	installed := c.manager.Installed(voice)
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	current := make(map[string]bool, len(states))
	var downloaded, total int64
	installing := false
	var failed error
	for _, st := range states {
		current[st.ID] = st.Status == downloader.StatusInstalled
		if st.Status == downloader.StatusDownloading {
			installing = true
		}
		if st.Status == downloader.StatusFailed && st.Err != nil && failed == nil {
			failed = st.Err
		}
		downloaded += st.Downloaded
		total += st.Total
	}
	changed := len(current) != len(c.lastInstalled)
	if !changed {
		for id, was := range current {
			if c.lastInstalled[id] != was {
				changed = true
				break
			}
		}
	}
	c.lastInstalled = current
	c.installing = installing
	c.state.Installing = installing
	c.state.Progress = Progress{Downloaded: downloaded, Total: total}
	if c.applied.Voice == voice {
		c.state.Installed = installed
	}
	if failed != nil {
		c.state.Phase = PhaseFailed
		c.state.ErrorKind = "install"
		c.state.Error = failed.Error()
	} else if installing {
		c.state.Phase = PhaseInstalling
	} else if c.state.Phase == PhaseInstalling || (c.state.Phase == PhaseFailed && c.state.ErrorKind == "install") {
		c.state.Phase = PhaseIdle
		c.state.ErrorKind = ""
		c.state.Error = ""
	}
	var eng Engine
	if changed {
		c.cancelIdleLocked()
		eng = c.engine
		c.engine = nil
	}
	c.notifyLocked()
	c.mu.Unlock()
	if eng != nil {
		_ = eng.Close()
	}
}

func (c *Controller) StartInstallAsset(id string) error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return ErrClosed
	}
	if c.synthesizing {
		c.mu.Unlock()
		return ErrBusy
	}
	c.cancelIdleLocked()
	c.installing = true
	c.state.Installing = true
	c.state.Phase = PhaseInstalling
	c.state.ErrorKind = ""
	c.state.Error = ""
	c.notifyLocked()
	c.mu.Unlock()
	go func() {
		for _, st := range c.manager.States() {
			if st.ID == id && (st.Status == downloader.StatusDownloading || st.Status == downloader.StatusInstalled) {
				c.post(c.downloadsChanged)
				return
			}
		}
		_ = c.manager.InstallAsset(c.ctx, id, nil)
		c.post(c.downloadsChanged)
	}()
	return nil
}

func (c *Controller) CancelInstallAsset(id string) {
	if c.manager != nil {
		c.manager.CancelAsset(id)
	}
}

func (c *Controller) CancelInstall() {
	if c.manager == nil {
		return
	}
	for _, st := range c.manager.States() {
		if st.Status == downloader.StatusDownloading {
			c.manager.CancelAsset(st.ID)
		}
	}
}

func (c *Controller) cancelDownloads() {
	if c.manager == nil {
		return
	}
	for _, st := range c.manager.States() {
		if st.Status == downloader.StatusDownloading {
			c.manager.CancelAsset(st.ID)
		}
	}
}

func (c *Controller) DeleteAsset(id string) error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return ErrClosed
	}
	if c.synthesizing {
		c.mu.Unlock()
		return ErrBusy
	}
	c.mu.Unlock()
	for _, st := range c.manager.States() {
		if st.ID == id && st.Status == downloader.StatusDownloading {
			return ErrBusy
		}
	}
	c.mu.Lock()
	c.cancelIdleLocked()
	c.playSeq++
	c.playing = false
	if c.state.Phase == PhasePlaying {
		c.state.Phase = PhaseIdle
	}
	eng := c.engine
	c.engine = nil
	c.mu.Unlock()
	if c.player != nil {
		c.player.Stop()
	}
	if eng != nil {
		_ = eng.Close()
	}
	err := c.manager.DeleteAsset(id)
	if errors.Is(err, downloader.ErrBusy) {
		err = ErrBusy
	}
	c.downloadsChanged()
	if err != nil {
		c.mu.Lock()
		if !c.closed {
			c.state.Phase = PhaseFailed
			c.state.ErrorKind = "delete"
			c.state.Error = err.Error()
			c.notifyLocked()
		}
		c.mu.Unlock()
	}
	return err
}
