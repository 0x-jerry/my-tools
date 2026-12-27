package shell

import (
	"github.com/egoist/mygo"

	"my-tools/internal/components"
	"my-tools/internal/settings"
)

// ApplyTheme maps the saved preference to MyGo's app-wide appearance.
func ApplyTheme(theme settings.Theme) {
	if theme == settings.ThemeSystem {
		mygo.Theme.SetSource(mygo.ThemeSystem)
		components.SelectTheme(components.ThemeIDLight)
		return
	}
	id := themeID(theme)
	source := themeSource(theme)
	if source == mygo.ThemeLight {
		components.SelectTheme(id)
		mygo.Theme.SetSource(source)
		return
	}
	mygo.Theme.SetSource(source)
	components.SelectTheme(id)
}

func themeSource(theme settings.Theme) mygo.ThemeSource {
	if theme == settings.ThemeSystem {
		return mygo.ThemeSystem
	}
	def, ok := components.ThemeByID(string(theme))
	if !ok {
		return mygo.ThemeSystem
	}
	if def.Theme().Dark {
		return mygo.ThemeDark
	}
	return mygo.ThemeLight
}

func themeID(theme settings.Theme) string {
	if theme == settings.ThemeSystem {
		return components.ThemeIDLight
	}
	if _, ok := components.ThemeByID(string(theme)); ok {
		return string(theme)
	}
	return components.ThemeIDLight
}
