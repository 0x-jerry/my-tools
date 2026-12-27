package shell

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
)

func (s *Shell) sidebar() {
	defs := s.registry.List()
	components.Sidebar(components.SidebarProps{
		Children: func() {
			components.NavItem(components.NavItemProps{
				Label:    "首页",
				Icon:     components.LayoutGridCirclesIcon(),
				Selected: func() bool { return s.router.Path() == "/" },
				OnClick:  func() { s.router.Push("/") },
			})
			for _, def := range defs {
				def := def
				components.NavItem(components.NavItemProps{
					Label:    def.Name,
					Icon:     toolIcon(def),
					Selected: func() bool { return s.router.Path() == "/tools/"+def.ID },
					OnClick:  func() { s.router.Push("/tools/" + def.ID) },
				})
			}
		},
		Footer: func() {
			components.NavItem(components.NavItemProps{
				Label:    "设置",
				Icon:     components.SettingsIcon(),
				Selected: func() bool { return s.router.Path() == "/settings" },
				OnClick:  func() { s.router.Push("/settings") },
			})
			components.NavItem(components.NavItemProps{
				Label:    "关于",
				Icon:     components.InfoIcon(),
				Selected: func() bool { return s.router.Path() == "/about" },
				OnClick:  func() { s.router.Push("/about") },
			})
		},
	})
}

func toolIcon(def tool.Definition) *ui.SVG {
	if def.ID == "vocab" {
		return components.NotebookPenIcon()
	}
	return components.GridIcon()
}
