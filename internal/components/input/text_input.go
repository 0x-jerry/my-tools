package input

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

// TextInputProps describes a single-line text input bound to a signal.
type TextInputProps struct {
	Value       *ui.Signal[string]
	Label       string
	Placeholder string
	Disabled    func() bool
	OnChange    func()
	OnSubmit    func()
}

func inputStyle(t *ui.Theme) style.Attr {
	return style.Of(
		style.Background(style.Palette.Surface),
		style.TextColor(style.Palette.Text),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius-1),
		style.PaddingX(10),
		style.Height(theme.ControlHeight),
		style.FontSize(theme.TextSize(12.5)),
		style.Hover(style.BorderColor(style.Palette.BorderStrong)),
		style.Focused(
			style.Background(style.Palette.Surface),
			style.BorderColor(style.Palette.Accent),
		),
		style.Disabled(
			style.Background(style.Palette.SurfacePressed),
			style.TextColor(style.Palette.TextMuted),
			style.BorderColor(style.Palette.Border),
		),
	)
}

// TextInput renders a themed text input.
func TextInput(p TextInputProps) ui.Element {
	t := theme.T()
	el := ui.TextInput(p.Value).Placeholder(p.Placeholder)
	if p.OnSubmit != nil {
		el = el.OnSubmit(p.OnSubmit)
	}
	if p.OnChange != nil {
		el = el.OnChange(p.OnChange)
	}
	out := el.Element
	if p.Label != "" {
		out = out.Label(p.Label)
	}
	if p.Disabled != nil {
		out = out.Disabled(p.Disabled)
	}
	return out.Style(inputStyle(t))
}
