package components

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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

func badgeColor(tone BadgeTone) style.Color {
	switch tone {
	case BadgeAccent:
		return style.Palette.Accent
	case BadgeSuccess:
		return style.Palette.Success
	case BadgeWarning:
		return style.Palette.Warning
	case BadgeDanger:
		return style.Palette.Danger
	default:
		return style.Palette.TextMuted
	}
}

// Badge renders a compact semantic label.
func Badge[V ui.StringValue](v V, tone ...BadgeTone) ui.Element {
	t := theme()
	choice := BadgeNeutral
	if len(tone) > 0 {
		choice = tone[0]
	}
	c := badgeColor(choice)
	return ui.Text(v).Style(style.Of(
		style.FontSize(t.Rem(0.76)),
		style.FontWeight(style.Medium),
		style.LineHeight(1.2),
		style.TextColor(c),
		style.Background(c.Alpha(0.12)),
		style.BorderWidth(1),
		style.BorderColor(c.Alpha(0.18)),
		style.Radius(999),
		style.PaddingX(t.Space(2)),
		style.PaddingY(3),
		style.NoWrap(true),
	))
}
