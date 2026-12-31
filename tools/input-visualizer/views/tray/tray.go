package tray

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/input-visualizer/controller"
	"my-tools/tools/input-visualizer/locales"
)

func current(store tool.Settings) controller.Settings {
	return controller.SettingsCodec().Load(store)
}

func save(store tool.Settings, enabled bool) error {
	settings := current(store)
	settings.Enabled = enabled
	return controller.SettingsCodec().Save(store, settings)
}

// View renders the input visualizer toggle in the tray section.
func View(host tool.Host) func() {
	return func() {
		var store tool.Settings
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
