package badge

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"my-tools/internal/components/theme"
)

// BadgeTone chooses the semantic color of a badge.
type BadgeTone int

const (
	BadgeNeutral BadgeTone = iota
	BadgeAccent
	BadgeSuccess
	BadgeWarning
	BadgeDanger
)

func badgeColors(tone BadgeTone) (fg, bg, border style.Color) {
	switch tone {
	case BadgeAccent:
		return style.Palette.Accent, theme.AccentSoft(), theme.AccentBorder()
	case BadgeSuccess:
		return style.Palette.Success, style.Palette.Success.Alpha(0.09), style.Palette.Success.Alpha(0.18)
	case BadgeWarning:
		return style.Palette.Warning, style.Palette.Warning.Alpha(0.10), style.Palette.Warning.Alpha(0.20)
	case BadgeDanger:
		return style.Palette.Danger, style.Palette.Danger.Alpha(0.09), style.Palette.Danger.Alpha(0.20)
	default:
		return style.Palette.TextMuted, theme.SurfaceSubtle(), theme.BorderSoft()
	}
}

// Badge renders a compact semantic label.
func Badge[V ui.StringValue](v V, tone ...BadgeTone) ui.Element {
	choice := BadgeNeutral
	if len(tone) > 0 {
		choice = tone[0]
	}
	fg, bg, border := badgeColors(choice)
	return ui.Text(v).Style(style.Of(
		style.FontSize(10.5),
		style.FontWeight(style.Semibold),
		style.LineHeight(1),
		style.TextColor(fg),
		style.Background(bg),
		style.BorderWidth(1),
		style.BorderColor(border),
		style.Radius(999),
		style.AlignSelf(style.Start),
		style.PaddingX(7),
		style.PaddingY(4),
		style.NoWrap(true),
	))
}
