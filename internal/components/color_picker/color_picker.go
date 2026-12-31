package colorpicker

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Props describes a labeled color well bound to a hex color signal.
type Props struct {
	Value *ui.Signal[string]
	Label string
}

// Picker renders a color well.
func Picker(p Props) ui.Element {
	color := ui.NewSignal(parseColor(p.Value.Peek()))
	ui.Watch(p.Value.Get, func(value, _ string) {
		next := parseColor(value)
		if next != color.Peek() {
			color.Set(next)
		}
	})
	ui.Watch(color.Get, func(value, _ style.Color) {
		hex := colorHex(value)
		if hex != p.Value.Get() {
			p.Value.Set(hex)
		}
	})
	return ui.ColorWell(color).Label(p.Label)
}

func parseColor(value string) style.Color {
	c, err := style.ParseHex(strings.TrimSpace(value))
	if err != nil || !c.IsSet() {
		return style.RGB(0, 0, 0)
	}
	c.A = 255
	return c
}

func colorHex(c style.Color) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}
