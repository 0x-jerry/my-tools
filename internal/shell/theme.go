package shell

import (
	"github.com/egoist/mygo"

	"my-tools/internal/settings"
)

// ApplyTheme maps the saved preference to MyGo's app-wide appearance.
func ApplyTheme(theme settings.Theme) {
	mygo.Theme.SetSource(themeSource(theme))
}

func themeSource(theme settings.Theme) mygo.ThemeSource {
	switch theme {
	case settings.ThemeLight:
		return mygo.ThemeLight
	case settings.ThemeDark:
		return mygo.ThemeDark
	default:
		return mygo.ThemeSystem
	}
}
