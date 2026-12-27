package theme

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	Radius         = float32(4)
	Spacing        = float32(4)
	FontSize       = float32(13)
	SidebarWidth   = float32(248)
	TitleBarHeight = float32(40)
)

// LightTheme is the application's light palette.
func LightTheme() *ui.Theme {
	t := ui.LightTheme()
	t.Background = style.Hex("#F4F6FB")
	t.Surface = style.Hex("#FFFFFF")
	t.SurfaceHover = style.Hex("#F1F5FC")
	t.SurfacePressed = style.Hex("#E7EEF9")
	t.Border = style.Hex("#DFE5EF")
	t.BorderStrong = style.Hex("#C4CFDF")
	t.Text = style.Hex("#1D2430")
	t.TextMuted = style.Hex("#697386")
	t.Danger = style.Hex("#DC2626")
	t.Warning = style.Hex("#D97706")
	t.Success = style.Hex("#15803D")
	t.Scrollbar = style.Hex("#B8C0CE")
	t.Selection = style.Hex("#15803D").Alpha(0.24)
	t.Focus = style.Hex("#15803D")
	out := t.WithAccent(style.Hex("#15803D"))
	out.AccentHover = style.Hex("#166534")
	out.AccentPressed = style.Hex("#14532D")
	out.AccentText = style.Hex("#FFFFFF")
	out.Radius = Radius
	out.Spacing = Spacing
	out.FontSize = FontSize
	out.DisabledOpacity = 0.5
	out.FocusRingWidth = 2
	out.FocusRingOffset = 1
	return out
}

// DarkTheme is the application's dark palette.
func DarkTheme() *ui.Theme {
	t := ui.DarkTheme()
	t.Background = style.Hex("#1B1E24")
	t.Surface = style.Hex("#242830")
	t.SurfaceHover = style.Hex("#2C323C")
	t.SurfacePressed = style.Hex("#343B48")
	t.Border = style.Hex("#363D49")
	t.BorderStrong = style.Hex("#4B5668")
	t.Text = style.Hex("#F2F5F9")
	t.TextMuted = style.Hex("#A2ADBD")
	t.Danger = style.Hex("#F87171")
	t.Warning = style.Hex("#FBBF24")
	t.Success = style.Hex("#4ADE80")
	t.Scrollbar = style.Hex("#5C6676")
	t.Selection = style.Hex("#4ADE80").Alpha(0.26)
	t.Focus = style.Hex("#4ADE80")
	out := t.WithAccent(style.Hex("#4ADE80"))
	out.AccentHover = style.Hex("#6EE79A")
	out.AccentPressed = style.Hex("#38C76B")
	out.AccentText = style.Hex("#06170F")
	out.Radius = Radius
	out.Spacing = Spacing
	out.FontSize = FontSize
	out.DisabledOpacity = 0.5
	out.FocusRingWidth = 2
	out.FocusRingOffset = 1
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

// T returns the current window theme once. Colors stay reactive through
// style.Palette; the metrics read here (radius, spacing, font size) are the
// same for the light and dark pair and intentionally stay as built.
func T() *ui.Theme {
	return ui.Untrack(func() *ui.Theme { return ui.Current().Theme() })
}

var (
	sidebarSlider    = style.LightDark(style.Hex("#E6EAEF"), style.Palette.SurfaceHover)
	sidebarActive    = style.LightDark(style.Hex("#E1E6EA"), style.Palette.Surface)
	sidebarIndicator = style.LightDark(style.Hex("#0067C0"), style.Hex("#4CC2FF"))
)

func SidebarSlider() style.Color { return sidebarSlider }

func SidebarActive() style.Color { return sidebarActive }

func SidebarIndicator() style.Color { return sidebarIndicator }

func SurfaceSubtle() style.Color { return style.Palette.Background }

func BorderSoft() style.Color { return style.Palette.Border.Alpha(0.65) }

func TextSubtle() style.Color { return style.Palette.TextMuted.Alpha(0.72) }

func AccentSoft() style.Color { return style.Palette.Accent.Alpha(0.09) }

func AccentBorder() style.Color { return style.Palette.Accent.Alpha(0.28) }

func CardShadow() style.Attr {
	return style.Shadow(
		style.BoxShadow{Y: 1, Blur: 2, Color: style.RGBA(15, 23, 42, 0.04)},
	)
}

func PopupShadow() style.Attr {
	return style.Shadow(
		style.BoxShadow{Y: 1, Blur: 2, Color: style.RGBA(15, 23, 42, 0.07)},
		style.BoxShadow{Y: 4, Blur: 12, Color: style.RGBA(15, 23, 42, 0.16)},
	)
}
