package settings

import (
	"errors"
	"fmt"
)

// Theme selects the app's light or dark appearance.
type Theme string

const (
	ThemeSystem Theme = "system"
	ThemeLight  Theme = "light"
	ThemeDark   Theme = "dark"
)

var ErrInvalidTheme = errors.New("settings: invalid theme")

// Preferences are the settings saved between launches.
type Preferences struct {
	Theme Theme `json:"theme"`
}

func DefaultPreferences() Preferences {
	return Preferences{Theme: ThemeSystem}
}

func (t Theme) valid() bool {
	return t == ThemeSystem || t == ThemeLight || t == ThemeDark
}

func normalizePreferences(p Preferences) (Preferences, error) {
	if p.Theme == "" {
		return DefaultPreferences(), nil
	}
	if !p.Theme.valid() {
		return DefaultPreferences(), fmt.Errorf("unknown theme %q", p.Theme)
	}
	return p, nil
}
