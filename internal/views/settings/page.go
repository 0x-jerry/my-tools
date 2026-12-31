package settings

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
)

// ToolSection is a tool-owned settings section on the settings page.
type ToolSection struct {
	ID    string
	Label func() string
	View  func(tool.Settings) func()
}

// PageProps describes the settings page content.
type PageProps struct {
	Controller *appsettings.Controller
	Sections   []ToolSection
	Tools      []ToolToggle
	Startup    *Startup
	Data       *DataActions
	Restart    func()
	Section    func() string
}

func Page(p PageProps) func() {
	ctrl := p.Controller
	sections := p.Sections
	tools := p.Tools
	components.SelectLanguage(string(ctrl.Language()))
	return func() {
		prefs := newPreferenceSignals(ctrl)
		message := ui.NewSignal(ctrl.Message())
		startup := ui.NewSignal(startupInitialValue(p.Startup))
		startupError := ui.NewSignal("")
		dataSuccess := ui.NewSignal("")
		dataError := ui.NewSignal("")
		dataBusy := ui.NewSignal(false)
		initialSection := "system"
		if p.Section != nil {
			initialSection = resolveSection(sections, ui.Untrack(p.Section))
		}
		section := ui.NewSignal(initialSection)
		if p.Section != nil {
			ui.Watch(p.Section, func(next, _ string) {
				section.Set(resolveSection(sections, next))
			})
		}
		unwatch := ctrl.Watch(func() {
			prefs.sync(ctrl, tools)
			components.SetSignal(message, ctrl.Message())
		})
		ui.OnCleanup(unwatch)
		prefs.bind(ctrl)
		if p.Startup != nil && p.Startup.Set != nil {
			current := startup.Peek()
			ui.Watch(startup.Get, func(value, _ bool) {
				if value == current {
					return
				}
				if err := p.Startup.Set(value); err != nil {
					startupError.Set(err.Error())
					startup.Set(current)
					return
				}
				current = value
				startupError.Set("")
			})
		}
		for _, toolItem := range tools {
			ui.Watch(toolItem.Enabled.Get, func(value, _ bool) {
				if ctrl.ToolDisabled(toolItem.ID) == !value {
					return
				}
				if toolItem.OnChange != nil {
					toolItem.OnChange(value)
				}
			})
		}
		ui.DynamicOn(components.SelectedLanguage, func(string) {
			m := components.Messages()
			components.Page(func() {
				var actions func()
				if len(sections) > 0 {
					actions = func() {
						options := []components.SegmentedOption{
							{Value: "system", Label: m.SettingsSectionSystem()},
						}
						for _, toolSection := range sections {
							label := toolSection.ID
							if toolSection.Label != nil {
								label = toolSection.Label()
							}
							options = append(options, components.SegmentedOption{
								Value: toolSection.ID,
								Label: label,
							})
						}
						components.Segmented(components.SegmentedProps{
							Value:   section,
							Label:   m.SettingsSectionLabel(),
							Options: options,
						})
					}
				}
				components.PageHeader(components.PageHeaderProps{
					Title:    m.SettingsTitle(),
					Subtitle: m.SettingsSubtitle(),
					Actions:  actions,
				})
				components.Scroll(components.Layout{PadRight: 14}, func() {
					components.Column(components.Layout{
						FillWidth: true,
						Gap:       components.SpaceMedium,
					}, func() {
						ui.Show(func() bool { return section.Get() == "system" }, func() {
							systemSettings{
								tools:        tools,
								restart:      p.Restart,
								prefs:        prefs,
								startup:      p.Startup,
								startupValue: startup,
								startupError: startupError,
								data:         p.Data,
								dataSuccess:  dataSuccess,
								dataError:    dataError,
								dataBusy:     dataBusy,
							}.render()
						})
						for _, toolSection := range sections {
							ui.Show(func() bool { return section.Get() == toolSection.ID }, func() {
								toolSection.View(ctrl)()
							})
						}
						ui.Show(func() bool { return message.Get() != "" }, func() {
							components.Alert(func() string { return message.Get() }, components.AlertError)
						})
					})
				})
			})
		})
	}
}

func resolveSection(sections []ToolSection, id string) string {
	for _, section := range sections {
		if section.ID == id {
			return id
		}
	}
	return "system"
}
