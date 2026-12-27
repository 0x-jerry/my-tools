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
	ThemeBeige  Theme = "beige"
	ThemeDark   Theme = "dark"
)

var ErrInvalidTheme = errors.New("settings: invalid theme")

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
	UpdateFrequency UpdateFrequency `json:"updateFrequency,omitempty"`
}

func DefaultPreferences() Preferences {
	return Preferences{
		Theme:           ThemeSystem,
		UpdateFrequency: UpdateFrequencyDaily,
	}
}

func (t Theme) valid() bool {
	return t == ThemeSystem || t == ThemeLight || t == ThemeBeige || t == ThemeDark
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
	if !p.Theme.valid() {
		return DefaultPreferences(), fmt.Errorf("unknown theme %q", p.Theme)
	}
	if p.UpdateFrequency == "" {
		p.UpdateFrequency = UpdateFrequencyDaily
	}
	if !p.UpdateFrequency.valid() {
		return DefaultPreferences(), fmt.Errorf("unknown update frequency %q", p.UpdateFrequency)
	}
	return p, nil
}
