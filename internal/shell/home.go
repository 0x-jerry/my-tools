package shell

import (
	"fmt"

	"my-tools/internal/components"
)

func (s *Shell) home() {
	defs := s.registry.List()
	components.PageScroll(func() {
		components.PageHeader(components.PageHeaderProps{
			Title:    "首页",
			Subtitle: "选择下面的工具开始使用。所有数据都保存在这台电脑上。",
			Meta: func() string {
				return fmt.Sprintf("%d 个工具", len(defs))
			},
			MetaIcon: components.GridIcon(),
		})
		if len(defs) == 0 {
			components.Alert("还没有注册任何工具。", components.AlertInfo)
			return
		}
		components.ToolGrid(func() {
			for _, def := range defs {
				def := def
				components.ToolCard(components.ToolCardProps{
					Name:    def.Name,
					Summary: def.Summary,
					Icon:    toolIcon(def),
					Tags:    def.Tags,
					OnOpen: func() {
						s.router.Push("/tools/" + def.ID)
					},
				})
			}
		})
	})
}
