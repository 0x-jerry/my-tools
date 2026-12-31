package controller

import (
	"encoding/json"
	"sync"

	appsettings "my-tools/internal/controller/settings"
)

// Status is what the page shows about the runtime.
type Status string

const (
	StatusOff         Status = "off"
	StatusNoContent   Status = "no-content"
	StatusRunning     Status = "running"
	StatusFailed      Status = "failed"
	StatusUnsupported Status = "unsupported"
)

// Controller owns this tool's settings and runtime status.
type Controller struct {
	settings *appsettings.Controller

	mu          sync.Mutex
	applied     Settings
	status      Status
	statusError string
	retryToken  int
	closed      bool
	nextID      int
	settingsSub map[int]func()
	statusSub   map[int]func()
	unwatch     func()
}

// New subscribes to the application settings controller.
func New(settings *appsettings.Controller) *Controller {
	c := &Controller{
		settings:    settings,
		applied:     Defaults(),
		status:      StatusOff,
		settingsSub: map[int]func(){},
		statusSub:   map[int]func(){},
	}
	if settings != nil {
		c.applied = c.readSettings()
		c.unwatch = settings.Watch(c.reload)
	}
	return c
}

func (c *Controller) readSettings() Settings {
	if c.settings == nil {
		return Defaults()
	}
	raw := c.settings.ToolSettings(ToolID)
	if len(raw) == 0 {
		return Defaults()
	}
	parsed, err := ParseSettings(raw)
	if err != nil {
		return Defaults()
	}
	return parsed
}

func (c *Controller) reload() {
	c.mu.Lock()
	closed := c.closed
	c.mu.Unlock()
	if closed {
		return
	}
	next := c.readSettings()
	c.mu.Lock()
	if c.closed || next == c.applied {
		c.mu.Unlock()
		return
	}
	c.applied = next
	c.mu.Unlock()
	c.notifySettings()
}

// Settings returns the current applied settings.
func (c *Controller) Settings() Settings {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.applied
}

// SetSettings persists and applies all settings.
func (c *Controller) SetSettings(next Settings) error {
	raw, err := SettingsModel{}.Normalize(mustJSON(next))
	if err != nil {
		return err
	}
	if c.settings == nil {
		return c.applyLocal(next)
	}
	if err := c.settings.SetToolSettings(ToolID, raw, SettingsModel{}.Normalize); err != nil {
		return err
	}
	return nil
}

func mustJSON(v any) json.RawMessage {
	data, _ := json.Marshal(v)
	return data
}

func (c *Controller) applyLocal(next Settings) error {
	normalized, err := SettingsModel{}.Normalize(mustJSON(next))
	if err != nil {
		return err
	}
	parsed, err := ParseSettings(normalized)
	if err != nil {
		return err
	}
	c.mu.Lock()
	if c.closed || parsed == c.applied {
		c.mu.Unlock()
		return nil
	}
	c.applied = parsed
	c.mu.Unlock()
	c.notifySettings()
	return nil
}

func (c *Controller) update(fn func(*Settings)) error {
	next := c.Settings()
	fn(&next)
	return c.SetSettings(next)
}

func (c *Controller) SetEnabled(enabled bool) error {
	return c.update(func(s *Settings) { s.Enabled = enabled })
}

func (c *Controller) SetShowKeyboard(show bool) error {
	return c.update(func(s *Settings) { s.ShowKeyboard = show })
}

func (c *Controller) SetShowMouse(show bool) error {
	return c.update(func(s *Settings) { s.ShowMouse = show })
}

func (c *Controller) SetPosition(position string) error {
	return c.update(func(s *Settings) { s.Position = position })
}

func (c *Controller) SetHighlightColor(color string) error {
	return c.update(func(s *Settings) { s.HighlightColor = color })
}

// Status reports the runtime state shown by the page.
func (c *Controller) Status() (Status, string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.status, c.statusError
}

// SetStatus updates the runtime state and notifies only on change.
func (c *Controller) SetStatus(status Status, errMsg string) {
	c.mu.Lock()
	if c.closed || (c.status == status && c.statusError == errMsg) {
		c.mu.Unlock()
		return
	}
	c.status = status
	c.statusError = errMsg
	c.mu.Unlock()
	c.notifyStatus()
}

// RetryToken counts explicit retry requests from the page.
func (c *Controller) RetryToken() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.retryToken
}

// Retry asks the runtime to try starting again.
func (c *Controller) Retry() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.retryToken++
	c.mu.Unlock()
	c.notifySettings()
}

// WatchSettings observes settings and retry requests.
func (c *Controller) WatchSettings(fn func()) func() {
	return c.add(c.settingsSub, fn)
}

// WatchStatus observes runtime status changes.
func (c *Controller) WatchStatus(fn func()) func() {
	return c.add(c.statusSub, fn)
}

func (c *Controller) add(target map[int]func(), fn func()) func() {
	if fn == nil {
		return func() {}
	}
	var remove func()
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return func() {}
	}
	c.nextID++
	id := c.nextID
	target[id] = fn
	remove = func() {
		c.mu.Lock()
		delete(target, id)
		c.mu.Unlock()
	}
	c.mu.Unlock()
	var once sync.Once
	return func() { once.Do(remove) }
}

func (c *Controller) notifySettings() { c.notify(c.settingsSub) }

func (c *Controller) notifyStatus() { c.notify(c.statusSub) }

func (c *Controller) notify(target map[int]func()) {
	c.mu.Lock()
	fns := make([]func(), 0, len(target))
	for _, fn := range target {
		fns = append(fns, fn)
	}
	c.mu.Unlock()
	for _, fn := range fns {
		fn()
	}
}

// Close releases the application settings subscription.
func (c *Controller) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	unwatch := c.unwatch
	c.unwatch = nil
	c.settingsSub = map[int]func(){}
	c.statusSub = map[int]func(){}
	c.mu.Unlock()
	if unwatch != nil {
		unwatch()
	}
	return nil
}

// Dirty reports unsaved edits; settings save immediately.
func (c *Controller) Dirty() bool { return false }
