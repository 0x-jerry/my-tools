package input

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

type ComposerProps struct {
	Value       *ui.Signal[string]
	Label       string
	Placeholder func() string
	MinLines    int
	MaxLines    int
	OnChange    func()
	OnKey       func(ui.TextKey) bool
	Footer      func()
}

func Composer(p ComposerProps) ui.Element {
	t := theme.T()
	minLines := p.MinLines
	if minLines <= 0 {
		minLines = 2
	}
	area := func() {
		el := ui.TextArea(p.Value).Lines(minLines, p.MaxLines)
		if p.Placeholder != nil {
			el = el.Placeholder(p.Placeholder)
		}
		if p.OnKey != nil {
			el = el.OnTextKey(p.OnKey)
		}
		if p.OnChange != nil {
			el = el.OnChange(p.OnChange)
		}
		out := el.Element
		if p.Label != "" {
			out = out.Label(p.Label)
		}
		out.Style(style.Of(
			style.Width(style.Fill),
			style.Background(style.Transparent),
			style.TextColor(style.Palette.Text),
			style.BorderWidth(0),
			style.PaddingX(2),
			style.PaddingY(4),
			style.FontSize(theme.TextSize(12.5)),
			style.LineHeight(1.45),
			style.Focused(style.Background(style.Transparent)),
		))
	}
	return ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius+3),
		style.Padding(8, 8, 6, 10),
		style.Gap(4),
		style.Hover(style.BorderColor(style.Palette.BorderStrong)),
	)).Children(func() {
		area()
		ui.Row().Style(style.Of(
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Justify(style.SpaceBetween),
			style.Gap(8),
		)).Children(func() {
			if p.Footer != nil {
				p.Footer()
			}
		})
	})
}
