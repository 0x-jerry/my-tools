package visual

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"my-tools/internal/components/icons"
	"my-tools/internal/components/theme"
)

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
			style.FontSize(size*0.35),
			style.FontWeight(style.Bold),
			style.TextColor(style.Palette.Accent),
		))
	})
}

// IconBadge renders a soft accent tile holding a line icon.
func IconBadge(icon *ui.SVG, size float32) ui.Element {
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
		icons.IconElement(icon, size*0.5)
	})
}
