package inputvisual

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

func TestKeycapWidthIsStable(t *testing.T) {
	if KeycapWidth("A") != 36 || KeycapWidth("Ctrl") != 50 || KeycapWidth("PageDown") != 82 {
		t.Fatalf("widths = %v %v %v", KeycapWidth("A"), KeycapWidth("Ctrl"), KeycapWidth("PageDown"))
	}
}

func TestVisualsRenderDistinctLabels(t *testing.T) {
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			Surface(func() {
				KeyboardPanel(func() {
					Keycap("Ctrl", true)
					Keycap("A", false)
					ClickRing(ClickRingProps{Label: "Left", Shape: RingCircle, Pressed: true})
					ClickRing(ClickRingProps{Label: "Right", Shape: RingOutline, Progress: 0.5})
					ClickRing(ClickRingProps{Label: "Middle", Shape: RingSquare, Progress: 0.2})
					ScrollHint("Scroll up", ScrollUp)
				})
			})
		})
	}
	tt := ui.NewTester(view, 500, 500)
	for range 200 {
		tt.Frame()
		if tt.HasText("Ctrl") && tt.HasText("A") && tt.HasText("Left") &&
			tt.HasText("Right") && tt.HasText("Middle") && tt.HasText("Scroll up") {
			return
		}
	}
	t.Fatalf("visuals missing labels: %v", tt.Texts())
}
