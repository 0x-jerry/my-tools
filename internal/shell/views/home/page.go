package home

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

// Tool describes one tool card on the home page.
type Tool struct {
	Name    string
	Summary string
	Tags    []string
	Icon    *ui.SVG
	OnOpen  func()
}

// PageProps describes the home page content.
type PageProps struct {
	Tools []Tool
}

// Page renders the home page.
func Page(p PageProps) {
	tools := p.Tools
	components.PageScroll(func() {
		components.PageHeader(components.PageHeaderProps{
			Title:    "首页",
			Subtitle: "选择下面的工具开始使用。所有数据都保存在这台电脑上。",
			Meta: func() string {
				return fmt.Sprintf("%d 个工具", len(tools))
			},
			MetaIcon: components.LayoutGridCirclesIcon(),
		})
		if len(tools) == 0 {
			components.Alert("还没有注册任何工具。", components.AlertInfo)
			return
		}
		components.ToolGrid(func() {
			for _, tool := range tools {
				tool := tool
				components.ToolCard(components.ToolCardProps{
					Name:    tool.Name,
					Summary: tool.Summary,
					Icon:    tool.Icon,
					Tags:    tool.Tags,
					OnOpen:  tool.OnOpen,
				})
			}
		})
	})
}
