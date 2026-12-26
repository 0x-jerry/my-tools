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
		style.Width(t.Space(56)),
		style.Height(style.Fill),
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Padding(t.Space(3)),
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
	Selected func() bool
	OnClick  func()
}

// NavItem renders a sidebar navigation button.
func NavItem(p NavItemProps) ui.Element {
	extra := []style.Attr{
		style.Width(style.Fill),
		style.Justify(style.Start),
		style.Background(style.Palette.Surface),
		style.TextColor(style.Palette.Text),
		style.BorderColor(style.Palette.Surface),
		style.Hover(style.Background(style.Palette.SurfaceHover), style.BorderColor(style.Palette.SurfaceHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed), style.BorderColor(style.Palette.SurfacePressed)),
	}
	if p.Selected != nil {
		extra = append(extra, style.When(p.Selected,
			style.Background(style.Palette.Accent),
			style.TextColor(style.Palette.AccentText),
			style.BorderColor(style.Palette.Accent),
		))
	}
	return buttonElement(ButtonProps{
		Label:   p.Label,
		Variant: ButtonGhost,
		OnClick: p.OnClick,
	}, extra...)
}
