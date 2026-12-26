package components

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextVariant chooses the semantic role of a text label.
type TextVariant int

const (
	TextBody TextVariant = iota
	TextStrong
	TextTitle
	TextHeading
	TextMuted
	TextCaption
	TextOverline
	TextError
)

func textStyle(t *ui.Theme, variant TextVariant) style.Attr {
	switch variant {
	case TextTitle:
		return style.Of(
			style.FontSize(t.Rem(1.7)),
			style.FontWeight(style.Bold),
			style.LineHeight(1.2),
			style.TextColor(style.Palette.Text),
		)
	case TextHeading:
		return style.Of(
			style.FontSize(t.Rem(1.2)),
			style.FontWeight(style.Semibold),
			style.LineHeight(1.25),
			style.TextColor(style.Palette.Text),
		)
	case TextStrong:
		return style.Of(
			style.FontSize(t.Rem(1)),
			style.FontWeight(style.Semibold),
			style.LineHeight(1.35),
			style.TextColor(style.Palette.Text),
		)
	case TextMuted:
		return style.Of(
			style.FontSize(t.Rem(0.95)),
			style.LineHeight(1.5),
			style.TextColor(style.Palette.TextMuted),
		)
	case TextCaption:
		return style.Of(
			style.FontSize(t.Rem(0.82)),
			style.LineHeight(1.4),
			style.TextColor(style.Palette.TextMuted),
		)
	case TextOverline:
		return style.Of(
			style.FontSize(t.Rem(0.72)),
			style.FontWeight(style.Semibold),
			style.LetterSpacing(0.6),
			style.TextColor(style.Palette.TextMuted),
		)
	case TextError:
		return style.Of(
			style.FontSize(t.Rem(0.9)),
			style.LineHeight(1.4),
			style.TextColor(style.Palette.Danger),
		)
	default:
		return style.Of(
			style.FontSize(t.Rem(1)),
			style.LineHeight(1.45),
			style.TextColor(style.Palette.Text),
		)
	}
}

// Text shows a title, body, muted, caption or error message.
func Text[V ui.StringValue](v V, variant ...TextVariant) ui.Element {
	t := theme()
	variantChoice := TextBody
	if len(variant) > 0 {
		variantChoice = variant[0]
	}
	return ui.Text(v).Style(textStyle(t, variantChoice))
}

// Quote renders an example or quoted line with a subtle accent rail.
func Quote[V ui.StringValue](v V) ui.Element {
	t := theme()
	return ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.Background(style.Palette.Surface),
		style.BorderWidth(0, 0, 0, 3),
		style.BorderColor(style.Palette.Accent.Alpha(0.55)),
		style.Radius(t.Radius-4),
		style.PaddingY(t.Space(2)),
		style.PaddingX(t.Space(3)),
	)).Children(func() {
		ui.Text(v).Style(style.Of(
			style.FontSize(t.Rem(0.92)),
			style.LineHeight(1.5),
			style.TextColor(style.Palette.Text),
		))
	})
}
