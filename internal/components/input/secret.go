package input

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/button"
	"my-tools/internal/components/icons"
	"my-tools/internal/components/theme"
)

type SecretInputProps struct {
	Value       *ui.Signal[string]
	Visible     *ui.Signal[bool]
	Label       string
	ToggleLabel string
	Placeholder string
	Disabled    func() bool
	OnChange    func()
	OnSubmit    func()
}

func SecretInput(p SecretInputProps) ui.Element {
	t := theme.T()
	visible := p.Visible
	if visible == nil {
		visible = ui.NewSignal(false)
	}
	focused := ui.NewSignal(false)
	box := ui.Box().Style(style.Of(
		style.Position(style.Relative),
		style.Width(style.Fill),
		style.Height(theme.ControlHeight),
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(func() style.Color {
			if focused.Get() {
				return style.Palette.Accent
			}
			return style.Palette.Border
		}),
		style.Radius(t.Radius-1),
		style.Hover(style.BorderColor(style.Palette.BorderStrong)),
		style.Disabled(
			style.Background(style.Palette.SurfacePressed),
			style.BorderColor(style.Palette.Border),
		),
	))
	box.Children(func() {
		el := ui.TextInput(p.Value).Placeholder(p.Placeholder).Password(func() bool { return !visible.Get() })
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
		out.OnFocus(func(in bool) { focused.Set(in) })
		out.Style(style.Of(
			style.Width(style.Fill),
			style.Height(theme.ControlHeight),
			style.PaddingLeft(10),
			style.PaddingRight(32),
			style.Background(style.Transparent),
			style.TextColor(style.Palette.Text),
			style.FontSize(theme.TextSize(12.5)),
			style.Radius(t.Radius-1),
			style.BorderWidth(0),
			style.Focused(style.Background(style.Transparent), style.BorderColor(style.Transparent)),
			style.Disabled(style.Background(style.Transparent), style.TextColor(style.Palette.TextMuted)),
		))
		ui.DynamicOn(visible.Get, func(shown bool) {
			icon := icons.Eye
			if shown {
				icon = icons.EyeOff
			}
			button.IconButton(button.IconButtonProps{
				Label: p.ToggleLabel,
				Icon:  icon,
				Size:  24,
				OnClick: func() {
					visible.Set(!shown)
				},
			}).Style(style.Of(
				style.Position(style.Absolute),
				style.Right(3),
				style.Top(2),
			))
		})
	})
	return box
}
