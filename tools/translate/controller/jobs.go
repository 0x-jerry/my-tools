package controller

import (
	"context"
	"errors"

	"my-tools/tools/translate/adapter"
)

func (c *Controller) StartInstall() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return ErrBusy
	}
	if c.busyLocked() {
		c.mu.Unlock()
		return ErrBusy
	}
	if len(c.state.Plan.Missing) == 0 {
		c.mu.Unlock()
		return nil
	}
	job := c.job + 1
	c.job = job
	from, to := c.applied.From, c.applied.To
	ad := c.adapter
	ctx, cancel := context.WithCancel(c.ctx)
	c.installCancel = cancel
	c.state.Installing = true
	c.state.Progress = adapter.Progress{Total: c.state.Plan.Bytes}
	c.state.IssueKind = ""
	c.state.Issue = ""
	c.notifyLocked()
	c.mu.Unlock()

	go func() {
		err := ad.Install(ctx, from, to, func(p adapter.Progress) {
			c.post(func() {
				c.mu.Lock()
				defer c.mu.Unlock()
				if c.closed || c.job != job || !c.state.Installing {
					return
				}
				c.state.Progress = p
				c.notifyLocked()
			})
		})
		c.post(func() {
			c.mu.Lock()
			if c.closed || c.job != job {
				c.mu.Unlock()
				return
			}
			c.installCancel = nil
			cancel()
			c.state.Installing = false
			c.refreshLocked()
			if err != nil && !errors.Is(err, context.Canceled) {
				c.state.IssueKind = "install"
				c.state.Issue = err.Error()
			}
			c.notifyLocked()
			c.mu.Unlock()
		})
	}()
	return nil
}

func (c *Controller) CancelInstall() {
	c.mu.Lock()
	cancel := c.installCancel
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (c *Controller) Translate(text string) error {
	if err := validText(text); err != nil {
		return err
	}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return adapter.ErrEngine
	}
	if c.busyLocked() {
		c.mu.Unlock()
		return ErrBusy
	}
	if len(c.state.Plan.Missing) > 0 {
		c.mu.Unlock()
		return adapter.ErrIncomplete
	}
	c.cancelIdleLocked()
	job := c.job + 1
	c.job = job
	from, to := c.applied.From, c.applied.To
	ad := c.adapter
	var eng adapter.Engine
	if c.engine != nil && c.engineFrom == from && c.engineTo == to {
		eng = c.engine
	}
	ctx, cancel := context.WithCancel(c.ctx)
	c.translateCancel = cancel
	c.state.Translating = true
	c.state.Result = ""
	c.state.IssueKind = ""
	c.state.Issue = ""
	c.notifyLocked()
	c.mu.Unlock()

	go func() {
		var err error
		if eng == nil {
			eng, err = ad.NewEngine(from, to)
			if err == nil {
				c.mu.Lock()
				if c.closed || c.job != job {
					c.mu.Unlock()
					_ = eng.Close()
					return
				}
				c.engine, c.engineFrom, c.engineTo = eng, from, to
				c.mu.Unlock()
			}
		}
		var out string
		if err == nil {
			out, err = eng.Translate(ctx, text)
		}
		c.post(func() {
			c.mu.Lock()
			current := !c.closed && c.job == job
			shouldClose := false
			if current {
				c.translateCancel = nil
				cancel()
				c.state.Translating = false
				if err != nil {
					c.state.IssueKind = "translate"
					c.state.Issue = err.Error()
				} else {
					c.state.Result = out
				}
				if eng != nil && c.engine != eng {
					shouldClose = true
				} else if c.engine != nil {
					c.scheduleIdleLocked()
				}
				c.notifyLocked()
			} else if eng != nil {
				if c.engine == eng {
					c.engine = nil
					c.engineFrom, c.engineTo = "", ""
				}
				shouldClose = true
			}
			c.mu.Unlock()
			if shouldClose && eng != nil {
				_ = eng.Close()
			}
		})
	}()
	return nil
}
