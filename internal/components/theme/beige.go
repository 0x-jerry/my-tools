package theme

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const IDBeige = "beige"

var beigeDefinition = ThemeDef{
	ID: IDBeige,
	Theme: func() *ui.Theme {
		return &ui.Theme{
			Dark:               false,
			DisableAutoDimming: false,
			DisabledOpacity:    0.5,
			Background:         style.Hex("#F4EDE1"),
			Surface:            style.Hex("#FFFBF4"),
			SurfaceHover:       style.Hex("#F8F1E7"),
			SurfacePressed:     style.Hex("#EDE3D4"),
			Border:             style.Hex("#E2D6C3"),
			Text:               style.Hex("#2C241B"),
			TextMuted:          style.Hex("#736656"),
			Accent:             style.Hex("#9A5B2E"),
			AccentHover:        style.Hex("#844A22"),
			AccentPressed:      style.Hex("#6E3C1B"),
			AccentText:         style.Hex("#FFFFFF"),
			InactiveAccent:     style.Hex("#71717A"),
			Danger:             style.Hex("#C0392B"),
			Warning:            style.Hex("#B45309"),
			Success:            style.Hex("#4D7C0F"),
			Selection:          style.Hex("#9A5B2E").Alpha(0.24),
			Focus:              style.Hex("#9A5B2E"),
			FocusRingWidth:     2,
			FocusRingOffset:    1,
			Scrollbar:          style.Hex("#C6B49B"),
			ScrollbarWidth:     0,
			ScrollbarStyle:     ui.ScrollbarStyle{},
			BorderStrong:       style.Hex("#C9B89F"),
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
