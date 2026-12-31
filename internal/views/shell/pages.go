package shell

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
	aboutview "my-tools/internal/views/about"
	homeview "my-tools/internal/views/home"
	settingsview "my-tools/internal/views/settings"
)

func page(p Props, r *ui.Route) {
	m := components.Messages()
	switch {
	case r.Match("/"):
		r.Title(m.NavHome())
		home(p)
	case r.Match("/settings"):
		r.Title(m.NavSettings())
		var data *settingsview.DataActions
		if p.Data.Export != nil || p.Data.Import != nil {
			data = &settingsview.DataActions{Export: p.Data.Export, Import: p.Data.Import}
		}
		var startup *settingsview.Startup
		if p.Startup != nil {
			startup = &settingsview.Startup{Enabled: p.Startup.Enabled, Set: p.Startup.Set}
		}
		settingsview.Page(settingsview.PageProps{
			Controller: p.App.Settings,
			Sections:   settingsSections(p.App.Registry),
			Tools:      toolToggles(p.App.Registry, p.App.Settings),
			Startup:    startup,
			Data:       data,
			Restart:    p.Data.Relaunch,
			Section:    func() string { return r.Query("section") },
		})()
	case r.Match("/about"):
		r.Title(m.NavAbout())
		aboutview.About(p.Update)
	case r.Match("/tools/{id}"):
		toolPage(p, r, r.Param("id"))
	default:
		r.Title(m.PageNotFoundTitle())
		notFoundPage(p, m.PageNotFoundTitle(), m.PageNotFoundMessage())
	}
}

func home(p Props) {
	defs := p.App.Registry.Enabled()
	tools := make([]homeview.Tool, 0, len(defs))
	for _, def := range defs {
		var tags []string
		if def.Tags != nil {
			tags = def.Tags()
		}
		tools = append(tools, homeview.Tool{
			Name:    def.Name(),
			Summary: def.Summary(),
			Tags:    tags,
			Icon:    components.IconByName(def.Icon),
			OnOpen:  func() { p.App.Router.Push("/tools/" + def.ID) },
		})
	}
	homeview.Page(homeview.PageProps{Tools: tools})
}

type ctrlHolder struct {
	ctrl tool.Controller
	err  string
}

func loadTool(p Props, id string) *ctrlHolder {
	ctrl, err := p.Tools.Load(id)
	if err != nil {
		return &ctrlHolder{err: err.Error()}
	}
	return &ctrlHolder{ctrl: ctrl}
}

func toolPage(p Props, r *ui.Route, id string) {
	def, ok := p.App.Registry.Lookup(id)
	if !ok {
		m := components.Messages()
		r.Title(m.ToolNotFoundTitle())
		notFoundPage(p, m.ToolNotFoundTitle(), m.ToolNotFoundMessage())
		return
	}
	r.Title(def.Name())
	if !p.App.Registry.IsEnabled(id) {
		disabledToolPage(p, def)
		return
	}
	if def.ContentView == nil {
		noViewPage(p, def)
		return
	}
	holder := ui.NewSignal(loadTool(p, id))
	ui.DynamicOn(holder.Get, func(h *ctrlHolder) {
		if h.err != "" {
			toolErrorPage(p, def, h.err, func() {
				holder.Set(loadTool(p, id))
			})
			return
		}
		view, ok := def.ContentView(h.ctrl, p.Tools.Host)
		if !ok {
			noViewPage(p, def)
			return
		}
		view()
	})
}

func centeredPage(children func()) {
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

func notFoundPage(p Props, title, message string) {
	m := components.Messages()
	centeredPage(func() {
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
				OnClick: func() { p.App.Router.Push("/") },
			})
			components.Spacer()
		})
	})
}

func disabledToolPage(p Props, def tool.Definition) {
	m := components.Messages()
	centeredPage(func() {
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
				OnClick: func() { p.App.Router.Push("/settings") },
			})
			components.Spacer()
		})
	})
}

func noViewPage(p Props, def tool.Definition) {
	m := components.Messages()
	centeredPage(func() {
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
				OnClick: func() { p.App.Router.Push("/") },
			})
			components.Spacer()
		})
	})
}

func toolErrorPage(p Props, def tool.Definition, message string, retry func()) {
	m := components.Messages()
	centeredPage(func() {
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
				OnClick: func() { p.App.Router.Push("/") },
			})
			components.Spacer()
		})
	})
}

func settingsSections(registry *tool.Registry) []settingsview.ToolSection {
	defs := registry.Enabled()
	sections := make([]settingsview.ToolSection, 0, len(defs))
	for _, def := range defs {
		if def.SettingView == nil {
			continue
		}
		sections = append(sections, settingsview.ToolSection{
			ID:    def.ID,
			Label: def.Name,
			View:  def.SettingView,
		})
	}
	return sections
}

func toolToggles(registry *tool.Registry, settings *appsettings.Controller) []settingsview.ToolToggle {
	defs := registry.List()
	toggles := make([]settingsview.ToolToggle, 0, len(defs))
	for _, def := range defs {
		toggles = append(toggles, settingsview.ToolToggle{
			ID:             def.ID,
			Name:           def.Name,
			Summary:        def.Summary,
			Enabled:        ui.NewSignal(!settings.ToolDisabled(def.ID)),
			SessionEnabled: registry.IsEnabled(def.ID),
			OnChange: func(enabled bool) {
				_ = settings.SetToolEnabled(def.ID, enabled)
			},
		})
	}
	return toggles
}
