package components

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SidebarProps describes the navigation column.
type SidebarProps struct {
	Children func()
}

// Sidebar renders the left navigation column.
func Sidebar(p SidebarProps) ui.Element {
	t := theme()
	return ui.Column().Style(style.Of(
		style.Width(t.Space(58)),
		style.Height(style.Fill),
		style.Background(style.Palette.Surface),
		style.BorderWidth(0, 0, 0, 1),
		style.BorderColor(style.Palette.Border),
		style.Padding(t.Space(4)),
		style.Gap(t.Space(1)),
	)).Children(func() {
		if p.Children != nil {
			p.Children()
		}
	})
}

// NavItemProps describes one sidebar navigation action.
type NavItemProps struct {
	Label    string
	Glyph    string
	Selected func() bool
	OnClick  func()
}

// NavItem renders a sidebar navigation button.
func NavItem(p NavItemProps) ui.Element {
	t := theme()
	selected := p.Selected
	if selected == nil {
		selected = func() bool { return false }
	}
	el := ui.Button("")
	el.Label(p.Label)
	if p.OnClick != nil {
		el = el.OnClick(p.OnClick)
	}
	el = el.Style(style.Of(
		style.Width(style.Fill),
		style.Justify(style.Start),
		style.PaddingX(t.Space(3)),
		style.PaddingY(t.Space(2)),
		style.MinHeight(t.Space(10)),
		style.Radius(t.Radius),
		style.BorderWidth(1),
		style.Background(style.Palette.Surface),
		style.TextColor(style.Palette.Text),
		style.BorderColor(style.Palette.Surface),
		style.Hover(style.Background(style.Palette.SurfaceHover), style.BorderColor(style.Palette.SurfaceHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed), style.BorderColor(style.Palette.SurfacePressed)),
		style.When(selected,
			style.Background(style.Palette.Accent.Alpha(0.12)),
			style.TextColor(style.Palette.Accent),
			style.BorderColor(style.Palette.Accent.Alpha(0.18)),
		),
	))
	return el.Children(func() {
		ui.Row().Style(style.Of(
			style.Width(style.Fill),
			style.Align(style.Center),
			style.Gap(t.Space(2)),
		)).Children(func() {
			if p.Glyph != "" {
				ui.Text(p.Glyph).Style(style.Of(
					style.Width(t.Space(6)),
					style.FontSize(t.Rem(0.88)),
					style.FontWeight(style.Semibold),
					style.TextAlign(style.Center),
					style.TextColor(style.Palette.TextMuted),
					style.When(selected, style.TextColor(style.Palette.Accent)),
				))
			}
			ui.Text(p.Label).Style(style.Of(
				style.FontSize(t.Rem(0.94)),
				style.FontWeight(style.Medium),
				style.TextColor(style.Palette.Text),
				style.When(selected, style.TextColor(style.Palette.Accent)),
			))
		})
	})
}
