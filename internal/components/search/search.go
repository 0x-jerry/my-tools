package search

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"my-tools/internal/components/icons"
	"my-tools/internal/components/theme"
)

// SearchInputProps describes the compact inline search field.
type SearchInputProps struct {
	Value       *ui.Signal[string]
	Label       string
	Placeholder string
	OnChange    func()
	Width       func() float32
}

// SearchInput renders an inline search field with a leading icon.
func SearchInput(p SearchInputProps) ui.Element {
	focused := ui.NewSignal(false)
	width := p.Width
	if width == nil {
		width = func() float32 { return 176 }
	}
	box := ui.Box().Style(style.Of(
		style.Position(style.Relative),
		style.Height(theme.ControlHeight),
		style.Width(width),
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(func() style.Color {
			if focused.Get() {
				return style.Palette.Accent
			}
			return style.Palette.Border
		}),
		style.Radius(5),
		style.Hover(style.BorderColor(style.Palette.BorderStrong)),
	))
	box.Children(func() {
		ui.Box().Style(style.Of(
			style.Position(style.Absolute),
			style.Left(9),
			style.Top(8),
			style.Width(14),
			style.Height(14),
			style.TextColor(theme.TextSubtle()),
		)).Children(func() {
			ui.Icon(icons.Search).Style(style.Of(style.Width(14), style.Height(14)))
		})
		el := ui.TextInput(p.Value).Placeholder(p.Placeholder)
		if p.OnChange != nil {
			el = el.OnChange(p.OnChange)
		}
		out := el.Element
		if p.Label != "" {
			out = out.Label(p.Label)
		}
		out.OnFocus(func(in bool) { focused.Set(in) })
		out.Style(style.Of(
			style.Width(style.Fill),
			style.Height(theme.ControlHeight),
			style.PaddingLeft(28),
			style.PaddingRight(9),
			style.Background(style.Transparent),
			style.BorderWidth(0),
			style.FontSize(theme.TextSize(11.5)),
			style.TextColor(style.Palette.Text),
			style.Radius(5),
			style.Focused(style.Background(style.Transparent), style.BorderColor(style.Transparent)),
		))
	})
	return box
}
