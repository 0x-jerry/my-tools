package disclosure

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/icons"
	"my-tools/internal/components/theme"
)

var panelMotion = &ui.Transition{
	Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut},
}

type Props struct {
	Label         string
	Icon          *ui.SVG
	Open          *ui.Signal[bool]
	OnToggle      func()
	MaxBodyHeight float32
	Children      func()
}

func Disclosure(p Props) ui.Element {
	t := theme.T()
	return ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Background(theme.SurfaceTint()),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius),
		style.Padding(8, 10, 8, 10),
		style.Gap(6),
	)).Children(func() {
		header := ui.ButtonBase().Label(p.Label).Style(style.Of(
			style.Width(style.Fill),
			style.Height(24),
			style.Padding(0),
			style.Gap(6),
			style.Align(style.Center),
			style.Justify(style.Start),
			style.Background(style.Transparent),
			style.BorderWidth(0),
			style.Cursor(style.CursorPointer),
			style.FontSize(theme.TextSize(12)),
			style.FontWeight(style.Medium),
			style.TextColor(style.Palette.TextMuted),
			style.Hover(style.TextColor(style.Palette.Text)),
			style.Pressed(style.TextColor(style.Palette.Text)),
		))
		if p.OnToggle != nil {
			header = header.OnClick(p.OnToggle)
		}
		header.Children(func() {
			if p.Icon != nil {
				icons.IconElement(p.Icon, 14)
			}
			ui.Text(p.Label)
		})
		if p.Open != nil {
			ui.Show(p.Open.Get, func() {
				ui.Column().Style(style.Of(
					style.Width(style.Fill),
					style.MinWidth(0),
					style.NoShrink(true),
					ui.Animate(panelMotion),
					style.Enter(style.Collapse(true)),
					style.Exit(style.Collapse(true)),
				)).Children(func() {
					if p.MaxBodyHeight > 0 {
						ui.ScrollView().Style(style.Of(
							style.Width(style.Fill),
							style.MaxHeight(p.MaxBodyHeight),
						)).Children(p.Children)
						return
					}
					p.Children()
				})
			})
		} else {
			p.Children()
		}
	})
}
