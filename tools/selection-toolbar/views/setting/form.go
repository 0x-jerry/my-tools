package setting

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/selection-toolbar/locales"
)

func (st *formState) render(m locales.Messages) {
	components.Column(components.Layout{
		FillWidth: true,
		Gap:       components.SpaceMedium,
	}, func() {
		ui.Show(func() bool { return st.saveErr.Get() != "" }, func() {
			components.Alert(func() string { return st.saveErr.Get() }, components.AlertError)
		})
		ui.Show(func() bool { return st.shortcutErr.Get() != "" }, func() {
			components.Alert(func() string { return st.shortcutErr.Get() }, components.AlertError)
		})
		components.SettingRowCard(components.SettingRowCardProps{
			Title:       m.SelectionToolbarConfigAutoTrigger(),
			Description: m.SelectionToolbarConfigAutoTriggerDescription(),
			Suffix: func() {
				components.Switch(components.SwitchProps{
					Checked:  st.auto,
					Label:    m.SelectionToolbarConfigAutoTrigger(),
					HideText: true,
					OnChange: func() {
						st.ctrl.SetAutoTrigger(st.auto.Peek())
						st.saveTrigger()
					},
				})
			},
		})
		components.SettingRowCard(components.SettingRowCardProps{
			Title:       m.SelectionToolbarConfigListenClipboard(),
			Description: m.SelectionToolbarConfigListenClipboardDescription(),
			Suffix: func() {
				components.Switch(components.SwitchProps{
					Checked:  st.clipboard,
					Label:    m.SelectionToolbarConfigListenClipboard(),
					HideText: true,
					OnChange: func() {
						st.ctrl.SetListenClipboard(st.clipboard.Peek())
						st.saveTrigger()
					},
				})
			},
		})
		components.SettingRowCard(components.SettingRowCardProps{
			Title:       m.SelectionToolbarConfigShortcut(),
			Description: m.SelectionToolbarConfigShortcutRecordingHint(),
			Suffix: func() {
				components.Row(components.Layout{
					Gap: components.SpaceMedium,
				}, func() {
					components.ShortcutRecorder(components.ShortcutRecorderProps{
						Value:       st.shortcut,
						Label:       m.SelectionToolbarConfigShortcutInput(),
						Placeholder: m.SelectionToolbarConfigShortcutPlaceholder(),
						Disabled: func() bool {
							return !st.shortcutEnabled.Get()
						},
						OnChange: func() {
							st.ctrl.SetShortcut(st.shortcut.Peek().Accelerator())
							st.saveTrigger()
						},
					})
					components.Switch(components.SwitchProps{
						Checked:  st.shortcutEnabled,
						Label:    m.SelectionToolbarConfigShortcutEnabled(),
						HideText: true,
						OnChange: func() {
							st.ctrl.SetShortcutEnabled(st.shortcutEnabled.Peek())
							st.saveTrigger()
						},
					})
				})
			},
		})
	})
}
