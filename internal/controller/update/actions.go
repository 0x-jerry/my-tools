package update

// ShowErrorDetails opens the update error details dialog.
func (c *Controller) ShowErrorDetails() {
	c.setErrorDetailsOpen(true)
}

// CloseErrorDetails closes the update error details dialog.
func (c *Controller) CloseErrorDetails() {
	c.setErrorDetailsOpen(false)
}

// ErrorDetailsOpen reports whether the error details dialog is open.
func (c *Controller) ErrorDetailsOpen() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.errorDetailsOpen
}

func (c *Controller) setErrorDetailsOpen(open bool) {
	c.mu.Lock()
	if c.closed || c.errorDetailsOpen == open || (open && c.err == nil) {
		c.mu.Unlock()
		return
	}
	c.errorDetailsOpen = open
	notify := c.scheduleNotifyLocked()
	c.mu.Unlock()
	if notify {
		c.dispatch(c.flushWatchers)
	}
}

// Relaunch restarts the app into the installed update.
func (c *Controller) Relaunch() {
	c.mu.Lock()
	if c.closed || c.state != StateReady || c.relaunching {
		c.mu.Unlock()
		return
	}
	c.relaunching = true
	c.mu.Unlock()
	c.backend.Relaunch()
}
