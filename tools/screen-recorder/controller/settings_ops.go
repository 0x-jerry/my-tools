package controller

func (c *Controller) readSettings() Settings {
	if c.settings == nil {
		return Defaults()
	}
	raw := c.settings.ToolSettings(ToolID)
	if len(raw) == 0 {
		return Defaults()
	}
	normalized, err := SettingsModel{}.Normalize(raw)
	if err != nil {
		return Defaults()
	}
	s, err := ParseSettings(normalized)
	if err != nil {
		return Defaults()
	}
	return s
}

func (c *Controller) settingsChanged() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	next := c.readSettings()
	if next == c.applied {
		c.mu.Unlock()
		return
	}
	c.applied = next
	c.state.Settings = next
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) SetFrameRate(rate int) error {
	next := c.Settings()
	next.FrameRate = rate
	return c.setSettings(next)
}

func (c *Controller) SetShowCursor(show bool) error {
	next := c.Settings()
	next.ShowCursor = show
	return c.setSettings(next)
}

func (c *Controller) setSettings(next Settings) error {
	normalized, err := SettingsModel{}.Normalize(mustJSON(next))
	if err != nil {
		return err
	}
	if c.settings == nil {
		s, err := ParseSettings(normalized)
		if err != nil {
			return err
		}
		c.mu.Lock()
		c.applied = s
		c.state.Settings = s
		c.mu.Unlock()
		c.notify()
		return nil
	}
	return c.settings.SetToolSettings(ToolID, normalized, SettingsModel{}.Normalize)
}
