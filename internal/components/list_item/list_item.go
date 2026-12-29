package listitem

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/icons"
	"my-tools/internal/components/text"
	"my-tools/internal/components/theme"
)

// Props describes a compact selectable list row.
type Props struct {
	Title           string
	Subtitle        string
	Icon            *ui.SVG
	Selected        func() bool
	OnClick         func()
	Trailing        func()
	TrailingOnHover bool
}

// Item renders a selectable row with an optional icon and trailing actions.
func Item(p Props) ui.Element {
	t := theme.T()
	selected := p.Selected
	if selected == nil {
		selected = func() bool { return false }
	}
	row := ui.Row().Group()
	var hovered *ui.Signal[bool]
	if p.TrailingOnHover && p.Trailing != nil {
		hovered = ui.NewSignal(false)
		row = row.OnHover(hovered.Set)
	}
	row = row.Style(style.Of(
		style.Width(style.Fill),
		style.MinHeight(46),
		style.Padding(3, 4, 3, 4),
		style.Gap(4),
		style.Align(style.Center),
		style.Radius(t.Radius+1),
		style.BorderWidth(1),
		style.BorderColor(style.Transparent),
		style.Background(style.Transparent),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.When(selected,
			style.Background(theme.AccentSoft()),
			style.BorderColor(theme.AccentBorder()),
			style.Hover(style.Background(theme.AccentSoft())),
		),
	))
	row.Children(func() {
		main := ui.ButtonBase().Label(p.Title).Style(style.Of(
			style.Grow(1),
			style.MinWidth(0),
			style.Padding(5, 6, 5, 4),
			style.Gap(9),
			style.Align(style.Center),
			style.BorderWidth(0),
			style.Radius(t.Radius),
			style.Background(style.Transparent),
			style.Cursor(style.CursorPointer),
			style.Hover(style.Background(style.Transparent)),
			style.Focused(style.Background(style.Transparent)),
		))
		if p.OnClick != nil {
			main = main.OnClick(p.OnClick)
		}
		main.Children(func() {
			if p.Icon != nil {
				ui.Box().Style(style.Of(
					style.Width(26),
					style.Height(26),
					style.NoShrink(true),
					style.Align(style.Center),
					style.Justify(style.Center),
					style.Radius(t.Radius),
					style.BorderWidth(1),
					style.Background(func() style.Color {
						if selected() {
							return style.Palette.Accent.Alpha(0.12)
						}
						return theme.SurfaceSubtle()
					}),
					style.BorderColor(func() style.Color {
						if selected() {
							return theme.AccentBorder()
						}
						return theme.BorderSoft()
					}),
					style.TextColor(func() style.Color {
						if selected() {
							return style.Palette.Accent
						}
						return style.Palette.TextMuted
					}),
				)).Children(func() {
					icons.IconElement(p.Icon, 14)
				})
			}
			ui.Column().Style(style.Of(
				style.Grow(1),
				style.MinWidth(0),
				style.Gap(1),
			)).Children(func() {
				ui.Text(p.Title).Style(style.Of(
					text.Style(t, text.TextStrong),
					style.SingleLine(true),
				))
				if p.Subtitle != "" {
					ui.Text(p.Subtitle).Style(style.Of(
						text.Style(t, text.TextCaption),
						style.SingleLine(true),
					))
				}
			})
		})
		if p.Trailing != nil {
			trailing := func() {
				ui.Row().Style(style.Of(
					style.NoShrink(true),
					style.Gap(0),
					style.Align(style.Center),
				)).Children(p.Trailing)
			}
			if hovered != nil {
				ui.Show(hovered.Get, trailing)
			} else {
				trailing()
			}
		}
	})
	return row
}
