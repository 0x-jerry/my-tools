package content

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

func centeredEmpty(icon *ui.SVG, title, message string) {
	components.Column(components.Layout{
		FillWidth: true, FillHeight: true, Grow: true,
	}, func() {
		components.Spacer()
		components.EmptyState(components.EmptyStateProps{Icon: icon, Title: title, Message: message})
		components.Spacer()
	})
}
