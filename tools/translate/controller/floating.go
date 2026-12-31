package controller

import (
	"errors"

	"my-tools/tools/translate/adapter"
)

const (
	FloatingWaiting     = "waiting"
	FloatingTranslating = "translating"
	FloatingDone        = "done"
	FloatingMissing     = "missing"
	FloatingFailed      = "failed"
)

type FloatingState struct {
	Seq       uint64
	Source    string
	From      string
	To        string
	Phase     string
	Result    string
	IssueKind string
	Issue     string
}

type taskOwner uint8

const (
	taskNone taskOwner = iota
	taskPage
	taskFloating
)

type floatingRequest struct {
	seq  uint64
	text string
	from string
	to   string
}

func (c *Controller) Floating() FloatingState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.floating
}

func (c *Controller) TranslateFloating(text string) error {
	err := validText(text)
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return adapter.ErrEngine
	}
	if errors.Is(err, ErrEmpty) || errors.Is(err, ErrTooLong) {
		c.floatingSeq++
		c.pendingFloat = nil
		c.floating = FloatingState{
			Seq:       c.floatingSeq,
			From:      c.applied.From,
			To:        c.applied.To,
			Phase:     FloatingFailed,
			IssueKind: "input",
		}
		if errors.Is(err, ErrTooLong) {
			c.floating.Issue = "long"
		}
		c.notifyLocked()
		c.mu.Unlock()
		return err
	}
	if err != nil {
		c.mu.Unlock()
		return err
	}
	c.floatingSeq++
	seq := c.floatingSeq
	c.floating = FloatingState{
		Seq:    seq,
		Source: text,
		From:   c.applied.From,
		To:     c.applied.To,
		Phase:  FloatingWaiting,
	}
	req := &floatingRequest{seq: seq, text: text, from: c.applied.From, to: c.applied.To}
	switch {
	case c.state.Installing:
		c.pendingFloat = req
	case len(c.state.Plan.Missing) > 0:
		c.floating.Phase = FloatingMissing
		c.pendingFloat = nil
	case c.activeOwner != taskNone:
		c.pendingFloat = req
	default:
		c.pendingFloat = nil
		c.startTranslationLocked(*req, taskFloating)
	}
	c.notifyLocked()
	c.mu.Unlock()
	return nil
}

func (c *Controller) startPendingFloatLocked() bool {
	if c.pendingFloat == nil || c.state.Installing || len(c.state.Plan.Missing) > 0 || c.activeOwner != taskNone {
		return false
	}
	req := *c.pendingFloat
	c.pendingFloat = nil
	c.startTranslationLocked(req, taskFloating)
	return true
}

func (c *Controller) ClearFloating() {
	c.mu.Lock()
	if c.closed || c.state.Installing || c.pendingFloat != nil || c.activeOwner == taskFloating {
		c.mu.Unlock()
		return
	}
	c.floatingSeq++
	c.floating = FloatingState{Seq: c.floatingSeq, From: c.applied.From, To: c.applied.To}
	c.notifyLocked()
	c.mu.Unlock()
}
