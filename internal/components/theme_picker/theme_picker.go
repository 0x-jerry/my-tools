package themepicker

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/icons"
	"my-tools/internal/components/theme"
)

// Option is one theme palette shown as a preview tile.
type Option struct {
	Value string
	Label string
	Name  string
	Theme *ui.Theme
}

// Props describes a radio group of theme preview tiles.
type Props struct {
	Value   *ui.Signal[string]
	Label   string
	Options []Option
}

// Picker renders selectable theme preview tiles.
func Picker(p Props) ui.Element {
	t := theme.T()
	prefs := ui.Untrack(func() ui.Preferences { return ui.Current().Preferences() })
	group := ui.Row().Role(ui.RoleRadioGroup).Label(p.Label).Style(style.Of(
		style.Gap(12),
		style.Align(style.Center),
	))
	group.Children(func() {
		for _, option := range p.Options {
			option := option
			name := option.Name
			if name == "" {
				name = option.Label
			}
			selected := func() bool { return p.Value.Get() == option.Value }
			tile := ui.ButtonBase().Role(ui.RoleRadio).Label(name).Checked(selected)
			tile.OnClick(func() {
				if p.Value.Peek() != option.Value {
					p.Value.Set(option.Value)
				}
			})
			tile.Style(style.Of(
				style.Direction(style.Vertical),
				style.Width(112),
				style.Padding(6),
				style.Gap(6),
				style.Background(style.Palette.Surface),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Border),
				style.Radius(t.Radius+2),
				style.Cursor(style.CursorPointer),
				style.Hover(
					style.BorderColor(style.Palette.BorderStrong),
					style.Background(style.Palette.SurfaceHover),
				),
				style.Focused(style.BorderColor(style.Palette.Accent)),
				style.Checked(
					style.BorderColor(style.Palette.Accent),
					style.Background(style.Palette.Accent.Alpha(0.05)),
				),
			))
			tile.Children(func() {
				previewTile(option.Theme, prefs, selected)
				ui.Text(option.Label).Style(style.Of(
					style.FontSize(theme.TextSize(12)),
					style.LineHeight(1.2),
					style.TextColor(style.Palette.TextMuted),
					style.When(selected,
						style.TextColor(style.Palette.Text),
						style.FontWeight(style.Medium),
					),
				))
			})
		}
	})
	return group
}

func previewTile(palette *ui.Theme, prefs ui.Preferences, selected func() bool) ui.Element {
	if palette != nil {
		palette = palette.WithPreferences(prefs)
	} else {
		palette = theme.T()
	}
	accent := func() style.Color {
		if custom := theme.SelectedAccent(); custom.IsSet() {
			return custom
		}
		return palette.Accent
	}
	preview := ui.Box().Style(style.Of(
		style.Position(style.Relative),
		style.Width(style.Fill),
		style.Height(54),
		style.Background(palette.Background),
		style.BorderWidth(1),
		style.BorderColor(palette.Border),
		style.Radius(4),
		style.Overflow(style.Clip),
	))
	preview.Children(func() {
		ui.Row().Style(style.Of(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Align(style.Stretch),
		)).Children(func() {
			ui.Column().Style(style.Of(
				style.Width(20),
				style.Height(style.Fill),
				style.Padding(4, 3, 4, 3),
				style.Gap(3),
				style.Background(palette.Surface),
				style.BorderWidth(0, 1, 0, 0),
				style.BorderColor(palette.Border),
			)).Children(func() {
				ui.Box().Style(style.Of(style.Width(8), style.Height(3), style.Radius(2), style.Background(func() style.Color { return accent() })))
				ui.Box().Style(style.Of(style.Width(10), style.Height(3), style.Radius(2), style.Background(palette.TextMuted)))
				ui.Box().Style(style.Of(style.Width(6), style.Height(3), style.Radius(2), style.Background(palette.Border)))
			})
			ui.Column().Style(style.Of(
				style.Grow(1),
				style.MinWidth(0),
				style.Padding(5),
				style.Gap(4),
				style.Background(palette.Background),
			)).Children(func() {
				ui.Row().Style(style.Of(
					style.Width(style.Fill),
					style.Gap(3),
					style.Align(style.Center),
				)).Children(func() {
					ui.Box().Style(style.Of(style.Width(12), style.Height(4), style.Radius(2), style.Background(palette.Text)))
					ui.Box().Style(style.Of(style.Width(8), style.Height(4), style.Radius(2), style.Background(palette.TextMuted)))
				})
				ui.Column().Style(style.Of(
					style.Width(style.Fill),
					style.Padding(4),
					style.Gap(3),
					style.Background(palette.Surface),
					style.BorderWidth(1),
					style.BorderColor(palette.Border),
					style.Radius(3),
				)).Children(func() {
					ui.Box().Style(style.Of(
						style.Width(30),
						style.Height(4),
						style.Radius(2),
						style.Background(func() style.Color { return accent() }),
					))
					ui.Box().Style(style.Of(
						style.Width(style.Fill),
						style.Height(3),
						style.Radius(2),
						style.Background(palette.TextMuted),
					))
				})
			})
		})
		ui.Show(selected, func() {
			ui.Box().Style(style.Of(
				style.Position(style.Absolute),
				style.Top(4),
				style.Right(4),
				style.Width(18),
				style.Height(18),
				style.Radius(9),
				style.Background(style.Palette.Accent),
				style.TextColor(style.Palette.AccentText),
				style.Align(style.Center),
				style.Justify(style.Center),
			)).Children(func() {
				icons.IconElement(icons.Check, 11)
			})
		})
	})
	return preview
}
