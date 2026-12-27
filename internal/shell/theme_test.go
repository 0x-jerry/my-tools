package shell

import (
	"testing"

	"github.com/egoist/mygo"

	"my-tools/internal/settings"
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
