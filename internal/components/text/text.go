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
			style.FontSize(theme.TextSize(25)),
			style.LineHeight(1),
			style.TextColor(style.Palette.Text),
		)
	case TextTitle:
		return style.Of(
			style.FontSize(theme.TextSize(20)),
			style.LineHeight(1.3),
			style.TextColor(style.Palette.Text),
		)
	case TextHeading:
		return style.Of(
			style.FontSize(theme.TextSize(15)),
			style.LineHeight(1.35),
			style.TextColor(style.Palette.Text),
		)
	case TextStrong:
		return style.Of(
			style.FontSize(theme.TextSize(12.5)),
			style.LineHeight(1.35),
			style.TextColor(style.Palette.Text),
		)
	case TextMuted:
		return style.Of(
			style.FontSize(theme.TextSize(12)),
			style.LineHeight(1.55),
			style.TextColor(style.Palette.TextMuted),
		)
	case TextCaption:
		return style.Of(
			style.FontSize(theme.TextSize(11.5)),
			style.LineHeight(1.45),
			style.TextColor(style.Palette.TextMuted),
		)
	case TextOverline:
		return style.Of(
			style.FontSize(theme.TextSize(10.5)),
			style.LetterSpacing(0.8),
			style.LineHeight(1.3),
			style.TextColor(theme.TextSubtle()),
		)
	case TextError:
		return style.Of(
			style.FontSize(theme.TextSize(11.5)),
			style.LineHeight(1.45),
			style.TextColor(style.Palette.Danger),
		)
	default:
		return style.Of(
			style.FontSize(theme.TextSize(13)),
			style.LineHeight(1.5),
			style.TextColor(style.Palette.Text),
		)
	}
}

// Text shows a title, body, muted, caption or error message.
func Text[V ui.StringValue](v V, variant ...TextVariant) ui.Element {
	return textElement(v, 0, variant...)
}

// TextClamped shows text cut to maxLines with an ellipsis when it overflows.
func TextClamped[V ui.StringValue](v V, maxLines int, variant ...TextVariant) ui.Element {
	return textElement(v, maxLines, variant...)
}

func textElement[V ui.StringValue](v V, maxLines int, variant ...TextVariant) ui.Element {
	t := theme.T()
	variantChoice := TextBody
	if len(variant) > 0 {
		variantChoice = variant[0]
	}
	attrs := []style.Attr{Style(t, variantChoice)}
	if maxLines > 0 {
		attrs = append(attrs, style.MaxLines(maxLines))
	}
	return ui.Text(v).Style(style.Of(attrs...))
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
			style.FontSize(theme.TextSize(11.5)),
			style.LineHeight(1.5),
			style.TextColor(style.Palette.Text),
		))
	})
}
