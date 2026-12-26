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
		components.Hero(components.HeroProps{
			Mark:     "MT",
			Eyebrow:  "MY TOOLS",
			Title:    "你的本机工具箱",
			Subtitle: "选择下面的工具开始使用。所有数据都保存在这台电脑上。",
		})
		if len(defs) == 0 {
			components.Alert("还没有注册任何工具。", components.AlertInfo)
			return
		}
		components.Column(components.Layout{Gap: components.SpaceSmall}, func() {
			components.Text("工具", components.TextOverline)
			for _, def := range defs {
				def := def
				s.homeCard(def)
			}
		})
	})
}

func (s *Shell) homeCard(def tool.Definition) {
	components.Card(func() {
		components.Row(components.Layout{Fill: true, Gap: components.SpaceMedium}, func() {
			components.GlyphBadge(toolGlyph(def), 0)
			components.Column(components.Layout{Grow: true, Gap: components.SpaceSmall}, func() {
				components.Row(components.Layout{Gap: components.SpaceSmall}, func() {
					components.Text(def.Name, components.TextHeading)
					components.Badge("内置", components.BadgeNeutral)
				})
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

func toolGlyph(def tool.Definition) string {
	if def.ID == "vocab" {
		return "Aa"
	}
	for _, r := range def.Name {
		return string(r)
	}
	return "•"
}
