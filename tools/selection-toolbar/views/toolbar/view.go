package toolbar

import (
	"log"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/selection-toolbar/locales"
)

// DisplayItem is one resolved toolbar button.
type DisplayItem struct {
	Label       string
	Description string
	Icon        string
	Action      string
	Config      []byte
}

// ViewState is the runtime state the floating toolbar renders.
type ViewState interface {
	Version() *ui.Signal[int]
	Snapshot() ([]DisplayItem, int, string, bool)
	Move(delta int)
	Open(index int)
}

func firstGlyph(label string) string {
	label = strings.TrimSpace(label)
	for _, r := range label {
		return string(r)
	}
	return "?"
}

func selectedIndex(state ViewState) int {
	_, index, _, _ := state.Snapshot()
	return index
}

// View renders the floating toolbar window content and shortcuts.
func View(state ViewState, hide func(), onLocale func(string)) {
	log.Printf("selection-toolbar: toolbar view render")
	components.Install(ui.Current())
	ui.Current().Root().Style(style.Background(style.Transparent))

	ui.Shortcut(0, ui.KeyEscape, hide)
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
		if onLocale != nil {
			onLocale(current)
		}
		m := locales.In(current)
		ui.DynamicOn(state.Version().Get, func(int) {
			items, index, message, showToolbarLabel := state.Snapshot()
			Surface(func() {
				Panel(func() {
					if len(items) == 0 {
						Message(m.SelectionToolbarToolbarEmpty())
						return
					}
					for i, item := range items {
						if i > 0 {
							Divider()
						}
						var icon *ui.SVG
						glyph := ""
						if item.Icon != "" && components.IconExists(item.Icon) {
							icon = components.IconByName(item.Icon)
						} else {
							glyph = firstGlyph(item.Label)
						}
						current := i
						Item(ItemProps{
							Label:       item.Label,
							Description: item.Description,
							Icon:        icon,
							Glyph:       glyph,
							HideLabel:   !showToolbarLabel,
							Selected:    i == index,
							OnClick: func() {
								ui.Current().Blur()
								state.Open(current)
							},
						})
					}
				})
				if message != "" {
					ErrorBar(message)
				}
			})
		})
	})
}
