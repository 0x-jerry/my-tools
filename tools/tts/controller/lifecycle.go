package controller

func (c *Controller) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	c.cancelIdleLocked()
	unwatch := c.unwatch
	c.unwatch = nil
	unwatchDownload := c.unwatchDownload
	c.unwatchDownload = nil
	cancelSynth := c.synthCancel
	c.synthCancel = nil
	c.job++
	wasSynth := c.synthesizing
	c.installing = false
	c.synthesizing = false
	c.playing = false
	c.playSeq++
	eng := c.engine
	if !wasSynth {
		c.engine = nil
	}
	c.mu.Unlock()
	if unwatchDownload != nil {
		unwatchDownload()
	}
	c.cancelDownloads()
	if cancelSynth != nil {
		cancelSynth()
	}
	if unwatch != nil {
		unwatch()
	}
	if c.player != nil {
		_ = c.player.Close()
	}
	if !wasSynth && eng != nil {
		return eng.Close()
	}
	return nil
}
