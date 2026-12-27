package sidebar

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	animatedicon "my-tools/internal/components/animated_icon"
	"my-tools/internal/components/language"
	"my-tools/internal/components/theme"
)

// SidebarProps describes the navigation column.
type SidebarProps struct {
	Header func()
	Items  []NavItemProps
	Footer []NavItemProps
}

type navEntry struct {
	el       ui.Element
	selected func() bool
}

// Sidebar renders the left navigation column.
func Sidebar(p SidebarProps) ui.Element {
	t := theme.T()
	slideX := ui.NewAnimated(0, ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond}})
	slideY := ui.NewAnimated(0, ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond}})
	slideW := ui.NewSignal(float32(0))
	slideH := ui.NewSignal(float32(0))
	slideShown := ui.NewSignal(false)
	var entries []navEntry

	root := ui.Column().Style(style.Of(
		style.Position(style.Relative),
		style.Width(theme.SidebarWidth),
		style.Height(style.Fill),
		style.Background(style.Transparent),
		style.Padding(12, 10, 10, 10),
		style.Gap(6),
	))
	root.Children(func() {
		ui.Box().Label(language.M().SidebarSelectedBg()).AccessHidden(true).IgnoreInput(true).Style(style.Of(
			style.Position(style.Absolute),
			style.Left(0),
			style.Top(0),
			style.Background(theme.SidebarSlider()),
			style.Radius(t.Radius),
			style.Dynamic(func() style.Attr {
				opacity := float32(0)
				if slideShown.Get() {
					opacity = 1
				}
				return style.Of(
					style.Width(slideW.Get()),
					style.Height(slideH.Get()),
					style.Opacity(opacity),
				)
			}),
			ui.LivePose(ui.AnimatedPose{X: slideX, Y: slideY}),
		)).Children(func() {
			ui.Box().Label(language.M().SidebarSelectedMark()).IgnoreInput(true).AccessHidden(true).Style(style.Of(
				style.Position(style.Absolute),
				style.Left(0),
				style.Top(10),
				style.Width(3),
				style.Height(16),
				style.Radius(2),
				style.Background(theme.SidebarIndicator()),
			))
		})
		if p.Header != nil {
			p.Header()
		}
		for _, item := range p.Items {
			item := item
			entries = append(entries, navEntry{el: NavItem(item), selected: item.Selected})
		}
		ui.Box().Style(style.Grow(1))
		for _, item := range p.Footer {
			item := item
			entries = append(entries, navEntry{el: NavItem(item), selected: item.Selected})
		}
	})

	first := true
	ui.AfterFrame(func() {
		if len(entries) == 0 {
			if slideShown.Peek() {
				slideShown.Set(false)
			}
			return
		}
		rootRect := root.LayoutBounds()
		if rootRect.W <= 0 || rootRect.H <= 0 {
			return
		}
		var active *navEntry
		for i := range entries {
			entry := &entries[i]
			if !entry.el.Valid() {
				continue
			}
			if entry.selected != nil && entry.selected() {
				active = entry
				break
			}
		}
		if active == nil {
			if slideShown.Peek() {
				slideShown.Set(false)
			}
			return
		}
		box := active.el.LayoutBounds()
		if box.W <= 0 || box.H <= 0 {
			return
		}
		x, y := box.X-rootRect.X, box.Y-rootRect.Y
		if slideW.Peek() != box.W {
			slideW.Set(box.W)
		}
		if slideH.Peek() != box.H {
			slideH.Set(box.H)
		}
		if !slideShown.Peek() {
			slideShown.Set(true)
		}
		if first {
			slideX.Jump(x)
			slideY.Jump(y)
			first = false
			return
		}
		if slideX.Target() != x {
			slideX.Set(x)
		}
		if slideY.Target() != y {
			slideY.Set(y)
		}
	})
	return root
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
		style.Height(36),
		style.Justify(style.Start),
		style.Align(style.Center),
		style.PaddingX(10),
		style.Radius(t.Radius),
		style.BorderWidth(0),
		style.Background(style.Transparent),
		style.TextColor(style.Palette.TextMuted),
		style.FontSize(theme.TextSize(13)),
		style.FontWeight(style.Medium),
		style.Gap(10),
		style.Hover(style.Background(theme.SidebarSlider()), style.TextColor(style.Palette.Text)),
		style.Pressed(style.Background(theme.SidebarActive()), style.TextColor(style.Palette.Text)),
		style.When(selected, style.Hover(), style.Pressed(), style.TextColor(style.Palette.Text)),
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
				style.FontSize(theme.TextSize(13)),
				style.TextAlign(style.Center),
				style.TextColor(style.Palette.TextMuted),
				style.When(selected, style.TextColor(style.Palette.Text)),
			))
		}
		ui.Text(p.Label).Style(style.Of(
			style.FontSize(theme.TextSize(13)),
			style.FontWeight(style.Medium),
			style.TextColor(style.Palette.TextMuted),
			style.When(selected, style.TextColor(style.Palette.Text)),
		))
	})
}
