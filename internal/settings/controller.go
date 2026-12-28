package settings

import (
	"strings"
	"sync"

	"my-tools/locales"
)

// Controller owns the current preferences and persists changes before
// publishing them.
type Controller struct {
	mu       sync.Mutex
	store    *Store
	prefs    Preferences
	message  string
	watchers map[int]func()
	nextID   int
}

func NewController(store *Store, initial Preferences) *Controller {
	prefs, _ := normalizePreferences(initial)
	return &Controller{
		store:    store,
		prefs:    prefs,
		watchers: make(map[int]func()),
	}
}

func (c *Controller) Preferences() Preferences {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.prefs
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

func (c *Controller) VocabTargetLanguage() VocabTargetLanguage {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.prefs.VocabTargetLanguage
}

func (c *Controller) VocabDictionaries() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.prefs.VocabDictionaries...)
}

// Watch registers a change callback and returns a function that removes
// only this callback. Callbacks run on the goroutine that calls a setter.
func (c *Controller) Watch(fn func()) func() {
	if fn == nil {
		return func() {}
	}
	c.mu.Lock()
	c.nextID++
	id := c.nextID
	c.watchers[id] = fn
	c.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			c.mu.Lock()
			delete(c.watchers, id)
			c.mu.Unlock()
		})
	}
}

func (c *Controller) SetTheme(theme Theme) error {
	if !theme.valid() {
		c.fail(locales.SettingsErrorInvalidTheme())
		return ErrInvalidTheme
	}
	c.mu.Lock()
	next := c.prefs
	next.Theme = theme
	return c.saveLocked(next)
}

func (c *Controller) SetLightTheme(theme LightTheme) error {
	if !theme.valid() {
		c.fail(locales.SettingsErrorInvalidLightTheme())
		return ErrInvalidLightTheme
	}
	c.mu.Lock()
	next := c.prefs
	next.LightTheme = theme
	return c.saveLocked(next)
}

func (c *Controller) SetDarkTheme(theme DarkTheme) error {
	if !theme.valid() {
		c.fail(locales.SettingsErrorInvalidDarkTheme())
		return ErrInvalidDarkTheme
	}
	c.mu.Lock()
	next := c.prefs
	next.DarkTheme = theme
	return c.saveLocked(next)
}

func (c *Controller) SetAccent(accent AccentColor) error {
	if !accent.valid() {
		c.fail(locales.SettingsErrorInvalidAccent())
		return ErrInvalidAccent
	}
	c.mu.Lock()
	next := c.prefs
	next.Accent = AccentColor(strings.ToUpper(string(accent)))
	return c.saveLocked(next)
}

func (c *Controller) SetFont(font string) error {
	font = strings.TrimSpace(font)
	if !validFontFamily(font) {
		c.fail(locales.SettingsErrorInvalidFont())
		return ErrInvalidFont
	}
	c.mu.Lock()
	next := c.prefs
	next.Font = font
	return c.saveLocked(next)
}

func (c *Controller) SetFontSize(size int) error {
	if !validFontSize(size) {
		c.fail(locales.SettingsErrorInvalidFontSize())
		return ErrInvalidFontSize
	}
	c.mu.Lock()
	next := c.prefs
	next.FontSize = size
	return c.saveLocked(next)
}

func (c *Controller) SetUpdateFrequency(frequency UpdateFrequency) error {
	if !frequency.valid() {
		c.fail(locales.SettingsErrorInvalidUpdateFrequency())
		return ErrInvalidUpdateFrequency
	}
	c.mu.Lock()
	next := c.prefs
	next.UpdateFrequency = frequency
	return c.saveLocked(next)
}

func (c *Controller) SetLanguage(language Language) error {
	if !language.valid() {
		c.fail(locales.SettingsErrorInvalidLanguage())
		return ErrInvalidLanguage
	}
	c.mu.Lock()
	next := c.prefs
	next.Language = language
	return c.saveLocked(next)
}

func (c *Controller) SetVocabTargetLanguage(language VocabTargetLanguage) error {
	if !language.valid() {
		c.fail(locales.SettingsErrorInvalidVocabTargetLanguage())
		return ErrInvalidVocabTargetLanguage
	}
	c.mu.Lock()
	next := c.prefs
	next.VocabTargetLanguage = language
	return c.saveLocked(next)
}

func (c *Controller) SetVocabDictionaries(ids []string) error {
	normalized, ok := normalizeVocabDictionaries(ids)
	if !ok {
		c.fail(locales.SettingsErrorInvalidVocabDictionaries())
		return ErrInvalidVocabDictionaries
	}
	c.mu.Lock()
	next := c.prefs
	next.VocabDictionaries = normalized
	return c.saveLocked(next)
}

func (c *Controller) fail(message string) {
	c.mu.Lock()
	c.message = message
	c.mu.Unlock()
	c.notify()
}

// saveLocked persists next and publishes it. c.mu must be held.
func (c *Controller) saveLocked(next Preferences) error {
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
	c.mu.Lock()
	fns := make([]func(), 0, len(c.watchers))
	for _, fn := range c.watchers {
		fns = append(fns, fn)
	}
	c.mu.Unlock()
	for _, fn := range fns {
		fn()
	}
}
