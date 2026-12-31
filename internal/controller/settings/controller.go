package settings

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"sync"

	"my-tools/internal/observer"
	"my-tools/locales"
)

// Controller owns the current preferences and persists changes before
// publishing them.
type Controller struct {
	mu       sync.Mutex
	store    *Store
	prefs    Preferences
	message  string
	watchers observer.Set
}

func NewController(store *Store, initial Preferences) *Controller {
	prefs, _ := normalizePreferences(initial)
	return &Controller{
		store: store,
		prefs: prefs,
	}
}

func (c *Controller) Preferences() Preferences {
	c.mu.Lock()
	defer c.mu.Unlock()
	prefs := c.prefs
	prefs.DisabledTools = append([]string(nil), prefs.DisabledTools...)
	prefs.ToolSettings = cloneToolSettings(prefs.ToolSettings)
	return prefs
}

func cloneToolSettings(settings map[string]json.RawMessage) map[string]json.RawMessage {
	if settings == nil {
		return nil
	}
	out := make(map[string]json.RawMessage, len(settings))
	for id, raw := range settings {
		out[id] = append(json.RawMessage(nil), raw...)
	}
	return out
}

func (c *Controller) Theme() Theme {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.prefs.Theme
}

func (c *Controller) LightTheme() LightTheme {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.prefs.LightTheme
}

func (c *Controller) DarkTheme() DarkTheme {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.prefs.DarkTheme
}

func (c *Controller) Accent() AccentColor {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.prefs.Accent
}

func (c *Controller) Font() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.prefs.Font
}

func (c *Controller) FontSize() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.prefs.FontSize
}

func (c *Controller) UpdateFrequency() UpdateFrequency {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.prefs.UpdateFrequency
}

func (c *Controller) Language() Language {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.prefs.Language
}

func (c *Controller) Message() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.message
}

func (c *Controller) ToolDisabled(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Contains(c.prefs.DisabledTools, id)
}

func (c *Controller) SetToolEnabled(id string, enabled bool) error {
	if !validToolID(id) {
		c.fail(locales.SettingsErrorInvalidTool())
		return ErrInvalidToolID
	}
	return c.update(func(next *Preferences) {
		ids := make([]string, 0, len(next.DisabledTools)+1)
		for _, disabled := range next.DisabledTools {
			if disabled != id {
				ids = append(ids, disabled)
			}
		}
		if !enabled {
			ids = append(ids, id)
		}
		next.DisabledTools = ids
	})
}

func (c *Controller) ToolSettings(id string) json.RawMessage {
	c.mu.Lock()
	defer c.mu.Unlock()
	raw := c.prefs.ToolSettings[id]
	if raw == nil {
		return nil
	}
	return append(json.RawMessage(nil), raw...)
}

// Watch registers a change callback and returns a function that removes
// only this callback. Callbacks run on the goroutine that calls a setter.
func (c *Controller) Watch(fn func()) func() {
	return c.watchers.Add(fn)
}

func (c *Controller) SetTheme(theme Theme) error {
	if !theme.valid() {
		c.fail(locales.SettingsErrorInvalidTheme())
		return ErrInvalidTheme
	}
	return c.update(func(next *Preferences) { next.Theme = theme })
}

func (c *Controller) SetLightTheme(theme LightTheme) error {
	if !theme.valid() {
		c.fail(locales.SettingsErrorInvalidLightTheme())
		return ErrInvalidLightTheme
	}
	return c.update(func(next *Preferences) { next.LightTheme = theme })
}

func (c *Controller) SetDarkTheme(theme DarkTheme) error {
	if !theme.valid() {
		c.fail(locales.SettingsErrorInvalidDarkTheme())
		return ErrInvalidDarkTheme
	}
	return c.update(func(next *Preferences) { next.DarkTheme = theme })
}

func (c *Controller) SetAccent(accent AccentColor) error {
	if !accent.valid() {
		c.fail(locales.SettingsErrorInvalidAccent())
		return ErrInvalidAccent
	}
	value := AccentColor(strings.ToUpper(string(accent)))
	return c.update(func(next *Preferences) { next.Accent = value })
}

func (c *Controller) SetFont(font string) error {
	font = strings.TrimSpace(font)
	if !validFontFamily(font) {
		c.fail(locales.SettingsErrorInvalidFont())
		return ErrInvalidFont
	}
	return c.update(func(next *Preferences) { next.Font = font })
}

func (c *Controller) SetFontSize(size int) error {
	if !validFontSize(size) {
		c.fail(locales.SettingsErrorInvalidFontSize())
		return ErrInvalidFontSize
	}
	return c.update(func(next *Preferences) { next.FontSize = size })
}

func (c *Controller) SetUpdateFrequency(frequency UpdateFrequency) error {
	if !frequency.valid() {
		c.fail(locales.SettingsErrorInvalidUpdateFrequency())
		return ErrInvalidUpdateFrequency
	}
	return c.update(func(next *Preferences) { next.UpdateFrequency = frequency })
}

func (c *Controller) SetLanguage(language Language) error {
	if !language.valid() {
		c.fail(locales.SettingsErrorInvalidLanguage())
		return ErrInvalidLanguage
	}
	return c.update(func(next *Preferences) { next.Language = language })
}

func (c *Controller) SetToolSettings(id string, raw json.RawMessage, normalize func(json.RawMessage) (json.RawMessage, error)) error {
	if normalize != nil {
		normalized, err := normalize(raw)
		if err != nil {
			c.fail(err.Error())
			return err
		}
		raw = normalized
	}
	if id == "" || !validToolSettings(raw) {
		c.fail(ErrInvalidToolSettings.Error())
		return ErrInvalidToolSettings
	}
	return c.update(func(next *Preferences) {
		next.ToolSettings = maps.Clone(next.ToolSettings)
		if next.ToolSettings == nil {
			next.ToolSettings = map[string]json.RawMessage{}
		}
		next.ToolSettings[id] = append(json.RawMessage(nil), raw...)
	})
}

func (c *Controller) fail(message string) {
	c.mu.Lock()
	c.message = message
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) update(change func(*Preferences)) error {
	c.mu.Lock()
	next := c.prefs
	change(&next)
	normalized, err := normalizePreferences(next)
	if err == nil {
		err = c.store.Save(normalized)
	}
	if err != nil {
		c.message = locales.SettingsErrorSaveFailed(err.Error())
		c.mu.Unlock()
		c.notify()
		return err
	}
	c.prefs = normalized
	c.message = ""
	c.mu.Unlock()
	c.notify()
	return nil
}

func (c *Controller) notify() {
	c.watchers.Notify()
}
