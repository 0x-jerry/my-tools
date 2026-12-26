package components

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EmptyStateProps describes a centered empty or status state.
type EmptyStateProps struct {
	Glyph   string
	Title   string
	Message string
}

// EmptyState renders a centered glyph, title and explanation.
func EmptyState(p EmptyStateProps) ui.Element {
	t := theme()
	return ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Padding(t.Space(4)),
		style.Gap(t.Space(2)),
	)).Children(func() {
		if p.Glyph != "" {
			GlyphBadge(p.Glyph, t.Space(13))
		}
		if p.Title != "" {
			ui.Text(p.Title).Style(style.Of(
				textStyle(t, TextHeading),
				style.TextAlign(style.Center),
			))
		}
		if p.Message != "" {
			ui.Text(p.Message).Style(style.Of(
				textStyle(t, TextMuted),
				style.TextAlign(style.Center),
			))
		}
	})
}
