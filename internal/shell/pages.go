package shell

import (
	"log"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	aboutview "my-tools/internal/shell/views/about"
	homeview "my-tools/internal/shell/views/home"
	settingsview "my-tools/internal/shell/views/settings"
	vocabview "my-tools/internal/shell/views/vocab"
	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab"
)

type pageBuilder func(tool.Controller, ConfirmFunc, tool.AudioPlayer) (func(), bool)

// pageBuilders maps a tool ID to its UI builder. Adding a new tool page only
// needs an entry here and a folder under internal/shell/views.
var pageBuilders = map[string]pageBuilder{
	"vocab": func(ctrl tool.Controller, confirm ConfirmFunc, audio tool.AudioPlayer) (func(), bool) {
		c, ok := ctrl.(*vocab.Controller)
		if !ok {
			return nil, false
		}
		return vocabview.Vocab(c, confirm, audio), true
	},
}

func (s *Shell) page(r *ui.Route) {
	m := components.Messages()
	switch {
	case r.Match("/"):
		r.Title(m.NavHome())
		s.home()
	case r.Match("/settings"):
		r.Title(m.NavSettings())
		settingsview.Page(s.settings)()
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
	defs := s.registry.List()
	tools := make([]homeview.Tool, 0, len(defs))
	for _, def := range defs {
		def := def
		name, summary, tags := localizedTool(def)
		tools = append(tools, homeview.Tool{
			Name:    name,
			Summary: summary,
			Tags:    tags,
			Icon:    toolIcon(def),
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
	name, _, _ := localizedTool(def)
	r.Title(name)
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
		view, ok := builder(h.ctrl, s.confirm, s.env.Audio)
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
		log.Printf("tool %s: open failed: %v", id, err)
		return &ctrlHolder{err: err.Error()}
	}
	s.mu.Lock()
	s.opened[id] = ctrl
	s.mu.Unlock()
	return &ctrlHolder{ctrl: ctrl}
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

func (s *Shell) noViewPage(def tool.Definition) {
	m := components.Messages()
	name, summary, _ := localizedTool(def)
	s.centeredPage(func() {
		components.EmptyState(components.EmptyStateProps{
			Icon:    toolIcon(def),
			Title:   name,
			Message: summary,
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
	name, _, _ := localizedTool(def)
	s.centeredPage(func() {
		components.EmptyState(components.EmptyStateProps{
			Icon:    components.InfoIcon(),
			Title:   name,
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

func localizedTool(def tool.Definition) (string, string, []string) {
	if def.ID == "vocab" {
		m := components.Messages()
		return m.VocabTitle(), m.VocabSummary(), []string{
			m.VocabTagPronunciation(),
			m.VocabTagDefinitions(),
			m.VocabTagExamples(),
			m.VocabTagDictionaries(),
		}
	}
	return def.Name, def.Summary, def.Tags
}
