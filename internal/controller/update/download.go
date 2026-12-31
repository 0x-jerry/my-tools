package update

func (c *Controller) StartDownload() {
	c.mu.Lock()
	if c.closed || c.state != StateAvailable || c.release == nil {
		c.mu.Unlock()
		return
	}
	c.state = StateDownloading
	c.downloaded = 0
	c.total = 0
	c.progressDown = 0
	c.progressTotal = 0
	c.progressPending = false
	c.notice = NoticeNone
	c.err = nil
	c.errorKind = ErrorNone
	c.errorDetailsOpen = false
	rel := c.release
	ctx := c.ctx
	notify := c.scheduleNotifyLocked()
	c.mu.Unlock()
	if notify {
		c.dispatch(c.flushWatchers)
	}
	go func() {
		err := rel.Install(ctx, func(downloaded, total int64) {
			c.reportProgress(downloaded, total)
		})
		c.dispatch(func() { c.finishDownload(err) })
	}()
}

func (c *Controller) reportProgress(downloaded, total int64) {
	if downloaded < 0 {
		downloaded = 0
	}
	if total < 0 {
		total = 0
	}
	c.mu.Lock()
	if c.closed || c.state != StateDownloading {
		c.mu.Unlock()
		return
	}
	c.progressDown = downloaded
	c.progressTotal = total
	if c.progressPending {
		c.mu.Unlock()
		return
	}
	c.progressPending = true
	c.mu.Unlock()
	c.dispatch(c.applyProgress)
}

func (c *Controller) applyProgress() {
	c.mu.Lock()
	c.progressPending = false
	if c.closed || c.state != StateDownloading {
		c.mu.Unlock()
		return
	}
	if c.progressDown == c.downloaded && c.progressTotal == c.total {
		c.mu.Unlock()
		return
	}
	c.downloaded = c.progressDown
	c.total = c.progressTotal
	notify := c.scheduleNotifyLocked()
	c.mu.Unlock()
	if notify {
		c.dispatch(c.flushWatchers)
	}
}

func (c *Controller) finishDownload(err error) {
	c.mu.Lock()
	if c.closed || c.state != StateDownloading {
		c.mu.Unlock()
		return
	}
	c.progressPending = false
	c.downloaded = 0
	c.total = 0
	if err != nil {
		c.state = StateAvailable
		c.err = err
		c.errorKind = ErrorInstall
	} else {
		c.state = StateReady
		c.err = nil
		c.errorKind = ErrorNone
		c.notice = NoticeNone
	}
	notify := c.scheduleNotifyLocked()
	c.mu.Unlock()
	if notify {
		c.dispatch(c.flushWatchers)
	}
}
