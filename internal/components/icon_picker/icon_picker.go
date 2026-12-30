package iconpicker

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/icons"
	"my-tools/internal/components/language"
	"my-tools/internal/components/search"
	"my-tools/internal/components/theme"
)

// Props describes an icon picker bound to an icon name signal.
type Props struct {
	Value    *ui.Signal[string]
	Label    string
	OnChange func()
}

const (
	columns    = 6
	gridWidth  = columns*30 + (columns-1)*4
	padX       = 10
	panelWidth = gridWidth + padX*2
)

// Picker renders a square icon picker button with a popover grid of icons.
func Picker(p Props) ui.Element {
	t := theme.T()
	open := ui.NewSignal(false)
	query := ui.NewSignal("")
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
	trigger.OnClick(func() {
		next := !open.Peek()
		if next {
			query.Set("")
		}
		open.Set(next)
	})
	trigger.Children(func() {
		ui.DynamicOn(p.Value.Get, func(value string) {
			if value == "" || !icons.Has(value) {
				value = icons.IconNames()[0]
			}
			icons.IconElement(icons.ByName(value), 15)
		})
	})

	ui.Popover(trigger, open, func(panel ui.Element) {
		panel.Style(style.Of(
			style.Background(style.Palette.Surface),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Radius(8),
			style.PaddingY(padX),
			style.PaddingX(0),
			style.Gap(4),
			theme.PopupShadow(),
		))
		ui.Box().Style(style.Of(
			style.Width(panelWidth),
			style.PaddingX(padX),
		)).Children(func() {
			search.SearchInput(search.SearchInputProps{
				Value:       query,
				Label:       p.Label + " " + language.M().SearchPlaceholder(),
				Placeholder: language.M().SearchPlaceholder(),
				Width:       func() float32 { return gridWidth },
			})
		})
		ui.ScrollView().Style(style.Of(
			style.Width(panelWidth),
			style.MaxHeight(240),
			style.PaddingX(padX),
		)).Children(func() {
			ui.DynamicOn(query.Get, func(raw string) {
				names := filterNames(icons.IconNames(), raw)
				if len(names) == 0 {
					ui.Text(language.M().ListEmpty()).Style(style.Of(
						style.Padding(8),
						style.FontSize(theme.TextSize(12)),
						style.TextColor(style.Palette.TextMuted),
					))
					return
				}
				for start := 0; start < len(names); start += columns {
					end := min(start+columns, len(names))
					ui.Row().Style(style.Of(style.Gap(4))).Children(func() {
						for _, name := range names[start:end] {
							selected := func() bool { return p.Value.Get() == name }
							item := ui.ButtonBase().Label(name).Tooltip(name).Style(style.Of(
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
			})
		})
	})
	return trigger
}

func filterNames(names []string, rawQuery string) []string {
	query := strings.ToLower(strings.TrimSpace(rawQuery))
	if query == "" {
		return names
	}
	filtered := make([]string, 0, len(names))
	for _, name := range names {
		if strings.Contains(strings.ToLower(name), query) {
			filtered = append(filtered, name)
		}
	}
	return filtered
}
