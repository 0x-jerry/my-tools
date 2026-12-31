package inputvisual

import (
	"bytes"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

func TestScrollRibOffsetMovesAndWraps(t *testing.T) {
	start := float32(2)
	down := scrollRibOffset(start, ScrollDown, 50*time.Millisecond, 96)
	up := scrollRibOffset(start, ScrollUp, 50*time.Millisecond, 96)
	if !(down > start && up < start) {
		t.Fatalf("direction offsets down=%v up=%v start=%v", down, up, start)
	}
	wrapped := scrollRibOffset(4.5, ScrollDown, 100*time.Millisecond, 96)
	if !(wrapped >= 0 && wrapped < 5) || wrapped == 4.5 {
		t.Fatalf("wrapped offset = %v", wrapped)
	}
}

func TestMouseIconLivePressScrollAndStop(t *testing.T) {
	state := ui.NewSignal(MouseIconState{})
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			Surface(style.Center, style.Center, func() {
				MouseIconLive(MouseIconLiveProps{
					State: func() MouseIconState { return state.Get() },
					Label: func(s MouseIconState) string {
						if s.Scrolling {
							if s.Scroll == ScrollDown {
								return "Down"
							}
							return "Up"
						}
						if s.Left {
							return "Left"
						}
						if s.Middle {
							return "Middle"
						}
						return "Idle"
					},
					Size:      84,
					Highlight: fixedHighlight(DefaultHighlight),
				})
			})
		})
	}
	tt := ui.NewTester(view, 120, 140)
	wait := func(want string) {
		t.Helper()
		for range 1000 {
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleImage, want); ok {
				return
			}
		}
		t.Fatalf("timed out waiting for %s", want)
	}
	wait("Idle")
	tt.Advance(300 * time.Millisecond)
	idle := tt.Image()
	changed := func(at image.Point) bool { return tt.Image().RGBAAt(at.X, at.Y) != idle.RGBAAt(at.X, at.Y) }

	state.Set(MouseIconState{Left: true})
	wait("Left")
	if !changed(image.Point{X: 46, Y: 54}) {
		t.Fatal("left button did not highlight on press")
	}
	if changed(image.Point{X: 74, Y: 54}) {
		t.Fatal("right button changed while left was pressed")
	}
	state.Set(MouseIconState{})
	wait("Idle")
	tt.Frame()
	if !bytes.Equal(tt.Image().Pix, idle.Pix) {
		t.Fatal("left button did not restore on release")
	}

	state.Set(MouseIconState{Middle: true})
	wait("Middle")
	if !changed(image.Point{X: 60, Y: 54}) {
		t.Fatal("wheel did not highlight on middle press")
	}
	state.Set(MouseIconState{})
	wait("Idle")
	tt.Frame()
	if !bytes.Equal(tt.Image().Pix, idle.Pix) {
		t.Fatal("wheel did not restore on middle release")
	}

	state.Set(MouseIconState{Scrolling: true, Scroll: ScrollUp})
	wait("Up")
	tt.Advance(80 * time.Millisecond)
	first := tt.Image()
	tt.Advance(80 * time.Millisecond)
	second := tt.Image()
	if regionDiff(first, second, 56, 46, 64, 63) == 0 {
		t.Fatal("scroll ribs did not move")
	}
	if regionDiff(first, second, 40, 50, 52, 60) != 0 {
		t.Fatal("scroll animation changed the mouse body")
	}
	state.Set(MouseIconState{Scrolling: true, Scroll: ScrollDown})
	wait("Down")
	tt.Advance(80 * time.Millisecond)
	third := tt.Image()
	if regionDiff(second, third, 56, 46, 64, 63) == 0 {
		t.Fatal("ribs did not follow reversed scroll direction")
	}
	state.Set(MouseIconState{})
	wait("Idle")
	tt.Frame()
	stopped := tt.Image()
	tt.Advance(200 * time.Millisecond)
	if !bytes.Equal(tt.Image().Pix, stopped.Pix) {
		t.Fatal("stopped ribs kept moving")
	}
	if bytes.Equal(stopped.Pix, idle.Pix) {
		t.Fatal("stopped ribs did not keep their last position")
	}
}

func regionDiff(a, b *image.RGBA, x0, y0, x1, y1 int) int {
	n := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			i := y*a.Stride + x*4
			if a.Pix[i] != b.Pix[i] || a.Pix[i+1] != b.Pix[i+1] || a.Pix[i+2] != b.Pix[i+2] || a.Pix[i+3] != b.Pix[i+3] {
				n++
			}
		}
	}
	return n
}
