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

type loadedTool struct {
	ctrl tool.Controller
	err  string
}

func loadTool(p Props, id string) *loadedTool {
	ctrl, err := p.Tools.Load(id)
	if err != nil {
		return &loadedTool{err: err.Error()}
	}
	return &loadedTool{ctrl: ctrl}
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
	ui.DynamicOn(holder.Get, func(h *loadedTool) {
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

type pageAction struct {
	label   string
	variant components.ButtonVariant
	onClick func()
}

func centeredState(icon *ui.SVG, title, message, alert string, actions ...pageAction) {
	centeredPage(func() {
		components.EmptyState(components.EmptyStateProps{
			Icon:    icon,
			Title:   title,
			Message: message,
		})
		if alert != "" {
			components.Alert(alert, components.AlertInfo)
		}
		components.Row(components.Layout{Fill: true, Gap: components.SpaceSmall}, func() {
			components.Spacer()
			for _, action := range actions {
				components.Button(components.ButtonProps{
					Label:   action.label,
					Variant: action.variant,
					OnClick: action.onClick,
				})
			}
			components.Spacer()
		})
	})
}

func notFoundPage(p Props, title, message string) {
	m := components.Messages()
	centeredState(components.InfoIcon(), title, message, "", pageAction{
		label:   m.BackHome(),
		variant: components.ButtonPrimary,
		onClick: func() { p.App.Router.Push("/") },
	})
}

func disabledToolPage(p Props, def tool.Definition) {
	m := components.Messages()
	centeredState(components.IconByName(def.Icon), def.Name(), m.ToolDisabledMessage(), "", pageAction{
		label:   m.GoSettings(),
		variant: components.ButtonPrimary,
		onClick: func() { p.App.Router.Push("/settings") },
	})
}

func noViewPage(p Props, def tool.Definition) {
	m := components.Messages()
	centeredState(components.IconByName(def.Icon), def.Name(), def.Summary(), m.ToolNoView(), pageAction{
		label:   m.BackHome(),
		variant: components.ButtonSecondary,
		onClick: func() { p.App.Router.Push("/") },
	})
}

func toolErrorPage(p Props, def tool.Definition, message string, retry func()) {
	m := components.Messages()
	centeredState(components.InfoIcon(), def.Name(), m.ToolOpenFailed(message), "",
		pageAction{label: m.Retry(), variant: components.ButtonPrimary, onClick: retry},
		pageAction{label: m.BackHome(), variant: components.ButtonSecondary, onClick: func() { p.App.Router.Push("/") }},
	)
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
