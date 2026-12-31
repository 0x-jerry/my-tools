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
		st.whitelistCard(m)
	})
}
