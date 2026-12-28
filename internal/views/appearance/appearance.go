package appearance

import (
	"github.com/egoist/mygo"

	"my-tools/internal/components"
	"my-tools/internal/controller/settings"
)

// ApplyTheme maps saved preferences to MyGo's app-wide appearance and palettes.
func ApplyTheme(prefs settings.Preferences) {
	components.SelectThemes(lightThemeID(prefs.LightTheme), darkThemeID(prefs.DarkTheme))
	components.SelectAccent(string(prefs.Accent))
	components.SelectFont(prefs.Font)
	components.SelectFontSize(float32(prefs.FontSize))
	mygo.Theme.SetSource(themeSource(prefs.Theme))
}

// ApplyLanguage applies the saved language preference to the app and UI.
func ApplyLanguage(prefs settings.Preferences) {
	tag := localeTag(prefs.Language)
	components.SelectLanguage(tag)
	if !mygo.App.IsReady() || mygo.App.ChosenLocale() == tag {
		return
	}
	mygo.App.SetLocale(tag)
}

func localeTag(language settings.Language) string {
	if language == "" || language == settings.LanguageSystem {
		return ""
	}
	return string(language)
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
