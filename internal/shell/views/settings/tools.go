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
	components.Column(components.Layout{
		FillWidth: true,
		Gap:       components.SpaceMedium,
	}, func() {
		components.Column(components.Layout{
			FillWidth: true,
			Gap:       components.SpaceSmall,
		}, func() {
			components.Text(m.SettingsToolsHeading(), components.TextHeading)
			components.Text(m.SettingsToolsDescription(), components.TextMuted)
		})
		components.Row(components.Layout{
			FillWidth: true,
			GapPX:     12,
			Wrap:      true,
		}, func() {
			for _, tool := range tools {
				tool := tool
				components.CheckCard(components.CheckCardProps{
					Checked: tool.Enabled,
					Label:   m.SettingsToolEnableLabel(tool.Name()),
					DetailChildren: func() {
						components.Text(tool.Summary(), components.TextMuted)
					},
				})
			}
		})
	})
}
