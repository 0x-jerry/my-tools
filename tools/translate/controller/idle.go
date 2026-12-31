package controller

import "time"

type stopTimer interface {
	Stop() bool
}

type idleState struct {
	schedule func(time.Duration, func()) stopTimer
	timer    stopTimer
	gen      uint64
}

func newIdleState() *idleState {
	return &idleState{
		schedule: func(d time.Duration, fn func()) stopTimer {
			return time.AfterFunc(d, fn)
		},
	}
}

func (c *Controller) cancelIdleLocked() {
	if c.idle == nil {
		return
	}
	c.idle.gen++
	if c.idle.timer != nil {
		c.idle.timer.Stop()
		c.idle.timer = nil
	}
}

func (c *Controller) scheduleIdleLocked() {
	c.cancelIdleLocked()
	if c.idle == nil || c.closed || c.engine == nil || c.activeOwner != taskNone || c.pendingFloat != nil || c.state.Installing {
		return
	}
	delay := time.Duration(c.applied.UnloadMinutes) * time.Minute
	if delay <= 0 {
		return
	}
	gen := c.idle.gen
	c.idle.timer = c.idle.schedule(delay, func() {
		c.mu.Lock()
		if c.closed || c.idle.gen != gen || c.activeOwner != taskNone || c.pendingFloat != nil || c.engine == nil {
			c.mu.Unlock()
			return
		}
		eng := c.engine
		c.engine = nil
		c.engineFrom, c.engineTo = "", ""
		c.idle.timer = nil
		c.mu.Unlock()
		_ = eng.Close()
	})
}
