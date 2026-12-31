package update

func (c *Controller) StartCheck() {
	c.startCheck(true)
}

func (c *Controller) startCheck(manual bool) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	if c.state == StateChecking {
		if manual && !c.manualCheck {
			c.manualCheck = true
		}
		c.mu.Unlock()
		return
	}
	if c.state != StateIdle {
		c.mu.Unlock()
		return
	}
	c.state = StateChecking
	c.manualCheck = manual
	c.notice = NoticeNone
	c.err = nil
	c.errorKind = ErrorNone
	c.errorDetailsOpen = false
	c.version = ""
	c.downloaded = 0
	c.total = 0
	c.release = nil
	ctx := c.ctx
	notify := c.scheduleNotifyLocked()
	c.mu.Unlock()
	if notify {
		c.dispatch(c.flushWatchers)
	}
	go func() {
		rel, err := c.backend.Check(ctx)
		c.dispatch(func() { c.finishCheck(rel, err) })
	}()
}

func (c *Controller) finishCheck(rel Release, err error) {
	c.mu.Lock()
	if c.closed || c.state != StateChecking {
		c.mu.Unlock()
		return
	}
	manual := c.manualCheck
	c.manualCheck = false
	switch {
	case err != nil:
		c.state = StateIdle
		c.err = err
		c.errorKind = ErrorCheck
		c.notice = NoticeNone
	case rel == nil:
		c.state = StateIdle
		c.notice = NoticeNone
		if manual {
			c.notice = NoticeUpToDate
		}
	default:
		c.state = StateAvailable
		c.version = rel.Version()
		c.release = rel
		c.notice = NoticeNone
	}
	notify := c.scheduleNotifyLocked()
	c.mu.Unlock()
	if notify {
		c.dispatch(c.flushWatchers)
	}
}
