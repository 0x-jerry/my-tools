package shell

import (
	"github.com/egoist/mygo"

	"my-tools/internal/components"
	"my-tools/internal/settings"
)

// ApplyTheme maps saved preferences to MyGo's app-wide appearance and palettes.
func ApplyTheme(prefs settings.Preferences) {
	components.SelectThemes(lightThemeID(prefs.LightTheme), darkThemeID(prefs.DarkTheme))
	components.SelectAccent(string(prefs.Accent))
	components.SelectFont(prefs.Font)
	components.SelectFontSize(float32(prefs.FontSize))
	mygo.Theme.SetSource(themeSource(prefs.Theme))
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

func lightThemeID(theme settings.LightTheme) string {
	if theme == settings.LightThemeBeige {
		return components.ThemeIDBeige
	}
	return components.ThemeIDLight
}

func darkThemeID(_ settings.DarkTheme) string {
	return components.ThemeIDDark
}
