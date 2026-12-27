package sidebar

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	animatedicon "my-tools/internal/components/animated_icon"
	"my-tools/internal/components/theme"
)

// SidebarProps describes the navigation column.
type SidebarProps struct {
	Children func()
	Footer   func()
}

// Sidebar renders the left navigation column.
func Sidebar(p SidebarProps) ui.Element {
	return ui.Column().Style(style.Of(
		style.Width(theme.SidebarWidth),
		style.Height(style.Fill),
		style.Background(style.Transparent),
		style.Padding(12, 10, 10, 10),
		style.Gap(6),
	)).Children(func() {
		if p.Children != nil {
			p.Children()
		}
		ui.Box().Style(style.Grow(1))
		if p.Footer != nil {
			p.Footer()
		}
	})
}

// NavItemProps describes one sidebar navigation action.
type NavItemProps struct {
	Label    string
	Glyph    string
	Icon     *ui.SVG
	Selected func() bool
	OnClick  func()
}

// NavItem renders a sidebar navigation button.
func NavItem(p NavItemProps) ui.Element {
	t := theme.T()
	selected := p.Selected
	if selected == nil {
		selected = func() bool { return false }
	}
	el := ui.Button("").Group()
	var hovered *ui.Signal[bool]
	if p.Icon != nil {
		hovered = ui.NewSignal(false)
		el = el.OnHover(hovered.Set)
	}
	el.Label(p.Label)
	if p.OnClick != nil {
		el = el.OnClick(p.OnClick)
	}
	el = el.Style(style.Of(
		style.Width(style.Fill),
		style.Height(34),
		style.Justify(style.Start),
		style.Align(style.Center),
		style.PaddingX(10),
		style.Radius(t.Radius),
		style.BorderWidth(0, 0, 0, 3),
		style.BorderColor(style.Transparent),
		style.Background(style.Transparent),
		style.TextColor(style.Palette.TextMuted),
		style.FontSize(13),
		style.FontWeight(style.Medium),
		style.Gap(10),
		style.Hover(style.Background(style.Palette.Accent.Alpha(0.10)), style.TextColor(style.Palette.Text)),
		style.Pressed(style.Background(style.Palette.SurfacePressed), style.TextColor(style.Palette.Text)),
		style.When(selected,
			style.Background(style.Palette.Surface),
			style.TextColor(style.Palette.Text),
			style.BorderColor(style.Palette.Accent),
		),
	))
	return el.Children(func() {
		if p.Icon != nil {
			animatedicon.AnimatedIcon(animatedicon.Props{
				Icon:    p.Icon,
				Size:    20,
				Hovered: hovered.Get,
			})
		} else if p.Glyph != "" {
			ui.Text(p.Glyph).Style(style.Of(
				style.Width(20),
				style.FontSize(13),
				style.FontWeight(style.Semibold),
				style.TextAlign(style.Center),
				style.TextColor(style.Palette.TextMuted),
				style.When(selected, style.TextColor(style.Palette.Text)),
			))
		}
		ui.Text(p.Label).Style(style.Of(
			style.FontSize(13),
			style.FontWeight(style.Medium),
			style.TextColor(style.Palette.TextMuted),
			style.When(selected, style.TextColor(style.Palette.Text)),
		))
	})
}
