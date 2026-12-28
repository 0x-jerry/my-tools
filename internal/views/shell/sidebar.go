package shell

import (
	"my-tools/internal/components"
)

func sidebar(p Props) {
	m := components.Messages()
	defs := p.Registry.Enabled()
	items := []components.NavItemProps{
		{
			Label:    m.NavHome(),
			Icon:     components.LayoutGridCirclesIcon(),
			Selected: func() bool { return p.Router.Path() == "/" },
			OnClick:  func() { p.Router.Push("/") },
		},
	}
	for _, def := range defs {
		items = append(items, components.NavItemProps{
			Label:    def.Name(),
			Icon:     components.IconByName(def.Icon),
			Selected: func() bool { return p.Router.Path() == "/tools/"+def.ID },
			OnClick:  func() { p.Router.Push("/tools/" + def.ID) },
		})
	}
	footer := []components.NavItemProps{
		{
			Label:    m.NavSettings(),
			Icon:     components.SettingsIcon(),
			Selected: func() bool { return p.Router.Path() == "/settings" },
			OnClick:  func() { p.Router.Push("/settings") },
		},
		{
			Label:    m.NavAbout(),
			Icon:     components.InfoIcon(),
			Selected: func() bool { return p.Router.Path() == "/about" },
			OnClick:  func() { p.Router.Push("/about") },
		},
	}
	components.Sidebar(components.SidebarProps{
		Items:  items,
		Footer: footer,
	})
}
