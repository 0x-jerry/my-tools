package theme

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const IDDark = "dark"

var darkDefinition = ThemeDef{
	ID: IDDark,
	Theme: func() *ui.Theme {
		return &ui.Theme{
			Dark:               true,
			DisableAutoDimming: false,
			DisabledOpacity:    0.5,
			Background:         style.Hex("#1B1E24"),
			Surface:            style.Hex("#242830"),
			SurfaceHover:       style.Hex("#2C323C"),
			SurfacePressed:     style.Hex("#343B48"),
			Border:             style.Hex("#363D49"),
			Text:               style.Hex("#F2F5F9"),
			TextMuted:          style.Hex("#A2ADBD"),
			Accent:             style.Hex("#4ADE80"),
			AccentHover:        style.Hex("#6EE79A"),
			AccentPressed:      style.Hex("#38C76B"),
			AccentText:         style.Hex("#06170F"),
			InactiveAccent:     style.Hex("#71717A"),
			Danger:             style.Hex("#F87171"),
			Warning:            style.Hex("#FBBF24"),
			Success:            style.Hex("#4ADE80"),
			Selection:          style.Hex("#4ADE80").Alpha(0.26),
			Focus:              style.Hex("#4ADE80"),
			FocusRingWidth:     2,
			FocusRingOffset:    1,
			Scrollbar:          style.Hex("#5C6676"),
			ScrollbarWidth:     0,
			ScrollbarStyle:     ui.ScrollbarStyle{},
			BorderStrong:       style.Hex("#4B5668"),
			Inverse:            style.Color{},
			InverseText:        style.Color{},
			Radius:             4,
			FontSize:           14,
			Font:               "",
			Spacing:            4,
			TooltipDelay:       0,
			TooltipWarm:        0,
		}
	},
}
