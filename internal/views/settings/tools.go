package settings

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

// ToolToggle is one tool in the system settings enable list.
type ToolToggle struct {
	ID             string
	Name           func() string
	Summary        func() string
	Enabled        *ui.Signal[bool]
	SessionEnabled bool
	OnChange       func(bool)
}

func toolsChanged(tools []ToolToggle) bool {
	for _, tool := range tools {
		if tool.Enabled.Get() != tool.SessionEnabled {
			return true
		}
	}
	return false
}

func toolsCard(tools []ToolToggle, restart func()) {
	m := components.Messages()
	components.SettingRowCard(components.SettingRowCardProps{
		Title:       m.SettingsToolsHeading(),
		Description: m.SettingsToolsDescription(),
		Suffix: func() {
			components.Button(components.ButtonProps{
				Label:   m.SettingsToolsRestart(),
				Variant: components.ButtonSecondary,
				Disabled: func() bool {
					return restart == nil || !toolsChanged(tools)
				},
				OnClick: func() {
					if restart != nil {
						restart()
					}
				},
			})
		},
		Children: func() {
			components.Row(components.Layout{
				FillWidth: true,
				GapPX:     12,
				Wrap:      true,
			}, func() {
				for _, tool := range tools {
					components.CheckCard(components.CheckCardProps{
						Checked: tool.Enabled,
						Label:   m.SettingsToolEnableLabel(tool.Name()),
						DetailChildren: func() {
							components.Text(tool.Summary(), components.TextMuted)
						},
						DetailBelow: true,
					})
				}
			})
		},
	})
}
