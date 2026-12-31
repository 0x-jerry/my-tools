package theme

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	SidebarWidth    = float32(248)
	TitleBarHeight  = float32(40)
	ControlHeight   = float32(30)
	DefaultFontSize = float32(14)
)

// ThemeDef is one selectable app theme.
type ThemeDef struct {
	ID    string
	Theme func() *ui.Theme
}

var registry = []ThemeDef{lightDefinition, beigeDefinition, darkDefinition}

// All returns the selectable themes in display order.
func All() []ThemeDef {
	return append([]ThemeDef(nil), registry...)
}

// ByID returns the theme with id.
func ByID(id string) (ThemeDef, bool) {
	for _, t := range registry {
		if t.ID == id {
			return t, true
		}
	}
	return ThemeDef{}, false
}

func mustByID(id string) ThemeDef {
	t, ok := ByID(id)
	if !ok {
		panic("theme: unknown id " + id)
	}
	return t
}

func LightTheme() *ui.Theme { return mustByID(IDLight).Theme() }

func DarkTheme() *ui.Theme { return mustByID(IDDark).Theme() }

func BeigeTheme() *ui.Theme { return mustByID(IDBeige).Theme() }

// Selection is the light and dark theme installed in the appearance pair.
type Selection struct {
	Light string
	Dark  string
}

var selected = ui.NewSignal(Selection{Light: IDLight, Dark: IDDark})

var selectedAccent = ui.NewSignal(style.Color{})

var selectedFont = ui.NewSignal("")

var selectedFontSize = ui.NewSignal(DefaultFontSize)

// SelectFont chooses the text font family; empty uses the system font.
func SelectFont(family string) {
	selectedFont.Set(strings.TrimSpace(family))
}

// SelectFontSize chooses the base text size in pixels.
func SelectFontSize(size float32) {
	if size <= 0 {
		size = DefaultFontSize
	}
	selectedFontSize.Set(size)
}

// TextSize scales a base text size with the selected font size, reactively.
func TextSize(base float32) func() float32 {
	return func() float32 {
		return base * selectedFontSize.Get() / DefaultFontSize
	}
}

// SelectAccentHex selects an optional #RRGGBB accent color; empty follows the desktop.
func SelectAccentHex(hex string) {
	accent := style.Color{}
	if hex != "" {
		if parsed, err := style.ParseHex(hex); err == nil {
			accent = style.RGB(parsed.R, parsed.G, parsed.B)
		}
	}
	selectedAccent.Set(accent)
}

// SelectedAccent returns the custom accent color, or the zero color when unset.
func SelectedAccent() style.Color {
	return selectedAccent.Get()
}

// Select chooses which themes are installed in the window's appearance pair.
func Select(lightID, darkID string) {
	if def, ok := ByID(lightID); !ok || def.Theme().Dark {
		lightID = IDLight
	}
	if def, ok := ByID(darkID); !ok || !def.Theme().Dark {
		darkID = IDDark
	}
	selected.Set(Selection{Light: lightID, Dark: darkID})
}

// Install sets the app's light/dark theme pair and follows system
// preferences such as high contrast, accent color and text scale.
func Install(c *ui.Context) {
	if c == nil {
		return
	}
	installTheme(c)
}

// T returns the current window theme once. Colors stay reactive through
// style.Palette; the metrics read here (radius, spacing, font size) are the
// same for the light and dark pair and intentionally stay as built.
func T() *ui.Theme {
	return ui.Untrack(func() *ui.Theme { return ui.Current().Theme() })
}

func SidebarSlider() style.Color { return style.Palette.SurfacePressed }

func SidebarActive() style.Color { return style.Palette.Border }

func SidebarIndicator() style.Color { return style.Palette.Accent }

func SurfaceSubtle() style.Color { return style.Palette.Background }

// CardSurface is a card background lighter than the control fill.
func CardSurface() func() style.Color {
	return func() style.Color {
		return cardSurface(ui.Current().Theme())
	}
}

func cardSurface(t *ui.Theme) style.Color {
	base := t.Resolve(style.Palette.Surface)
	if t.Dark {
		return base.Mix(t.Resolve(style.Palette.Background), 0.5)
	}
	return base.Mix(t.Resolve(style.Palette.Background), 0.3)
}

// SurfaceTint is a control fill slightly darker than the page background.
func SurfaceTint() func() style.Color {
	return func() style.Color {
		base := ui.Current().Theme().Resolve(style.Palette.Background)
		return base.Mix(style.RGB(0, 0, 0), 0.05)
	}
}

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
