package shell

import (
	"testing"

	"github.com/egoist/mygo"

	"my-tools/internal/components"
	"my-tools/internal/settings"
)

func TestThemeSource(t *testing.T) {
	cases := map[settings.Theme]mygo.ThemeSource{
		settings.ThemeSystem: mygo.ThemeSystem,
		settings.ThemeLight:  mygo.ThemeLight,
		settings.ThemeBeige:  mygo.ThemeLight,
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

func TestThemeID(t *testing.T) {
	cases := map[settings.Theme]string{
		settings.ThemeSystem: components.ThemeIDLight,
		settings.ThemeLight:  components.ThemeIDLight,
		settings.ThemeBeige:  components.ThemeIDBeige,
		settings.ThemeDark:   components.ThemeIDDark,
	}
	for input, want := range cases {
		if got := themeID(input); got != want {
			t.Fatalf("themeID(%q) = %q, want %q", input, got, want)
		}
	}
	if got := themeID(settings.Theme("")); got != components.ThemeIDLight {
		t.Fatalf("empty theme id = %q", got)
	}
}
