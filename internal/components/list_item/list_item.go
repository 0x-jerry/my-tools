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
	Image           *ui.Bitmap
	Dense           bool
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
	rowHeight := 46
	rowPadding := style.Padding(3, 4, 3, 4)
	mainPadding := style.Padding(5, 6, 5, 4)
	mainGap := 9
	boxSize := float32(26)
	if p.Dense {
		rowHeight = 34
		rowPadding = style.Padding(2, 3, 2, 3)
		mainPadding = style.Padding(3, 5, 3, 3)
		mainGap = 8
		boxSize = 24
	}
	row = row.Style(style.Of(
		style.Width(style.Fill),
		style.MinHeight(rowHeight),
		rowPadding,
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
			mainPadding,
			style.Gap(mainGap),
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
			if p.Image != nil || p.Icon != nil {
				boxAttrs := []style.Attr{
					style.Width(boxSize),
					style.Height(boxSize),
					style.NoShrink(true),
					style.Align(style.Center),
					style.Justify(style.Center),
				}
				if p.Image == nil {
					boxAttrs = append(boxAttrs,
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
					)
				}
				ui.Box().Style(style.Of(boxAttrs...)).Children(func() {
					if p.Image != nil {
						ui.Image(p.Image).Fit(ui.Contain).Style(style.Of(
							style.Width(16),
							style.Height(16),
						))
					} else {
						icons.IconElement(p.Icon, 14)
					}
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
