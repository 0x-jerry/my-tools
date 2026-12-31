package input

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

type TextAreaProps struct {
	Value           *ui.Signal[string]
	Label           string
	Placeholder     string
	PlaceholderFunc func() string
	MinLines        int
	MaxLines        int
	Disabled        func() bool
	ReadOnly        func() bool
	OnChange        func()
	OnSubmit        func()
}

func TextArea(p TextAreaProps) ui.Element {
	t := theme.T()
	minLines := p.MinLines
	if minLines <= 0 {
		minLines = 2
	}
	el := ui.TextArea(p.Value).Lines(minLines, p.MaxLines)
	if p.PlaceholderFunc != nil {
		el = el.Placeholder(p.PlaceholderFunc)
	} else {
		el = el.Placeholder(p.Placeholder)
	}
	if p.OnSubmit != nil {
		el = el.OnSubmit(p.OnSubmit)
	}
	if p.OnChange != nil {
		el = el.OnChange(p.OnChange)
	}
	if p.ReadOnly != nil {
		el = el.ReadOnly(p.ReadOnly)
	}
	out := el.Element
	if p.Label != "" {
		out = out.Label(p.Label)
	}
	if p.Disabled != nil {
		out = out.Disabled(p.Disabled)
	}
	return out.Style(style.Of(
		style.Background(style.Palette.Surface),
		style.TextColor(style.Palette.Text),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius-1),
		style.PaddingX(10),
		style.PaddingY(8),
		style.FontSize(theme.TextSize(12.5)),
		style.LineHeight(1.45),
		style.Hover(style.BorderColor(style.Palette.BorderStrong)),
		style.Focused(style.Background(style.Palette.Surface), style.BorderColor(style.Palette.Accent)),
		style.Disabled(
			style.Background(style.Palette.SurfacePressed),
			style.TextColor(style.Palette.TextMuted),
			style.BorderColor(style.Palette.Border),
		),
	))
}
