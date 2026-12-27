package accentpicker

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/icons"
	"my-tools/internal/components/language"
	"my-tools/internal/components/theme"
)

// Props describes a row of preset accent colors plus a custom color picker.
type Props struct {
	Value *ui.Signal[string]
	Label string
}

type preset struct {
	Name func() string
	Hex  string
}

var presets = []preset{
	{func() string { return language.M().AccentBlue() }, "#2563eb"},
	{func() string { return language.M().AccentGreen() }, "#2f6b4f"},
	{func() string { return language.M().AccentRed() }, "#f97316"},
	{func() string { return language.M().AccentYellow() }, "#d97b66"},
	{func() string { return language.M().AccentPurple() }, "#7c3aed"},
}

func parseAccent(hex string) style.Color {
	if hex == "" {
		return style.Color{}
	}
	c, err := style.ParseHex(hex)
	if err != nil {
		return style.Color{}
	}
	return style.RGB(c.R, c.G, c.B)
}

func accentHex(c style.Color) string {
	if !c.IsSet() {
		return ""
	}
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

func contrastText(c style.Color) style.Color {
	if !c.IsSet() {
		return style.RGB(255, 255, 255)
	}
	if l := (299*int(c.R) + 587*int(c.G) + 114*int(c.B)) / 1000; l > 165 {
		return style.RGB(24, 24, 27)
	}
	return style.RGB(255, 255, 255)
}

func isPreset(hex string) bool {
	for _, p := range presets {
		if strings.EqualFold(hex, p.Hex) {
			return true
		}
	}
	return false
}

// Picker renders preset accent swatches and a custom color picker.
func Picker(p Props) ui.Element {
	label := p.Label
	if label == "" {
		label = language.M().AccentSelectLabel()
	}
	t := theme.T()
	fallback := t.Resolve(t.Accent)
	initial := parseAccent(p.Value.Peek())
	if !initial.IsSet() {
		initial = fallback
	}
	color := ui.NewSignal(initial)
	open := ui.NewSignal(false)
	ui.Watch(p.Value.Get, func(value, _ string) {
		next := parseAccent(value)
		if !next.IsSet() {
			next = fallback
		}
		if next != color.Peek() {
			color.Set(next)
		}
	})

	group := ui.Row().Role(ui.RoleRadioGroup).Label(label).Style(style.Of(
		style.Gap(10),
		style.Align(style.Center),
	))
	group.Children(func() {
		for _, option := range presets {
			option := option
			selected := func() bool { return strings.EqualFold(p.Value.Get(), option.Hex) }
			swatchColor := parseAccent(option.Hex)
			btn := ui.ButtonBase().Role(ui.RoleRadio).Label(option.Name()).Checked(selected)
			btn.OnClick(func() {
				open.Set(false)
				if !selected() {
					p.Value.Set(option.Hex)
				}
			})
			btn.Style(swatchButtonStyle(func() style.Color { return swatchColor }, swatchColor, selected))
			btn.Children(func() {
				ui.Box().Style(swatchStyle(swatchColor)).Children(func() {
					ui.Show(selected, func() {
						ui.Icon(icons.Check).Style(style.Of(
							style.Width(12),
							style.Height(12),
							style.TextColor(contrastText(swatchColor)),
						))
					})
				})
			})
		}

		customSelected := func() bool {
			value := p.Value.Get()
			return value != "" && !isPreset(value) && parseAccent(value).IsSet()
		}
		custom := ui.ButtonBase().Role(ui.RoleRadio).Label(language.M().AccentCustom()).Checked(customSelected)
		custom.OnClick(func() { open.Set(!open.Peek()) })
		customRing := func() style.Color {
			if c := parseAccent(p.Value.Peek()); c.IsSet() {
				return c
			}
			return fallback
		}
		custom.Style(swatchButtonStyle(customRing, customRing(), customSelected))
		custom.Children(func() {
			ui.Box().Style(style.Of(
				style.Width(20),
				style.Height(20),
				style.Radius(999),
				style.Background(func() style.Color {
					if customSelected() {
						return parseAccent(p.Value.Get())
					}
					return style.Palette.SurfacePressed
				}),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.BorderStrong),
				style.Align(style.Center),
				style.Justify(style.Center),
			)).Children(func() {
				ui.Show(func() bool { return !customSelected() }, func() {
					ui.Icon(icons.Plus).Style(style.Of(
						style.Width(12),
						style.Height(12),
						style.TextColor(style.Palette.TextMuted),
					))
				})
				ui.Show(customSelected, func() {
					ui.Icon(icons.Check).Style(style.Of(
						style.Width(12),
						style.Height(12),
						style.TextColor(func() style.Color { return contrastText(parseAccent(p.Value.Get())) }),
					))
				})
			})
		})
		ui.Popover(custom, open, func(panel ui.Element) {
			panel.Style(style.Of(
				style.Padding(12),
				style.Background(style.Palette.Surface),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Border),
				style.Radius(8),
				theme.PopupShadow(),
			))
			picker := ui.ColorPicker(color)
			picker.OnChange(func() { p.Value.Set(accentHex(color.Peek())) })
		})
	})
	return group
}

func swatchButtonStyle(ring func() style.Color, focusRing style.Color, selected func() bool) style.Attr {
	return style.Of(
		style.Width(28),
		style.Height(28),
		style.Padding(0),
		style.Radius(999),
		style.Background(style.Transparent),
		style.BorderWidth(2),
		style.BorderColor(func() style.Color {
			if selected() {
				return ring()
			}
			return style.Transparent
		}),
		style.Cursor(style.CursorPointer),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Focused(style.BorderColor(focusRing)),
	)
}

func swatchStyle(color style.Color) style.Attr {
	border := style.RGBA(0, 0, 0, 0.18)
	if l := (299*int(color.R) + 587*int(color.G) + 114*int(color.B)) / 1000; l < 80 {
		border = style.RGBA(255, 255, 255, 0.28)
	}
	return style.Of(
		style.Width(20),
		style.Height(20),
		style.Radius(999),
		style.Background(color),
		style.BorderWidth(1),
		style.BorderColor(border),
		style.Align(style.Center),
		style.Justify(style.Center),
	)
}
