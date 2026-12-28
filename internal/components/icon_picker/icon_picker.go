package iconpicker

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/icons"
	"my-tools/internal/components/theme"
)

// Props describes an icon picker bound to an icon name signal.
type Props struct {
	Value        *ui.Signal[string]
	Label        string
	DefaultLabel string
	OnChange     func()
}

const columns = 6

// Picker renders a square icon picker button with a popover grid of icons.
func Picker(p Props) ui.Element {
	t := theme.T()
	open := ui.NewSignal(false)
	trigger := ui.ButtonBase().Label(p.Label).Style(style.Of(
		style.Width(theme.ControlHeight),
		style.Height(theme.ControlHeight),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius-1),
		style.Cursor(style.CursorPointer),
		style.Hover(style.BorderColor(style.Palette.BorderStrong)),
		style.Focused(style.BorderColor(style.Palette.Accent)),
	))
	trigger.OnClick(func() { open.Set(!open.Peek()) })
	trigger.Children(func() {
		ui.DynamicOn(p.Value.Get, func(value string) {
			if value != "" && icons.Has(value) {
				icons.IconElement(icons.ByName(value), 15)
				return
			}
			ui.Text("…").Style(style.Of(
				style.FontSize(theme.TextSize(13)),
				style.TextColor(style.Palette.TextMuted),
			))
		})
	})

	ui.Popover(trigger, open, func(panel ui.Element) {
		panel.Style(style.Of(
			style.Background(style.Palette.Surface),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Radius(8),
			style.Padding(6),
			style.Gap(4),
			theme.PopupShadow(),
		))
		names := icons.IconNames()
		for start := 0; start < len(names); start += columns {
			end := min(start+columns, len(names))
			ui.Row().Style(style.Of(style.Gap(4))).Children(func() {
				for _, name := range names[start:end] {
					selected := func() bool { return p.Value.Get() == name }
					item := ui.ButtonBase().Label(name).Style(style.Of(
						style.Width(30),
						style.Height(30),
						style.Align(style.Center),
						style.Justify(style.Center),
						style.BorderWidth(0),
						style.Radius(5),
						style.Background(func() style.Color {
							if selected() {
								return style.Palette.Accent.Alpha(0.14)
							}
							return style.Transparent
						}),
						style.TextColor(func() style.Color {
							if selected() {
								return style.Palette.Accent
							}
							return style.Palette.Text
						}),
						style.Hover(style.Background(style.Palette.SurfaceHover)),
					))
					item.OnClick(func() {
						p.Value.Set(name)
						if p.OnChange != nil {
							p.OnChange()
						}
						open.Set(false)
					})
					item.Children(func() {
						icons.IconElement(icons.ByName(name), 16)
					})
				}
			})
		}
		if p.DefaultLabel != "" {
			selected := func() bool { return p.Value.Get() == "" }
			item := ui.ButtonBase().Label(p.DefaultLabel).Style(style.Of(
				style.Width(style.Fill),
				style.Height(30),
				style.PaddingX(8),
				style.Align(style.Center),
				style.Justify(style.Start),
				style.BorderWidth(0),
				style.Radius(5),
				style.FontSize(theme.TextSize(12)),
				style.Background(func() style.Color {
					if selected() {
						return style.Palette.Accent.Alpha(0.14)
					}
					return style.Transparent
				}),
				style.TextColor(func() style.Color {
					if selected() {
						return style.Palette.Accent
					}
					return style.Palette.Text
				}),
				style.Hover(style.Background(style.Palette.SurfaceHover)),
			))
			item.OnClick(func() {
				p.Value.Set("")
				if p.OnChange != nil {
					p.OnChange()
				}
				open.Set(false)
			})
			item.Children(func() {
				ui.Text(p.DefaultLabel).Style(style.Of(
					style.FontSize(theme.TextSize(12)),
					style.TextColor(func() style.Color {
						if selected() {
							return style.Palette.Accent
						}
						return style.Palette.Text
					}),
				))
			})
		}
	})
	return trigger
}
