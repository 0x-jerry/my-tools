package tray

import (
	"log"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"
)

func current(store *appsettings.Controller) controller.Settings {
	if store == nil {
		return controller.Defaults()
	}
	settings, err := controller.ParseQuickSettings(store.ToolSettings(controller.ToolID))
	if err != nil {
		return controller.Defaults()
	}
	return settings
}

func save(store *appsettings.Controller, auto, clipboard bool) {
	if store == nil {
		return
	}
	settings := current(store)
	settings.AutoTrigger = auto
	settings.ListenClipboard = clipboard
	raw := controller.MarshalQuickSettings(settings)
	_ = store.SetToolSettings(controller.ToolID, raw, controller.QuickSettingsModel{}.Normalize)
}

// View renders the quick toolbar toggles in the tray section.
func View(host tool.Host) func() {
	return func() {
		var store *appsettings.Controller
		if host != nil {
			store = host.Settings()
		}
		initial := current(store)
		auto := ui.NewSignal(initial.AutoTrigger)
		clipboard := ui.NewSignal(initial.ListenClipboard)

		if store != nil {
			log.Printf("selection-toolbar: tray view subscribe settings")
			unwatch := store.Watch(func() {
				log.Printf("selection-toolbar: tray view settings changed")
				latest := current(store)
				if latest.AutoTrigger != auto.Peek() {
					auto.Set(latest.AutoTrigger)
				}
				if latest.ListenClipboard != clipboard.Peek() {
					clipboard.Set(latest.ListenClipboard)
				}
			})
			ui.OnCleanup(func() {
				log.Printf("selection-toolbar: tray view cleanup")
				unwatch()
			})
		}

		ui.DynamicOn(components.SelectedLanguage, func(string) {
			m := locales.In(components.CurrentLocale())
			components.Panel(func() {
				components.Row(components.Layout{
					FillWidth: true,
				}, func() {
					components.Icon(components.IconByName("text-cursor"), 22)
					components.Text(m.SelectionToolbarTitle(), components.TextHeading)
				})
				components.Switch(components.SwitchProps{
					Checked: auto,
					Label:   m.SelectionToolbarTrayAutoTrigger(),
					OnChange: func() {
						save(store, auto.Peek(), clipboard.Peek())
					},
				})
				components.Switch(components.SwitchProps{
					Checked: clipboard,
					Label:   m.SelectionToolbarTrayListenClipboard(),
					OnChange: func() {
						save(store, auto.Peek(), clipboard.Peek())
					},
				})
			})
		})
	}
}
