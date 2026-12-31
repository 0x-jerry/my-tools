package tray

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"
)

func current(store tool.Settings) controller.Settings {
	return controller.QuickSettingsCodec().Load(store)
}

func save(store tool.Settings, auto bool) {
	settings := current(store)
	settings.AutoTrigger = auto
	_ = controller.QuickSettingsCodec().Save(store, settings)
}

// View renders the quick toolbar toggles in the tray section.
func View(host tool.Host) func() {
	return func() {
		var store tool.Settings
		if host != nil {
			store = host.Settings()
		}
		initial := current(store)
		auto := ui.NewSignal(initial.AutoTrigger)

		if store != nil {
			unwatch := store.Watch(func() {
				latest := current(store)
				if latest.AutoTrigger != auto.Peek() {
					auto.Set(latest.AutoTrigger)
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
						components.Icon(components.IconByName("toolbar"), 22)
						components.Text(m.SelectionToolbarTitle(), components.TextHeading)
					})
					components.Switch(components.SwitchProps{
						Checked:  auto,
						Label:    m.SelectionToolbarTrayAutoTrigger(),
						HideText: true,
						OnChange: func() {
							save(store, auto.Peek())
						},
					})
				})
			})
		})
	}
}
