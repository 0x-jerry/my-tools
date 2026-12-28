package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Theme selects the app's appearance.
type Theme string

const (
	ThemeSystem Theme = "system"
	ThemeLight  Theme = "light"
	ThemeDark   Theme = "dark"

	legacyThemeBeige Theme = "beige"
)

// LightTheme selects the palette used when the app appears light.
type LightTheme string

const (
	LightThemeStandard LightTheme = "light"
	LightThemeBeige    LightTheme = "beige"
)

// DarkTheme selects the palette used when the app appears dark.
type DarkTheme string

const (
	DarkThemeStandard DarkTheme = "dark"
)

// Language selects the interface language.
type Language string

const (
	LanguageSystem  Language = "system"
	LanguageChinese Language = "zh-Hans"
	LanguageEnglish Language = "en"
)

// AccentColor is an optional custom accent color as #RRGGBB.
type AccentColor string

var (
	ErrInvalidTheme      = errors.New("settings: invalid theme")
	ErrInvalidLightTheme = errors.New("settings: invalid light theme")
	ErrInvalidDarkTheme  = errors.New("settings: invalid dark theme")
	ErrInvalidAccent     = errors.New("settings: invalid accent color")
	ErrInvalidLanguage   = errors.New("settings: invalid language")
	ErrInvalidToolID     = errors.New("settings: invalid tool id")

	ErrInvalidToolSettings = errors.New("settings: invalid tool settings")
)

const (
	DefaultFontSize = 14
	MinFontSize     = 12
	MaxFontSize     = 18
)

// UpdateFrequency selects how often the app checks for updates in the background.
type UpdateFrequency string

const (
	UpdateFrequencyDaily   UpdateFrequency = "daily"
	UpdateFrequencyWeekly  UpdateFrequency = "weekly"
	UpdateFrequencyMonthly UpdateFrequency = "monthly"
)

var (
	ErrInvalidFont            = errors.New("settings: invalid font")
	ErrInvalidFontSize        = errors.New("settings: invalid font size")
	ErrInvalidUpdateFrequency = errors.New("settings: invalid update frequency")
)

// Preferences are the settings saved between launches.
type Preferences struct {
	Theme           Theme           `json:"theme"`
	LightTheme      LightTheme      `json:"lightTheme,omitempty"`
	DarkTheme       DarkTheme       `json:"darkTheme,omitempty"`
	Accent          AccentColor     `json:"accent,omitempty"`
	Font            string          `json:"font,omitempty"`
	FontSize        int             `json:"fontSize,omitempty"`
	UpdateFrequency UpdateFrequency `json:"updateFrequency,omitempty"`
	Language        Language        `json:"language,omitempty"`
	DisabledTools   []string        `json:"disabledTools,omitempty"`

	ToolSettings map[string]json.RawMessage `json:"toolSettings,omitempty"`
}

func DefaultPreferences() Preferences {
	return Preferences{
		Theme:           ThemeSystem,
		LightTheme:      LightThemeStandard,
		DarkTheme:       DarkThemeStandard,
		FontSize:        DefaultFontSize,
		UpdateFrequency: UpdateFrequencyDaily,
		Language:        LanguageSystem,
	}
}

func (l Language) valid() bool {
	return l == LanguageSystem || l == LanguageChinese || l == LanguageEnglish
}

func (t Theme) valid() bool {
	return t == ThemeSystem || t == ThemeLight || t == ThemeDark
}

func (t LightTheme) valid() bool {
	return t == LightThemeStandard || t == LightThemeBeige
}

func (t DarkTheme) valid() bool {
	return t == DarkThemeStandard
}

func (c AccentColor) valid() bool {
	if c == "" {
		return true
	}
	if len(c) != 7 || c[0] != '#' {
		return false
	}
	for i := 1; i < len(c); i++ {
		d := c[i]
		if !('0' <= d && d <= '9' || 'A' <= d && d <= 'F' || 'a' <= d && d <= 'f') {
			return false
		}
	}
	return true
}

func validFontFamily(font string) bool {
	return !strings.ContainsAny(font, "\r\n\t")
}

func validFontSize(size int) bool {
	return size >= MinFontSize && size <= MaxFontSize
}

func (f UpdateFrequency) valid() bool {
	return f == UpdateFrequencyDaily || f == UpdateFrequencyWeekly || f == UpdateFrequencyMonthly
}

// Duration returns the background check interval for the frequency.
func (f UpdateFrequency) Duration() time.Duration {
	switch f {
	case UpdateFrequencyWeekly:
		return 7 * 24 * time.Hour
	case UpdateFrequencyMonthly:
		return 30 * 24 * time.Hour
	default:
		return 24 * time.Hour
	}
}

func normalizePreferences(p Preferences) (Preferences, error) {
	if p.Theme == "" {
		p.Theme = ThemeSystem
	}
	if p.Theme == legacyThemeBeige {
		p.Theme = ThemeLight
		if p.LightTheme == "" {
			p.LightTheme = LightThemeBeige
		}
	}
	if !p.Theme.valid() {
		return DefaultPreferences(), fmt.Errorf("unknown theme %q", p.Theme)
	}
	if p.LightTheme == "" {
		p.LightTheme = LightThemeStandard
	}
	if !p.LightTheme.valid() {
		return DefaultPreferences(), fmt.Errorf("unknown light theme %q", p.LightTheme)
	}
	if p.DarkTheme == "" {
		p.DarkTheme = DarkThemeStandard
	}
	if !p.DarkTheme.valid() {
		return DefaultPreferences(), fmt.Errorf("unknown dark theme %q", p.DarkTheme)
	}
	if !p.Accent.valid() {
		return DefaultPreferences(), fmt.Errorf("unknown accent color %q", p.Accent)
	}
	p.Accent = AccentColor(strings.ToUpper(string(p.Accent)))
	p.Font = strings.TrimSpace(p.Font)
	if !validFontFamily(p.Font) {
		return DefaultPreferences(), fmt.Errorf("invalid font %q", p.Font)
	}
	if p.FontSize == 0 {
		p.FontSize = DefaultFontSize
	}
	if !validFontSize(p.FontSize) {
		return DefaultPreferences(), fmt.Errorf("unknown font size %d", p.FontSize)
	}
	if p.UpdateFrequency == "" {
		p.UpdateFrequency = UpdateFrequencyDaily
	}
	if !p.UpdateFrequency.valid() {
		return DefaultPreferences(), fmt.Errorf("unknown update frequency %q", p.UpdateFrequency)
	}
	if p.Language == "" {
		p.Language = LanguageSystem
	}
	if !p.Language.valid() {
		return DefaultPreferences(), fmt.Errorf("unknown language %q", p.Language)
	}
	for id, raw := range p.ToolSettings {
		if id == "" || !validToolSettings(raw) {
			return DefaultPreferences(), fmt.Errorf("unknown tool settings for %q", id)
		}
	}
	normalizedTools, err := normalizeToolIDs(p.DisabledTools)
	if err != nil {
		return DefaultPreferences(), err
	}
	p.DisabledTools = normalizedTools
	return p, nil
}

func normalizeToolIDs(ids []string) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	seen := make(map[string]bool, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if !validToolID(id) {
			return nil, fmt.Errorf("invalid tool id %q", id)
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	sort.Strings(out)
	return out, nil
}

func validToolID(id string) bool {
	if id == "" {
		return false
	}
	for i, r := range id {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' && i > 0 {
			continue
		}
		return false
	}
	return true
}

func validToolSettings(raw json.RawMessage) bool {
	if !json.Valid(raw) {
		return false
	}
	for _, b := range raw {
		switch b {
		case ' ', '\t', '\r', '\n':
			continue
		case '{':
			return true
		default:
			return false
		}
	}
	return false
}
