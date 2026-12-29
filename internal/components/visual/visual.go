package visual

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"my-tools/internal/components/icons"
	"my-tools/internal/components/theme"
)

// Glyph renders a short glyph or initials without a tile background.
func Glyph(label string, size float32) ui.Element {
	if size <= 0 {
		size = 32
	}
	return ui.Box().Style(style.Of(
		style.Width(size),
		style.Height(size),
		style.Align(style.Center),
		style.Justify(style.Center),
	)).Children(func() {
		ui.Text(label).Style(style.Of(
			style.FontSize(theme.TextSize(size*0.55)),
			style.FontWeight(style.Bold),
			style.TextColor(style.Palette.Accent),
		))
	})
}

// GlyphBadge renders a soft accent tile holding a short glyph or initials.
func GlyphBadge(label string, size float32) ui.Element {
	t := theme.T()
	if size <= 0 {
		size = 46
	}
	return ui.Box().Style(style.Of(
		style.Width(size),
		style.Height(size),
		style.Background(theme.AccentSoft()),
		style.BorderWidth(1),
		style.BorderColor(theme.AccentBorder()),
		style.Radius(t.Radius+2),
		style.Align(style.Center),
		style.Justify(style.Center),
	)).Children(func() {
		ui.Text(label).Style(style.Of(
			style.FontSize(theme.TextSize(size*0.35)),
			style.FontWeight(style.Bold),
			style.TextColor(style.Palette.Accent),
		))
	})
}

// Icon renders a line icon alone in a square slot, without a tile background.
func Icon(icon *ui.SVG, size float32) ui.Element {
	return iconSlot(icon, size)
}

// SubtleIcon is Icon in a lighter tone for decorative section icons.
func SubtleIcon(icon *ui.SVG, size float32) ui.Element {
	return iconSlot(icon, size, style.TextColor(style.Palette.TextMuted))
}

func iconSlot(icon *ui.SVG, size float32, attrs ...style.Attr) ui.Element {
	if size <= 0 {
		size = 40
	}
	base := []style.Attr{
		style.Width(size),
		style.Height(size),
		style.Align(style.Center),
		style.Justify(style.Center),
	}
	return ui.Box().Style(style.Of(append(base, attrs...)...)).Children(func() {
		icons.IconElement(icon, size*0.55)
	})
}

// SpinnerBadge renders a soft accent tile holding a turning spinner.
func SpinnerBadge(size float32) ui.Element {
	t := theme.T()
	if size <= 0 {
		size = 34
	}
	return ui.Box().Style(style.Of(
		style.Width(size),
		style.Height(size),
		style.Background(theme.AccentSoft()),
		style.BorderWidth(1),
		style.BorderColor(theme.AccentBorder()),
		style.Radius(t.Radius+2),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.NoShrink(true),
	)).Children(func() {
		ui.Spinner().Style(style.Of(
			style.FontSize(size*0.38),
			style.TextColor(style.Palette.Accent),
		))
	})
}

// IconBadge renders a soft accent tile holding a line icon.
func IconBadge(icon *ui.SVG, size float32, attrs ...style.Attr) ui.Element {
	t := theme.T()
	if size <= 0 {
		size = 46
	}
	box := ui.Box().Style(style.Of(
		style.Width(size),
		style.Height(size),
		style.Background(theme.AccentSoft()),
		style.BorderWidth(1),
		style.BorderColor(theme.AccentBorder()),
		style.Radius(t.Radius+2),
		style.Align(style.Center),
		style.Justify(style.Center),
	))
	if len(attrs) > 0 {
		box = box.Style(attrs...)
	}
	return box.Children(func() {
		icons.IconElement(icon, size*0.5)
	})
}
