package shell

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	aboutview "my-tools/internal/shell/views/about"
	homeview "my-tools/internal/shell/views/home"
	settingsview "my-tools/internal/shell/views/settings"
	"my-tools/internal/tool"
)

func (s *Shell) page(r *ui.Route) {
	m := components.Messages()
	switch {
	case r.Match("/"):
		r.Title(m.NavHome())
		s.home()
	case r.Match("/settings"):
		r.Title(m.NavSettings())
		settingsview.Page(settingsview.PageProps{
			Controller: s.settings,
			Sections:   s.settingsSections(),
			Tools:      s.toolToggles(),
		})()
	case r.Match("/about"):
		r.Title(m.NavAbout())
		aboutview.About()
	case r.Match("/tools/{id}"):
		s.toolPage(r, r.Param("id"))
	default:
		r.Title(m.PageNotFoundTitle())
		s.notFoundPage(m.PageNotFoundTitle(), m.PageNotFoundMessage())
	}
}

func (s *Shell) home() {
	defs := s.registry.Enabled()
	tools := make([]homeview.Tool, 0, len(defs))
	for _, def := range defs {
		def := def
		var tags []string
		if def.Tags != nil {
			tags = def.Tags()
		}
		tools = append(tools, homeview.Tool{
			Name:    def.Name(),
			Summary: def.Summary(),
			Tags:    tags,
			Icon:    components.IconByName(def.Icon),
			OnOpen:  func() { s.router.Push("/tools/" + def.ID) },
		})
	}
	homeview.Page(homeview.PageProps{Tools: tools})
}

func (s *Shell) toolPage(r *ui.Route, id string) {
	def, ok := s.registry.Lookup(id)
	if !ok {
		m := components.Messages()
		r.Title(m.ToolNotFoundTitle())
		s.notFoundPage(m.ToolNotFoundTitle(), m.ToolNotFoundMessage())
		return
	}
	r.Title(def.Name())
	if !s.registry.IsEnabled(id) {
		s.disabledToolPage(def)
		return
	}
	if def.ContentView == nil {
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
		view, ok := def.ContentView(h.ctrl, s.host)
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

func (s *Shell) centeredPage(children func()) {
	components.Column(components.Layout{
		FillWidth:  true,
		FillHeight: true,
		Grow:       true,
		Padding:    components.SpaceLarge,
	}, func() {
		components.Spacer()
		components.Card(children)
		components.Spacer()
	})
}

func (s *Shell) notFoundPage(title, message string) {
	m := components.Messages()
	s.centeredPage(func() {
		components.EmptyState(components.EmptyStateProps{
			Icon:    components.InfoIcon(),
			Title:   title,
			Message: message,
		})
		components.Row(components.Layout{Fill: true, Gap: components.SpaceSmall}, func() {
			components.Spacer()
			components.Button(components.ButtonProps{
				Label:   m.BackHome(),
				Variant: components.ButtonPrimary,
				OnClick: func() { s.router.Push("/") },
			})
			components.Spacer()
		})
	})
}

func (s *Shell) disabledToolPage(def tool.Definition) {
	m := components.Messages()
	s.centeredPage(func() {
		components.EmptyState(components.EmptyStateProps{
			Icon:    components.IconByName(def.Icon),
			Title:   def.Name(),
			Message: m.ToolDisabledMessage(),
		})
		components.Row(components.Layout{Fill: true, Gap: components.SpaceSmall}, func() {
			components.Spacer()
			components.Button(components.ButtonProps{
				Label:   m.GoSettings(),
				Variant: components.ButtonPrimary,
				OnClick: func() { s.router.Push("/settings") },
			})
			components.Spacer()
		})
	})
}

func (s *Shell) noViewPage(def tool.Definition) {
	m := components.Messages()
	s.centeredPage(func() {
		components.EmptyState(components.EmptyStateProps{
			Icon:    components.IconByName(def.Icon),
			Title:   def.Name(),
			Message: def.Summary(),
		})
		components.Alert(m.ToolNoView(), components.AlertInfo)
		components.Row(components.Layout{Fill: true, Gap: components.SpaceSmall}, func() {
			components.Spacer()
			components.Button(components.ButtonProps{
				Label:   m.BackHome(),
				Variant: components.ButtonSecondary,
				OnClick: func() { s.router.Push("/") },
			})
			components.Spacer()
		})
	})
}

func (s *Shell) toolErrorPage(def tool.Definition, message string, retry func()) {
	m := components.Messages()
	s.centeredPage(func() {
		components.EmptyState(components.EmptyStateProps{
			Icon:    components.InfoIcon(),
			Title:   def.Name(),
			Message: m.ToolOpenFailed(message),
		})
		components.Row(components.Layout{Fill: true, Gap: components.SpaceSmall}, func() {
			components.Spacer()
			components.Button(components.ButtonProps{
				Label:   m.Retry(),
				Variant: components.ButtonPrimary,
				OnClick: retry,
			})
			components.Button(components.ButtonProps{
				Label:   m.BackHome(),
				Variant: components.ButtonSecondary,
				OnClick: func() { s.router.Push("/") },
			})
			components.Spacer()
		})
	})
}

func (s *Shell) settingsSections() []settingsview.ToolSection {
	defs := s.registry.Enabled()
	sections := make([]settingsview.ToolSection, 0, len(defs))
	for _, def := range defs {
		if def.SettingView == nil {
			continue
		}
		sections = append(sections, settingsview.ToolSection{
			ID: def.ID,
			Label: func() string {
				return components.Messages().SettingsSectionTool(def.Name())
			},
			View: def.SettingView,
		})
	}
	return sections
}

func (s *Shell) toolToggles() []settingsview.ToolToggle {
	defs := s.registry.List()
	toggles := make([]settingsview.ToolToggle, 0, len(defs))
	for _, def := range defs {
		def := def
		toggles = append(toggles, settingsview.ToolToggle{
			ID:      def.ID,
			Name:    def.Name,
			Summary: def.Summary,
			Enabled: ui.NewSignal(!s.settings.ToolDisabled(def.ID)),
			OnChange: func(enabled bool) {
				_ = s.settings.SetToolEnabled(def.ID, enabled)
			},
		})
	}
	return toggles
}
