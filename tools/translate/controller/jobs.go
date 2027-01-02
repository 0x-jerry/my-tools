package controller

import (
	"context"

	"my-tools/tools/translate/adapter"
)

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
	c.startTranslationLocked(floatingRequest{
		text: text,
		from: c.applied.From,
		to:   c.applied.To,
	}, taskPage)
	c.notifyLocked()
	c.mu.Unlock()
	return nil
}

func (c *Controller) startTranslationLocked(req floatingRequest, owner taskOwner) {
	c.cancelIdleLocked()
	job := c.job + 1
	c.job = job
	from, to := req.from, req.to
	if owner == taskPage {
		from, to = c.applied.From, c.applied.To
	}
	ad := c.adapter
	var eng adapter.Engine
	if c.engine != nil && c.engineFrom == from && c.engineTo == to {
		eng = c.engine
	}
	ctx, cancel := context.WithCancel(c.ctx)
	c.translateCancel = cancel
	c.activeOwner = owner
	if owner == taskPage {
		c.state.Translating = true
		c.state.Result = ""
		c.state.IssueKind = ""
		c.state.Issue = ""
	} else {
		c.activeFloatSeq = req.seq
		c.floating.Phase = FloatingTranslating
		c.floating.Result = ""
		c.floating.IssueKind = ""
		c.floating.Issue = ""
	}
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
			out, err = eng.Translate(ctx, req.text)
		}
		c.post(func() {
			c.mu.Lock()
			current := !c.closed && c.job == job && c.activeOwner == owner
			shouldClose := false
			if current {
				c.translateCancel = nil
				cancel()
				c.activeOwner = taskNone
				if owner == taskPage {
					c.state.Translating = false
					if err != nil {
						c.state.IssueKind = "translate"
						c.state.Issue = err.Error()
					} else {
						c.state.Result = out
					}
				} else if c.activeFloatSeq == req.seq && c.floatingSeq == req.seq {
					if err != nil {
						c.floating.Phase = FloatingFailed
						c.floating.IssueKind = "translate"
						c.floating.Issue = err.Error()
					} else {
						c.floating.Phase = FloatingDone
						c.floating.Result = out
					}
				}
				if eng != nil && c.engine != eng {
					shouldClose = true
				}
				if !c.startPendingFloatLocked() && c.engine != nil && !shouldClose {
					c.scheduleIdleLocked()
				}
			} else if eng != nil {
				if c.engine == eng {
					c.engine = nil
					c.engineFrom, c.engineTo = "", ""
				}
				shouldClose = true
			}
			c.notifyLocked()
			c.mu.Unlock()
			if shouldClose && eng != nil {
				_ = eng.Close()
			}
		})
	}()
}
