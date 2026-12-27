package shell

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
)

func (s *Shell) sidebar() {
	m := components.Messages()
	defs := s.registry.List()
	items := []components.NavItemProps{
		{
			Label:    m.NavHome(),
			Icon:     components.LayoutGridCirclesIcon(),
			Selected: func() bool { return s.router.Path() == "/" },
			OnClick:  func() { s.router.Push("/") },
		},
	}
	for _, def := range defs {
		def := def
		name, _, _ := localizedTool(def)
		items = append(items, components.NavItemProps{
			Label:    name,
			Icon:     toolIcon(def),
			Selected: func() bool { return s.router.Path() == "/tools/"+def.ID },
			OnClick:  func() { s.router.Push("/tools/" + def.ID) },
		})
	}
	footer := []components.NavItemProps{
		{
			Label:    m.NavSettings(),
			Icon:     components.SettingsIcon(),
			Selected: func() bool { return s.router.Path() == "/settings" },
			OnClick:  func() { s.router.Push("/settings") },
		},
		{
			Label:    m.NavAbout(),
			Icon:     components.InfoIcon(),
			Selected: func() bool { return s.router.Path() == "/about" },
			OnClick:  func() { s.router.Push("/about") },
		},
	}
	components.Sidebar(components.SidebarProps{
		Items:  items,
		Footer: footer,
	})
}

func toolIcon(def tool.Definition) *ui.SVG {
	if def.ID == "vocab" {
		return components.NotebookPenIcon()
	}
	return components.GridIcon()
}
