package shell

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/shell/views"
	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab"
)

type pageBuilder func(tool.Controller, ConfirmFunc) (func(), bool)

// pageBuilders maps a tool ID to its UI builder. Adding a new tool page only
// needs an entry here and a view in internal/shell/views.
var pageBuilders = map[string]pageBuilder{
	"vocab": func(ctrl tool.Controller, confirm ConfirmFunc) (func(), bool) {
		c, ok := ctrl.(*vocab.Controller)
		if !ok {
			return nil, false
		}
		return views.Vocab(c, confirm), true
	},
}

func (s *Shell) view() {
	c := ui.Current()
	components.Install(c)
	components.Screen(func() {
		components.Row(components.Layout{Fill: true, Grow: true}, func() {
			s.sidebar()
			components.Column(components.Layout{Fill: true, Grow: true}, func() {
				s.router.View(func(r *ui.Route) {
					s.page(r)
				})
			})
		})
	})
}

func (s *Shell) sidebar() {
	defs := s.registry.List()
	components.Sidebar(components.SidebarProps{Children: func() {
		components.Brand(components.BrandProps{
			Mark:     "MT",
			Title:    "My Tools",
			Subtitle: "本机工具",
		})
		components.Divider()
		components.Text("导航", components.TextOverline)
		components.NavItem(components.NavItemProps{
			Label:    "首页",
			Glyph:    "⌂",
			Selected: func() bool { return s.router.Path() == "/" },
			OnClick:  func() { s.router.Push("/") },
		})
		for _, def := range defs {
			def := def
			components.NavItem(components.NavItemProps{
				Label:    def.Name,
				Glyph:    toolGlyph(def),
				Selected: func() bool { return s.router.Path() == "/tools/"+def.ID },
				OnClick:  func() { s.router.Push("/tools/" + def.ID) },
			})
		}
		components.Spacer()
		components.Row(components.Layout{Gap: components.SpaceSmall}, func() {
			components.Badge("数据保存在本机", components.BadgeSuccess)
		})
	}})
}

func (s *Shell) page(r *ui.Route) {
	switch {
	case r.Match("/"):
		r.Title("首页")
		s.home()
	case r.Match("/tools/{id}"):
		s.toolPage(r, r.Param("id"))
	default:
		r.Title("页面不存在")
		s.notFoundPage("页面不存在", "没有找到这个页面。")
	}
}

func (s *Shell) toolPage(r *ui.Route, id string) {
	def, ok := s.registry.Lookup(id)
	if !ok {
		r.Title("工具不存在")
		s.notFoundPage("工具不存在", "没有找到这个工具。")
		return
	}
	r.Title(def.Name)
	if _, ok := pageBuilders[id]; !ok {
		s.noViewPage(def)
		return
	}
	holder := ui.NewSignal(s.loadTool(id))
	ui.DynamicOn(holder.Get, func(h *ctrlHolder) {
		if h.err != "" {
			s.toolErrorPage(def, h.err, func() {
				holder.Set(s.loadTool(id))
			})
			return
		}
		builder, ok := pageBuilders[id]
		if !ok {
			s.noViewPage(def)
			return
		}
		view, ok := builder(h.ctrl, s.confirm)
		if !ok {
			s.noViewPage(def)
			return
		}
		view()
	})
}

type ctrlHolder struct {
	ctrl tool.Controller
	err  string
}

func (s *Shell) loadTool(id string) *ctrlHolder {
	ctrl, err := s.registry.Open(s.env.Ctx, id, s.env)
	if err != nil {
		return &ctrlHolder{err: err.Error()}
	}
	s.mu.Lock()
	s.opened[id] = ctrl
	s.mu.Unlock()
	return &ctrlHolder{ctrl: ctrl}
}

func (s *Shell) centeredPage(children func()) {
	components.Column(components.Layout{
		Fill:    true,
		Grow:    true,
		Padding: components.SpaceLarge,
	}, func() {
		components.Spacer()
		components.Card(children)
		components.Spacer()
	})
}

func (s *Shell) notFoundPage(title, message string) {
	s.centeredPage(func() {
		components.EmptyState(components.EmptyStateProps{
			Glyph:   "?",
			Title:   title,
			Message: message,
		})
		components.Row(components.Layout{Fill: true, Gap: components.SpaceSmall}, func() {
			components.Spacer()
			components.Button(components.ButtonProps{
				Label:   "回首页",
				Variant: components.ButtonPrimary,
				OnClick: func() { s.router.Push("/") },
			})
			components.Spacer()
		})
	})
}

func (s *Shell) noViewPage(def tool.Definition) {
	s.centeredPage(func() {
		components.EmptyState(components.EmptyStateProps{
			Glyph:   toolGlyph(def),
			Title:   def.Name,
			Message: def.Summary,
		})
		components.Alert("工具没有界面", components.AlertInfo)
		components.Row(components.Layout{Fill: true, Gap: components.SpaceSmall}, func() {
			components.Spacer()
			components.Button(components.ButtonProps{
				Label:   "回首页",
				Variant: components.ButtonSecondary,
				OnClick: func() { s.router.Push("/") },
			})
			components.Spacer()
		})
	})
}

func (s *Shell) toolErrorPage(def tool.Definition, message string, retry func()) {
	s.centeredPage(func() {
		components.EmptyState(components.EmptyStateProps{
			Glyph:   "!",
			Title:   def.Name,
			Message: "打开失败：" + message,
		})
		components.Row(components.Layout{Fill: true, Gap: components.SpaceSmall}, func() {
			components.Spacer()
			components.Button(components.ButtonProps{
				Label:   "重试",
				Variant: components.ButtonPrimary,
				OnClick: retry,
			})
			components.Button(components.ButtonProps{
				Label:   "回首页",
				Variant: components.ButtonSecondary,
				OnClick: func() { s.router.Push("/") },
			})
			components.Spacer()
		})
	})
}
