package entryrow

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"my-tools/internal/components/theme"
)

// EntryRowProps describes one three-column vocabulary list row.
type EntryRowProps struct {
	Term     string
	Phonetic string
	Meaning  string
	Selected func() bool
}

// EntryRow renders the compact term/phonetic/meaning row.
func EntryRow(p EntryRowProps) ui.Element {
	selected := p.Selected
	if selected == nil {
		selected = func() bool { return false }
	}
	size := ui.Current().Size()
	termWidth := func() float32 {
		if size.Get().Width < 1280 {
			return 100
		}
		return 126
	}
	phoneticWidth := func() float32 {
		if size.Get().Width < 1280 {
			return 110
		}
		return 132
	}
	row := ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.Height(36),
		style.PaddingX(11),
		style.Gap(8),
		style.Align(style.Center),
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(6),
		style.Hover(
			style.BorderColor(style.Palette.BorderStrong),
			style.Background(theme.SurfaceSubtle()),
		),
		style.When(selected,
			style.BorderColor(style.Palette.Accent),
			style.Background(style.Palette.Accent.Alpha(0.04)),
			style.Hover(
				style.BorderColor(style.Palette.Accent),
				style.Background(style.Palette.Accent.Alpha(0.04)),
			),
		),
	))
	row.Children(func() {
		ui.Text(p.Term).Style(style.Of(
			style.Width(termWidth),
			style.SingleLine(true),
			style.FontSize(theme.TextSize(12.5)),
			style.LetterSpacing(-0.01),
			style.TextColor(func() style.Color {
				if selected() {
					return style.Palette.Accent
				}
				return style.Palette.Text
			}),
		))
		ui.Text(p.Phonetic).Style(style.Of(
			style.Width(phoneticWidth),
			style.SingleLine(true),
			style.FontSize(theme.TextSize(11.5)),
			style.TextColor(style.Palette.TextMuted),
		))
		ui.Text(p.Meaning).Style(style.Of(
			style.Grow(1),
			style.MinWidth(0),
			style.SingleLine(true),
			style.FontSize(theme.TextSize(11.5)),
			style.TextColor(style.Palette.TextMuted),
		))
	})
	return row
}
