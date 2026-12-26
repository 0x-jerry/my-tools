package components

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextVariant chooses the semantic role of a text label.
type TextVariant int

const (
	TextBody TextVariant = iota
	TextTitle
	TextHeading
	TextMuted
	TextCaption
	TextError
)

func textStyle(t *ui.Theme, variant TextVariant) style.Attr {
	switch variant {
	case TextTitle:
		return style.Of(
			style.FontSize(t.Rem(1.6)),
			style.FontWeight(style.Bold),
			style.TextColor(style.Palette.Text),
		)
	case TextHeading:
		return style.Of(
			style.FontSize(t.Rem(1.2)),
			style.FontWeight(style.Bold),
			style.TextColor(style.Palette.Text),
		)
	case TextMuted:
		return style.Of(
			style.FontSize(t.Rem(0.95)),
			style.TextColor(style.Palette.TextMuted),
		)
	case TextCaption:
		return style.Of(
			style.FontSize(t.Rem(0.82)),
			style.TextColor(style.Palette.TextMuted),
		)
	case TextError:
		return style.Of(
			style.FontSize(t.Rem(0.9)),
			style.TextColor(style.Palette.Danger),
		)
	default:
		return style.Of(
			style.FontSize(t.Rem(1)),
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
