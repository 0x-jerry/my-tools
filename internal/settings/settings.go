package settings

import (
	"errors"
	"fmt"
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

var (
	ErrInvalidTheme      = errors.New("settings: invalid theme")
	ErrInvalidLightTheme = errors.New("settings: invalid light theme")
	ErrInvalidDarkTheme  = errors.New("settings: invalid dark theme")
)

// UpdateFrequency selects how often the app checks for updates in the background.
type UpdateFrequency string

const (
	UpdateFrequencyDaily   UpdateFrequency = "daily"
	UpdateFrequencyWeekly  UpdateFrequency = "weekly"
	UpdateFrequencyMonthly UpdateFrequency = "monthly"
)

var ErrInvalidUpdateFrequency = errors.New("settings: invalid update frequency")

// Preferences are the settings saved between launches.
type Preferences struct {
	Theme           Theme           `json:"theme"`
	LightTheme      LightTheme      `json:"lightTheme,omitempty"`
	DarkTheme       DarkTheme       `json:"darkTheme,omitempty"`
	UpdateFrequency UpdateFrequency `json:"updateFrequency,omitempty"`
}

func DefaultPreferences() Preferences {
	return Preferences{
		Theme:           ThemeSystem,
		LightTheme:      LightThemeStandard,
		DarkTheme:       DarkThemeStandard,
		UpdateFrequency: UpdateFrequencyDaily,
	}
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
	if p.UpdateFrequency == "" {
		p.UpdateFrequency = UpdateFrequencyDaily
	}
	if !p.UpdateFrequency.valid() {
		return DefaultPreferences(), fmt.Errorf("unknown update frequency %q", p.UpdateFrequency)
	}
	return p, nil
}
