package shell

import (
	"my-tools/internal/components"
	"my-tools/internal/tool"
)

func (s *Shell) home() {
	defs := s.registry.List()
	components.Scroll(components.Layout{
		Fill:    true,
		Grow:    true,
		Padding: components.SpaceLarge,
		Gap:     components.SpaceLarge,
	}, func() {
		components.Column(components.Layout{Gap: components.SpaceSmall}, func() {
			components.Text("My Tools", components.TextTitle)
			components.Text("选择下面的工具开始使用。", components.TextMuted)
		})
		if len(defs) == 0 {
			components.Alert("还没有注册任何工具。", components.AlertInfo)
		}
		for _, def := range defs {
			def := def
			s.homeCard(def)
		}
	})
}

func (s *Shell) homeCard(def tool.Definition) {
	components.Card(func() {
		components.Row(components.Layout{Fill: true, Gap: components.SpaceMedium}, func() {
			components.Column(components.Layout{Grow: true, Gap: components.SpaceSmall}, func() {
				components.Text(def.Name, components.TextHeading)
				components.Text(def.Summary, components.TextMuted)
			})
			components.Button(components.ButtonProps{
				Label:   "打开",
				Variant: components.ButtonPrimary,
				OnClick: func() { s.router.Push("/tools/" + def.ID) },
			})
		})
	})
}
