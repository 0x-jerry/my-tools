package components

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/badge"
	"my-tools/internal/components/text"
	"my-tools/internal/components/visual"
)

type TextVariant = text.TextVariant

const (
	TextBody     = text.TextBody
	TextStrong   = text.TextStrong
	TextTitle    = text.TextTitle
	TextDisplay  = text.TextDisplay
	TextHeading  = text.TextHeading
	TextMuted    = text.TextMuted
	TextCaption  = text.TextCaption
	TextOverline = text.TextOverline
	TextError    = text.TextError
)

func Text[V ui.StringValue](v V, variant ...TextVariant) ui.Element { return text.Text(v, variant...) }
func TextClamped[V ui.StringValue](v V, maxLines int, variant ...TextVariant) ui.Element {
	return text.TextClamped(v, maxLines, variant...)
}
func Quote[V ui.StringValue](v V) ui.Element { return text.Quote(v) }

type BadgeTone = badge.BadgeTone

const (
	BadgeNeutral = badge.BadgeNeutral
	BadgeAccent  = badge.BadgeAccent
	BadgeSuccess = badge.BadgeSuccess
	BadgeWarning = badge.BadgeWarning
	BadgeDanger  = badge.BadgeDanger
)

func Badge[V ui.StringValue](v V, tone ...BadgeTone) ui.Element { return badge.Badge(v, tone...) }
func GlyphBadge(label string, size float32) ui.Element          { return visual.GlyphBadge(label, size) }
func Glyph(label string, size float32) ui.Element               { return visual.Glyph(label, size) }
func Icon(icon *ui.SVG, size float32) ui.Element                { return visual.Icon(icon, size) }
func SubtleIcon(icon *ui.SVG, size float32) ui.Element          { return visual.SubtleIcon(icon, size) }
func IconBadge(icon *ui.SVG, size float32, attrs ...style.Attr) ui.Element {
	return visual.IconBadge(icon, size, attrs...)
}
func SpinnerBadge(size float32) ui.Element { return visual.SpinnerBadge(size) }
