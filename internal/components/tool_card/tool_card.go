package toolcard

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	animatedicon "my-tools/internal/components/animated_icon"
	"my-tools/internal/components/icons"
	"my-tools/internal/components/language"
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
	hovered := ui.NewSignal(false)
	card := ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Padding(16),
		style.Gap(14),
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius+2),
		style.Hover(style.BorderColor(theme.AccentBorder())),
		style.Cursor(style.CursorPointer),
		theme.CardShadow(),
	)).Label(language.M().ToolOpenLabel(p.Name)).OnHover(hovered.Set)
	if p.OnOpen != nil {
		card = card.OnClick(p.OnOpen)
	}
	card.Children(func() {
		ui.Row().Style(style.Of(
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Gap(10),
		)).Children(func() {
			if p.Icon != nil {
				visual.IconBadge(p.Icon, 46, style.Dynamic(func() style.Attr {
					if hovered.Get() {
						return style.Of(
							style.Background(theme.AccentSoft()),
							style.BorderColor(theme.AccentBorder()),
							style.TextColor(style.Palette.Text),
						)
					}
					return style.Of(
						style.Background(theme.SurfaceSubtle()),
						style.BorderColor(theme.BorderSoft()),
						style.TextColor(style.Palette.Text),
					)
				}))
			} else {
				visual.GlyphBadge(p.Glyph, 46)
			}
			ui.Column().Style(style.Of(style.Gap(4), style.Grow(1))).Children(func() {
				text.Text(p.Name, text.TextHeading)
				text.Text(p.Summary, text.TextMuted)
			})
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
						style.FontSize(theme.TextSize(10.5)),
						style.Background(theme.SurfaceSubtle()),
						style.BorderWidth(1),
						style.BorderColor(theme.BorderSoft()),
						style.Radius(999),
						style.TextColor(style.Palette.TextMuted),
						style.NoWrap(true),
					))
				}
			})
			open := ui.Row().Style(style.Of(
				style.Height(24),
				style.PaddingX(4),
				style.Gap(4),
				style.Align(style.Center),
				style.Background(style.Transparent),
				style.BorderWidth(0),
				style.Radius(4),
				style.TextColor(func() style.Color {
					if hovered.Get() {
						return style.Palette.Accent
					}
					return style.Palette.Text
				}),
			))
			open.Children(func() {
				ui.Text(language.M().ToolOpen()).Style(style.Of(
					style.FontSize(theme.TextSize(12)),
					style.TextColor(func() style.Color {
						if hovered.Get() {
							return style.Palette.Accent
						}
						return style.Palette.Text
					}),
				))
				animatedicon.AnimatedIcon(animatedicon.Props{
					Icon:    icons.ArrowRight,
					Size:    14,
					Effect:  animatedicon.Nudge,
					Hovered: hovered.Get,
				})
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
