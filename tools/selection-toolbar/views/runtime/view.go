package runtime

import (
	"log"
	"strings"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/selection-toolbar/locales"
)

func firstGlyph(label string) string {
	label = strings.TrimSpace(label)
	for _, r := range label {
		return string(r)
	}
	return "?"
}

func (r *Runtime) render() {
	log.Printf("selection-toolbar: toolbar view render")
	components.Install(ui.Current())
	state := r.state

	ui.Shortcut(0, ui.KeyEscape, r.hide)
	ui.Shortcut(0, ui.KeyRight, func() { state.Move(1) })
	ui.Shortcut(0, ui.KeyDown, func() { state.Move(1) })
	ui.Shortcut(0, ui.KeyLeft, func() { state.Move(-1) })
	ui.Shortcut(0, ui.KeyUp, func() { state.Move(-1) })
	ui.Shortcut(0, ui.KeyEnter, func() { state.Open(selectedIndex(state)) })
	for i := range 9 {
		index := i
		ui.Shortcut(0, ui.Key1+ui.Key(index), func() { state.Open(index) })
	}

	ui.DynamicOn(components.SelectedLanguage, func(current string) {
		r.locale = current
		m := locales.In(current)
		ui.DynamicOn(state.version.Get, func(int) {
			items, index, message := state.Snapshot()
			components.ToolbarSurface(func() {
				components.ToolbarPanel(func() {
					if len(items) == 0 {
						components.ToolbarMessage(m.SelectionToolbarToolbarEmpty())
						return
					}
					for i, item := range items {
						if i > 0 {
							components.ToolbarDivider()
						}
						var icon *ui.SVG
						glyph := ""
						if item.Icon != "" && components.IconExists(item.Icon) {
							icon = components.IconByName(item.Icon)
						} else {
							glyph = firstGlyph(item.Label)
						}
						current := i
						components.ToolbarItem(components.ToolbarItemProps{
							Label:       item.Label,
							Description: item.Description,
							Icon:        icon,
							Glyph:       glyph,
							Selected:    i == index,
							OnClick:     func() { state.Open(current) },
						})
					}
				})
				if message != "" {
					components.ToolbarErrorBar(message)
				}
			})
		})
	})
}

func selectedIndex(state *State) int {
	_, index, _ := state.Snapshot()
	return index
}
