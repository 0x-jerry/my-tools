package controller

import (
	"unicode/utf8"

	"my-tools/internal/tool"
	"my-tools/tools/translate/locales"
)

func (c *Controller) DeleteModels() error {
	c.mu.Lock()
	if c.busyLocked() {
		c.mu.Unlock()
		return ErrBusy
	}
	ad := c.adapter
	c.cancelIdleLocked()
	eng := c.engine
	c.engine = nil
	c.engineFrom, c.engineTo = "", ""
	c.mu.Unlock()
	if eng != nil {
		_ = eng.Close()
	}
	if ad == nil {
		return ErrNoEngine
	}
	err := ad.DeleteAll()
	c.mu.Lock()
	c.refreshLocked()
	if err != nil {
		c.state.IssueKind = "delete"
		c.state.Issue = err.Error()
	} else {
		c.state.IssueKind = ""
		c.state.Issue = ""
	}
	c.notifyLocked()
	c.mu.Unlock()
	return err
}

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
	cancelInstalls := make([]*installTask, 0, len(c.installTasks))
	for _, task := range c.installTasks {
		cancelInstalls = append(cancelInstalls, task)
	}
	cancelTranslate := c.translateCancel
	c.installTasks = nil
	c.translateCancel = nil
	c.job++
	translating := c.activeOwner != taskNone
	eng := c.engine
	c.engine = nil
	c.activeOwner = taskNone
	c.pendingFloat = nil
	c.mu.Unlock()
	for _, task := range cancelInstalls {
		task.cancel()
	}
	if cancelTranslate != nil {
		cancelTranslate()
	}
	if unwatch != nil {
		unwatch()
	}
	if !translating && eng != nil {
		return eng.Close()
	}
	return nil
}

func (c *Controller) Dirty() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state.Installing || c.state.Translating
}

func (c *Controller) LeaveConfirm() tool.ConfirmRequest {
	c.mu.Lock()
	installing := c.state.Installing
	c.mu.Unlock()
	if installing {
		return tool.ConfirmRequest{
			Title:        locales.TranslateLeaveInstallTitle(),
			Message:      locales.TranslateLeaveInstallMessage(),
			ConfirmLabel: locales.TranslateLeaveStay(),
			Danger:       true,
		}
	}
	return tool.ConfirmRequest{
		Title:        locales.TranslateLeaveTranslateTitle(),
		Message:      locales.TranslateLeaveTranslateMessage(),
		ConfirmLabel: locales.TranslateLeaveStay(),
		Danger:       true,
	}
}

func validText(text string) error {
	if !utf8.ValidString(text) {
		return ErrEmpty
	}
	if len([]rune(text)) == 0 || len([]rune(text)) > MaxInputRunes || isBlank(text) {
		if isBlank(text) {
			return ErrEmpty
		}
		return ErrTooLong
	}
	return nil
}

func isBlank(s string) bool {
	for _, r := range s {
		if r != ' ' && r != '\t' && r != '\n' && r != '\r' {
			return false
		}
	}
	return true
}

func (c *Controller) ClearResult() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.Installing || c.state.Translating {
		return
	}
	if c.state.Result == "" && c.state.Issue == "" {
		return
	}
	c.state.Result = ""
	c.state.IssueKind = ""
	c.state.Issue = ""
	c.notifyLocked()
}
