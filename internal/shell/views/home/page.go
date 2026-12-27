package home

import (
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
	m := components.Messages()
	tools := p.Tools
	components.PageScroll(func() {
		components.PageHeader(components.PageHeaderProps{
			Title:    m.HomeTitle(),
			Subtitle: m.HomeSubtitle(),
			Meta: func() string {
				return m.HomeToolCount(len(tools))
			},
			MetaIcon: components.LayoutGridCirclesIcon(),
		})
		if len(tools) == 0 {
			components.Alert(m.HomeEmpty(), components.AlertInfo)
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
