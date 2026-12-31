package tray

import (
	"encoding/json"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
	"my-tools/tools/input-visualizer/controller"
	"my-tools/tools/input-visualizer/locales"
)

func current(store *appsettings.Controller) controller.Settings {
	if store == nil {
		return controller.Defaults()
	}
	settings, err := controller.ParseSettings(store.ToolSettings(controller.ToolID))
	if err != nil {
		return controller.Defaults()
	}
	return settings
}

func save(store *appsettings.Controller, enabled bool) error {
	if store == nil {
		return nil
	}
	settings := current(store)
	settings.Enabled = enabled
	raw, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	return store.SetToolSettings(controller.ToolID, raw, controller.SettingsModel{}.Normalize)
}

// View renders the input visualizer toggle in the tray section.
func View(host tool.Host) func() {
	return func() {
		var store *appsettings.Controller
		if host != nil {
			store = host.Settings()
		}
		enabled := ui.NewSignal(current(store).Enabled)

		if store != nil {
			unwatch := store.Watch(func() {
				latest := current(store).Enabled
				if latest != enabled.Peek() {
					enabled.Set(latest)
				}
			})
			ui.OnCleanup(func() {
				unwatch()
			})
		}

		ui.DynamicOn(components.SelectedLanguage, func(string) {
			m := locales.In(components.CurrentLocale())
			components.Panel(func() {
				components.Row(components.Layout{
					FillWidth: true,
					Between:   true,
				}, func() {
					components.Row(components.Layout{GapPX: 8}, func() {
						components.Icon(components.IconByName("keyboard"), 22)
						components.Text(m.IvTitle(), components.TextHeading)
					})
					components.Switch(components.SwitchProps{
						Checked:  enabled,
						Label:    m.IvTrayEnableLabel(),
						HideText: true,
						OnChange: func() {
							if err := save(store, enabled.Peek()); err != nil {
								enabled.Set(current(store).Enabled)
							}
						},
					})
				})
			})
		})
	}
}
