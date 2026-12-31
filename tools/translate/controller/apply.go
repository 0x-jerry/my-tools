package controller

import (
	"encoding/json"

	"my-tools/tools/translate/adapter"
)

func (c *Controller) busyLocked() bool {
	return c.state.Installing || c.activeOwner != taskNone || c.pendingFloat != nil
}

func (c *Controller) saveLocked(next Settings) error {
	model := SettingsModel{Registry: c.registry}
	if c.settings != nil {
		c.saving.Store(true)
		defer c.saving.Store(false)
		raw, err := json.Marshal(next)
		if err != nil {
			return err
		}
		if err := c.settings.SetToolSettings(ToolID, raw, model.Normalize); err != nil {
			return err
		}
	}
	raw, _ := json.Marshal(next)
	normalized, err := model.Normalize(raw)
	if err != nil {
		return err
	}
	next, err = ParseSettings(normalized)
	if err != nil {
		return err
	}
	if err := c.applyLocked(next); err != nil {
		return err
	}
	c.notifyLocked()
	return nil
}

func (c *Controller) settingsChanged() {
	if c.saving.Load() {
		return
	}
	c.post(func() {
		c.mu.Lock()
		if c.closed || c.settings == nil {
			c.mu.Unlock()
			return
		}
		model := SettingsModel{Registry: c.registry}
		raw := c.settings.ToolSettings(ToolID)
		normalized, err := model.Normalize(raw)
		if err != nil {
			c.mu.Unlock()
			return
		}
		next, err := ParseSettings(normalized)
		if err != nil || next == c.applied {
			c.mu.Unlock()
			return
		}
		if c.busyLocked() && (next.Engine != c.applied.Engine || next.From != c.applied.From || next.To != c.applied.To) {
			c.mu.Unlock()
			return
		}
		if err := c.applyLocked(next); err != nil {
			c.mu.Unlock()
			return
		}
		c.notifyLocked()
		c.mu.Unlock()
	})
}

func (c *Controller) applyLocked(next Settings) error {
	engineChanged := next.Engine != c.applied.Engine
	pairChanged := next.From != c.applied.From || next.To != c.applied.To
	delayChanged := next.UnloadMinutes != c.applied.UnloadMinutes
	ad := c.adapter
	if engineChanged {
		factory, ok := c.registry.Get(next.Engine)
		if !ok {
			return adapter.ErrUnsupported
		}
		opened, err := factory.Open(c.dataDir)
		if err != nil {
			return err
		}
		ad = opened
	}
	var old adapter.Engine
	if engineChanged || pairChanged {
		c.cancelIdleLocked()
		old = c.engine
		c.engine = nil
		c.engineFrom, c.engineTo = "", ""
	}
	c.applied = next
	c.adapter = ad
	if engineChanged || pairChanged {
		c.state.Result = ""
		c.state.IssueKind = ""
		c.state.Issue = ""
		c.floating = FloatingState{}
	}
	if old != nil && c.activeOwner == taskNone {
		_ = old.Close()
		old = nil
	}
	if old != nil {
		go func() { _ = old.Close() }()
	}
	if delayChanged && c.engine != nil && c.activeOwner == taskNone && c.pendingFloat == nil {
		c.scheduleIdleLocked()
	}
	c.refreshLocked()
	return nil
}
