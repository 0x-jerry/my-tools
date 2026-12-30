package settings

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

// Startup reads and updates the system launch-at-login setting.
type Startup struct {
	Enabled func() bool
	Set     func(bool) error
}

func startupInitialValue(startup *Startup) bool {
	if startup == nil || startup.Enabled == nil {
		return false
	}
	return startup.Enabled()
}

func startupRow(enabled *ui.Signal[bool]) {
	m := components.Messages()
	components.SettingRowCard(components.SettingRowCardProps{
		Title:       m.SettingsStartupHeading(),
		Description: m.SettingsStartupDescription(),
		Suffix: func() {
			components.Switch(components.SwitchProps{
				Checked:  enabled,
				Label:    m.SettingsStartupHeading(),
				HideText: true,
			})
		},
	})
}
