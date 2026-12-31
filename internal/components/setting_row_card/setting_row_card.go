package settingrowcard

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/card"
	"my-tools/internal/components/layout"
	"my-tools/internal/components/text"
)

// Props describes a settings card with a title row and optional content.
type SettingRowCardProps struct {
	Title       string
	Description string
	Suffix      func()
	Children    func()
}

// SettingRowCard renders a settings card with a header row and optional content.
func SettingRowCard(p SettingRowCardProps) ui.Element {
	return card.Card(func() {
		layout.Row(layout.Layout{
			FillWidth: true,
			Gap:       layout.SpaceLarge,
		}, func() {
			layout.Column(layout.Layout{
				Grow: true,
				Gap:  layout.SpaceSmall,
			}, func() {
				if p.Title != "" {
					text.Text(p.Title, text.TextHeading)
				}
				if p.Description != "" {
					text.Text(p.Description, text.TextMuted)
				}
			})
			if p.Suffix != nil {
				layout.Column(layout.Layout{
					Gap: layout.SpaceSmall,
				}, p.Suffix)
			}
		})
		if p.Children != nil {
			p.Children()
		}
	})
}
