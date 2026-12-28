package empty

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/text"
	"my-tools/internal/components/theme"
	"my-tools/internal/components/visual"
)

// EmptyStateProps describes a centered empty or status state.
type EmptyStateProps struct {
	Glyph   string
	Icon    *ui.SVG
	Title   string
	Message string
}

// EmptyState renders a centered glyph, title and explanation.
func EmptyState(p EmptyStateProps) ui.Element {
	t := theme.T()
	return ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Padding(16),
		style.Gap(8),
	)).Children(func() {
		if p.Icon != nil {
			visual.SubtleIcon(p.Icon, t.Space(13))
		} else if p.Glyph != "" {
			visual.GlyphBadge(p.Glyph, t.Space(13))
		}
		if p.Title != "" {
			ui.Text(p.Title).Style(style.Of(
				text.Style(t, text.TextHeading),
				style.TextAlign(style.Center),
			))
		}
		if p.Message != "" {
			ui.Text(p.Message).Style(style.Of(
				text.Style(t, text.TextMuted),
				style.TextAlign(style.Center),
			))
		}
	})
}
