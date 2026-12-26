package text

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"my-tools/internal/components/theme"
)

// TextVariant chooses the semantic role of a text label.
type TextVariant int

const (
	TextBody TextVariant = iota
	TextStrong
	TextTitle
	TextDisplay
	TextHeading
	TextMuted
	TextCaption
	TextOverline
	TextError
)

func Style(t *ui.Theme, variant TextVariant) style.Attr {
	switch variant {
	case TextDisplay:
		return style.Of(
			style.FontSize(25),
			style.FontWeight(style.Bold),
			style.LineHeight(1),
			style.TextColor(style.Palette.Text),
		)
	case TextTitle:
		return style.Of(
			style.FontSize(20),
			style.FontWeight(style.Semibold),
			style.LineHeight(1.3),
			style.TextColor(style.Palette.Text),
		)
	case TextHeading:
		return style.Of(
			style.FontSize(15),
			style.FontWeight(style.Semibold),
			style.LineHeight(1.35),
			style.TextColor(style.Palette.Text),
		)
	case TextStrong:
		return style.Of(
			style.FontSize(12.5),
			style.FontWeight(style.Semibold),
			style.LineHeight(1.35),
			style.TextColor(style.Palette.Text),
		)
	case TextMuted:
		return style.Of(
			style.FontSize(12),
			style.LineHeight(1.55),
			style.TextColor(style.Palette.TextMuted),
		)
	case TextCaption:
		return style.Of(
			style.FontSize(11.5),
			style.LineHeight(1.45),
			style.TextColor(style.Palette.TextMuted),
		)
	case TextOverline:
		return style.Of(
			style.FontSize(10.5),
			style.FontWeight(style.Semibold),
			style.LetterSpacing(0.8),
			style.LineHeight(1.3),
			style.TextColor(theme.TextSubtle()),
		)
	case TextError:
		return style.Of(
			style.FontSize(11.5),
			style.LineHeight(1.45),
			style.TextColor(style.Palette.Danger),
		)
	default:
		return style.Of(
			style.FontSize(13),
			style.LineHeight(1.5),
			style.TextColor(style.Palette.Text),
		)
	}
}

// Text shows a title, body, muted, caption or error message.
func Text[V ui.StringValue](v V, variant ...TextVariant) ui.Element {
	t := theme.T()
	variantChoice := TextBody
	if len(variant) > 0 {
		variantChoice = variant[0]
	}
	return ui.Text(v).Style(Style(t, variantChoice))
}

// Quote renders an example or quoted line with a subtle accent rail.
func Quote[V ui.StringValue](v V) ui.Element {
	t := theme.T()
	return ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.Background(theme.SurfaceSubtle()),
		style.BorderWidth(0, 0, 0, 3),
		style.BorderColor(style.Palette.Accent.Alpha(0.7)),
		style.Radius(t.Radius-1),
		style.Padding(8, 10, 8, 12),
	)).Children(func() {
		ui.Text(v).Style(style.Of(
			style.FontSize(11.5),
			style.LineHeight(1.5),
			style.TextColor(style.Palette.Text),
		))
	})
}
