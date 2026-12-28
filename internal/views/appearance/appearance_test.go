package appearance

import (
	"testing"

	"github.com/egoist/mygo"

	"my-tools/internal/components"
	"my-tools/internal/controller/settings"
)

func TestThemeSource(t *testing.T) {
	cases := map[settings.Theme]mygo.ThemeSource{
		settings.ThemeSystem: mygo.ThemeSystem,
		settings.ThemeLight:  mygo.ThemeLight,
		settings.ThemeDark:   mygo.ThemeDark,
	}
	for input, want := range cases {
		if got := themeSource(input); got != want {
			t.Fatalf("themeSource(%q) = %q, want %q", input, got, want)
		}
	}
	if got := themeSource(settings.Theme("")); got != mygo.ThemeSystem {
		t.Fatalf("empty theme source = %q", got)
	}
}

func TestThemePaletteIDs(t *testing.T) {
	lightCases := map[settings.LightTheme]string{
		settings.LightThemeStandard: components.ThemeIDLight,
		settings.LightThemeBeige:    components.ThemeIDBeige,
	}
	for input, want := range lightCases {
		if got := lightThemeID(input); got != want {
			t.Fatalf("lightThemeID(%q) = %q, want %q", input, got, want)
		}
	}
	if got := lightThemeID(settings.LightTheme("")); got != components.ThemeIDLight {
		t.Fatalf("empty light theme id = %q", got)
	}
	if got := darkThemeID(settings.DarkThemeStandard); got != components.ThemeIDDark {
		t.Fatalf("darkThemeID(standard) = %q", got)
	}
	if got := darkThemeID(settings.DarkTheme("")); got != components.ThemeIDDark {
		t.Fatalf("empty dark theme id = %q", got)
	}
}
