package inputvisual

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

func TestKeycapCountWidthAndReactiveLabel(t *testing.T) {
	if KeycapCountWidth(40, 1) != 40 || KeycapCountWidth(40, 2) <= 40 {
		t.Fatalf("count widths = %v %v", KeycapCountWidth(40, 1), KeycapCountWidth(40, 2))
	}
	count := ui.NewSignal(1)
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			Surface(style.Center, style.Center, func() {
				KeycapCountBound("A", 40, count.Get, nil, fixedHighlight(DefaultHighlight))
			})
		})
	}
	tt := ui.NewTester(view, 300, 300)
	for range 20 {
		tt.Frame()
	}
	if tt.HasText("× 1") {
		t.Fatal("single input should not show a count")
	}
	count.Set(2)
	for range 1000 {
		tt.Frame()
		if tt.HasText("× 2") {
			break
		}
	}
	if !tt.HasText("× 2") {
		t.Fatalf("repeat count missing: %v", tt.Texts())
	}
	count.Set(3)
	for range 1000 {
		tt.Frame()
		if tt.HasText("× 3") {
			return
		}
	}
	t.Fatalf("updated repeat count missing: %v", tt.Texts())
}

func inkHeight(img *image.RGBA, x0, y0, x1, y1 int) int {
	bg := img.RGBAAt(0, 0)
	top, bottom := -1, -1
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if img.RGBAAt(x, y) != bg {
				if top < 0 {
					top = y
				}
				bottom = y
			}
		}
	}
	if top < 0 {
		return 0
	}
	return bottom - top + 1
}

func TestKeycapCountPopsOnRepeat(t *testing.T) {
	count := ui.NewSignal(3)
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			Surface(style.Center, style.Center, func() {
				KeycapCountBound("A", 40, count.Get, nil, fixedHighlight(DefaultHighlight))
			})
		})
	}
	tt := ui.NewTester(view, 300, 300)
	for range 20 {
		tt.Frame()
	}
	if !tt.HasText("× 3") {
		t.Fatalf("repeat count missing: %v", tt.Texts())
	}
	tt.Advance(400 * time.Millisecond)
	rest := inkHeight(tt.Image(), 150, 105, 205, 195)
	count.Set(4)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("× 4") {
		t.Fatalf("updated repeat count missing: %v", tt.Texts())
	}
	popped := inkHeight(tt.Image(), 150, 105, 205, 195)
	if rest == 0 || popped <= rest {
		t.Fatalf("count did not scale up: rest=%d popped=%d", rest, popped)
	}
	tt.Advance(400 * time.Millisecond)
	tt.Frame()
	settled := inkHeight(tt.Image(), 150, 105, 205, 195)
	if settled > rest+1 {
		t.Fatalf("count did not return: rest=%d settled=%d", rest, settled)
	}
}
