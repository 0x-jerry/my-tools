package components

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	themeRadius   = float32(10)
	themeSpacing  = float32(4)
	themeFontSize = float32(14)
)

// LightTheme is the application's light palette.
func LightTheme() *ui.Theme {
	t := ui.LightTheme()
	t.Background = style.Hex("#F4F6FB")
	t.Surface = style.Hex("#FFFFFF")
	t.SurfaceHover = style.Hex("#F1F5FB")
	t.SurfacePressed = style.Hex("#E7EDF7")
	t.Border = style.Hex("#DDE4EF")
	t.BorderStrong = style.Hex("#A7B4C8")
	t.Text = style.Hex("#0F172A")
	t.TextMuted = style.Hex("#64748B")
	t.Danger = style.Hex("#DC2626")
	t.Warning = style.Hex("#D97706")
	t.Success = style.Hex("#16A34A")
	t.Scrollbar = style.Hex("#A7B4C8")
	out := t.WithAccent(style.Hex("#2563EB"))
	out.Radius = themeRadius
	out.Spacing = themeSpacing
	out.FontSize = themeFontSize
	out.DisabledOpacity = 0.5
	out.FocusRingWidth = 2
	out.FocusRingOffset = 2
	return out
}

// DarkTheme is the application's dark palette.
func DarkTheme() *ui.Theme {
	t := ui.DarkTheme()
	t.Background = style.Hex("#0A1220")
	t.Surface = style.Hex("#111D31")
	t.SurfaceHover = style.Hex("#192A44")
	t.SurfacePressed = style.Hex("#223654")
	t.Border = style.Hex("#263A56")
	t.BorderStrong = style.Hex("#4D6787")
	t.Text = style.Hex("#F1F5F9")
	t.TextMuted = style.Hex("#93A6C0")
	t.Danger = style.Hex("#F87171")
	t.Warning = style.Hex("#FBBF24")
	t.Success = style.Hex("#4ADE80")
	t.Scrollbar = style.Hex("#5B7598")
	out := t.WithAccent(style.Hex("#60A5FA"))
	out.AccentText = style.Hex("#081426")
	out.Radius = themeRadius
	out.Spacing = themeSpacing
	out.FontSize = themeFontSize
	out.DisabledOpacity = 0.5
	out.FocusRingWidth = 2
	out.FocusRingOffset = 2
	return out
}

// Install sets the app's light/dark theme pair and follows system
// preferences such as high contrast, accent color and text scale.
func Install(c *ui.Context) {
	if c == nil {
		return
	}
	ui.Effect(func() {
		p := c.Preferences()
		c.SetThemes(LightTheme().WithPreferences(p), DarkTheme().WithPreferences(p))
	})
}

// theme returns the current window theme once. Colors stay reactive through
// style.Palette; the metrics read here (radius, spacing, font size) are the
// same for the light and dark pair and intentionally stay as built.
func theme() *ui.Theme {
	return ui.Untrack(func() *ui.Theme { return ui.Current().Theme() })
}
