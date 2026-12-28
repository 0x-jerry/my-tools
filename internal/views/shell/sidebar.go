package shell

import (
	"my-tools/internal/components"
)

func sidebar(p Props) {
	m := components.Messages()
	defs := p.App.Registry.Enabled()
	items := []components.NavItemProps{
		{
			Label:    m.NavHome(),
			Icon:     components.LayoutGridCirclesIcon(),
			Selected: func() bool { return p.App.Router.Path() == "/" },
			OnClick:  func() { p.App.Router.Push("/") },
		},
	}
	for _, def := range defs {
		items = append(items, components.NavItemProps{
			Label:    def.Name(),
			Icon:     components.IconByName(def.Icon),
			Selected: func() bool { return p.App.Router.Path() == "/tools/"+def.ID },
			OnClick:  func() { p.App.Router.Push("/tools/" + def.ID) },
		})
	}
	footer := []components.NavItemProps{
		{
			Label:    m.NavSettings(),
			Icon:     components.SettingsIcon(),
			Selected: func() bool { return p.App.Router.Path() == "/settings" },
			OnClick:  func() { p.App.Router.Push("/settings") },
		},
		{
			Label:    m.NavAbout(),
			Icon:     components.InfoIcon(),
			Selected: func() bool { return p.App.Router.Path() == "/about" },
			OnClick:  func() { p.App.Router.Push("/about") },
		},
	}
	components.Sidebar(components.SidebarProps{
		Items:  items,
		Footer: footer,
	})
}
