package inputvisual

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
)

// DefaultHighlight is the built-in accent used when a color is invalid or empty.
const DefaultHighlight = "#22c55e"

type highlightPalette struct {
	pressLight [3]string
	pressDark  [3]string
	ribLight   string
	ribDark    string
}

func newHighlightPalette(hex string) highlightPalette {
	c, err := style.ParseHex(strings.TrimSpace(hex))
	if err != nil || !c.IsSet() {
		c = style.Hex(DefaultHighlight)
	}
	c.A = 255
	white, black := style.RGB(255, 255, 255), style.RGB(0, 0, 0)
	return highlightPalette{
		pressLight: [3]string{
			colorHex(c.Mix(white, 0.45)),
			colorHex(c.Mix(white, 0.15)),
			colorHex(c),
		},
		pressDark: [3]string{
			colorHex(c.Mix(black, 0.15)),
			colorHex(c.Mix(black, 0.30)),
			colorHex(c.Mix(black, 0.50)),
		},
		ribLight: colorHex(c.Mix(black, 0.18)),
		ribDark:  colorHex(c.Mix(white, 0.12)),
	}
}

func colorHex(c style.Color) string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

func highlightColor(fn func() string) string {
	if fn == nil {
		return ""
	}
	return fn()
}

func (p highlightPalette) pressGradients() string {
	return fmt.Sprintf(
		`<linearGradient id="pressL" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="%s"/><stop offset="0.5" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient>`+
			`<linearGradient id="pressD" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="%s"/><stop offset="0.5" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient>`,
		p.pressLight[0], p.pressLight[1], p.pressLight[2],
		p.pressDark[0], p.pressDark[1], p.pressDark[2],
	)
}
