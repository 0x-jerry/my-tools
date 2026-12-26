package toolcard

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"my-tools/internal/components/badge"
	"my-tools/internal/components/icons"
	"my-tools/internal/components/text"
	"my-tools/internal/components/theme"
	"my-tools/internal/components/visual"
)

// ToolCardProps describes a home page tool card.
type ToolCardProps struct {
	Name    string
	Summary string
	Icon    *ui.SVG
	Glyph   string
	Tags    []string
	OnOpen  func()
}

// ToolCard renders a tool card with icon, tags and an open action.
func ToolCard(p ToolCardProps) ui.Element {
	t := theme.T()
	card := ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.MinHeight(184),
		style.Padding(16),
		style.Gap(14),
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius+2),
		style.Hover(style.BorderColor(theme.AccentBorder())),
		theme.CardShadow(),
	))
	card.Children(func() {
		ui.Row().Style(style.Of(
			style.Width(style.Fill),
			style.Align(style.Start),
			style.Justify(style.SpaceBetween),
			style.Gap(10),
		)).Children(func() {
			if p.Icon != nil {
				visual.IconBadge(p.Icon, 46)
			} else {
				visual.GlyphBadge(p.Glyph, 46)
			}
			badge.Badge("内置", badge.BadgeAccent)
		})
		ui.Column().Style(style.Of(style.Gap(4), style.Grow(1))).Children(func() {
			text.Text(p.Name, text.TextHeading)
			text.Text(p.Summary, text.TextMuted)
		})
		ui.Row().Style(style.Of(
			style.Width(style.Fill),
			style.PaddingTop(12),
			style.BorderWidth(1, 0, 0, 0),
			style.BorderColor(theme.BorderSoft()),
			style.Align(style.Center),
			style.Justify(style.SpaceBetween),
			style.Gap(10),
		)).Children(func() {
			ui.Row().Style(style.Of(
				style.Grow(1),
				style.Gap(5),
				style.Wrap(true),
				style.Align(style.Center),
			)).Children(func() {
				for _, tag := range p.Tags {
					tag := tag
					ui.Text(tag).Style(style.Of(
						style.PaddingX(7),
						style.PaddingY(4),
						style.LineHeight(1),
						style.FontSize(10.5),
						style.Background(theme.SurfaceSubtle()),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSoft()),
						style.Radius(999),
						style.TextColor(style.Palette.TextMuted),
						style.NoWrap(true),
					))
				}
			})
			open := ui.ButtonBase().Label("打开").Style(style.Of(
				style.Height(24),
				style.PaddingX(4),
				style.Gap(4),
				style.Align(style.Center),
				style.Background(style.Transparent),
				style.BorderWidth(0),
				style.Radius(4),
				style.TextColor(style.Palette.Accent),
				style.Hover(style.TextColor(style.Palette.AccentHover)),
				style.Cursor(style.CursorPointer),
			))
			if p.OnOpen != nil {
				open.OnClick(p.OnOpen)
			}
			open.Children(func() {
				ui.Text("打开").Style(style.Of(
					style.FontSize(12),
					style.FontWeight(style.Semibold),
					style.TextColor(style.Palette.Accent),
				))
				icons.IconElement(icons.ArrowRight, 14)
			})
		})
	})
	return card
}

// ToolGrid lays out tool cards in a responsive grid.
func ToolGrid(children func()) ui.Element {
	grid := ui.Box().Style(style.Of(
		style.Width(style.Fill),
		style.Columns(style.RepeatAutoFill(style.Fr(1).Min(300).Max(340))),
		style.Gap(14),
		style.Align(style.Start),
	))
	grid.Children(children)
	return grid
}
