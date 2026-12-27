package theme

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const IDLight = "light"

var lightDefinition = ThemeDef{
	ID: IDLight,
	Theme: func() *ui.Theme {
		return &ui.Theme{
			Dark:               false,
			DisableAutoDimming: false,
			DisabledOpacity:    0.5,
			Background:         style.Hex("#F4F6FB"),
			Surface:            style.Hex("#FFFFFF"),
			SurfaceHover:       style.Hex("#F1F5FC"),
			SurfacePressed:     style.Hex("#E7EEF9"),
			Border:             style.Hex("#DFE5EF"),
			Text:               style.Hex("#1D2430"),
			TextMuted:          style.Hex("#697386"),
			Accent:             style.Hex("#15803D"),
			AccentHover:        style.Hex("#166534"),
			AccentPressed:      style.Hex("#14532D"),
			AccentText:         style.Hex("#FFFFFF"),
			InactiveAccent:     style.Hex("#71717A"),
			Danger:             style.Hex("#DC2626"),
			Warning:            style.Hex("#D97706"),
			Success:            style.Hex("#15803D"),
			Selection:          style.Hex("#15803D").Alpha(0.24),
			Focus:              style.Hex("#15803D"),
			FocusRingWidth:     2,
			FocusRingOffset:    1,
			Scrollbar:          style.Hex("#B8C0CE"),
			ScrollbarWidth:     0,
			ScrollbarStyle:     ui.ScrollbarStyle{},
			BorderStrong:       style.Hex("#C4CFDF"),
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
