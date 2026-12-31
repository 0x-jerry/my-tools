package update

import "time"

func (c *Controller) onTimer() {
	c.mu.Lock()
	c.timer = nil
	if c.closed || !c.started {
		c.mu.Unlock()
		return
	}
	c.armLocked(c.interval)
	run := c.state == StateIdle
	c.mu.Unlock()
	if run {
		c.startCheck(false)
	}
}

func (c *Controller) armLocked(delay time.Duration) {
	if c.closed || !c.started {
		return
	}
	c.stopTimerLocked()
	c.timer = c.afterFunc(delay, c.onTimer)
}

func (c *Controller) stopTimerLocked() {
	if c.timer != nil {
		c.timer()
		c.timer = nil
	}
}

func (c *Controller) scheduleNotifyLocked() bool {
	if c.notifyPending {
		return false
	}
	c.notifyPending = true
	return true
}

func (c *Controller) flushWatchers() {
	c.mu.Lock()
	c.notifyPending = false
	c.mu.Unlock()
	c.watchers.Notify()
}
