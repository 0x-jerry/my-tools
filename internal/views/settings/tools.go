package settings

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

// ToolToggle is one tool in the system settings enable list.
type ToolToggle struct {
	ID       string
	Name     func() string
	Summary  func() string
	Enabled  *ui.Signal[bool]
	OnChange func(bool)
}

func toolsCard(tools []ToolToggle) {
	m := components.Messages()
	components.SettingRowCard(components.SettingRowCardProps{
		Title:       m.SettingsToolsHeading(),
		Description: m.SettingsToolsDescription(),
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
