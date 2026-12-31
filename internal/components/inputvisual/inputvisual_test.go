package inputvisual

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

func TestKeycapWidthIsStable(t *testing.T) {
	if KeycapWidth("A") != 40 || KeycapWidth("Ctrl") != 50 || KeycapWidth("PageDown") != 82 {
		t.Fatalf("widths = %v %v %v", KeycapWidth("A"), KeycapWidth("Ctrl"), KeycapWidth("PageDown"))
	}
}

func TestKeycapVariantsAreDistinctAndCached(t *testing.T) {
	released := keycapSVG(60, false)
	pressed := keycapSVG(60, true)
	if released == pressed {
		t.Fatal("pressed and released keycaps should be distinct SVGs")
	}
	if keycapSVG(60, true) != pressed {
		t.Fatal("keycap SVG should be cached")
	}
	if len(released.Unsupported()) != 0 || len(pressed.Unsupported()) != 0 {
		t.Fatalf("unsupported svg features: %v %v", released.Unsupported(), pressed.Unsupported())
	}
}

func TestMouseIconVariantsAreDistinctAndCached(t *testing.T) {
	idle := mouseSVG(MouseIconState{})
	left := mouseSVG(MouseIconState{Left: true})
	right := mouseSVG(MouseIconState{Right: true})
	up := mouseSVG(MouseIconState{Scrolling: true, Scroll: ScrollUp})
	down := mouseSVG(MouseIconState{Scrolling: true, Scroll: ScrollDown})
	if idle == left || left == right || up == down || idle == up {
		t.Fatal("mouse icon states should produce distinct SVGs")
	}
	if mouseSVG(MouseIconState{Left: true}) != left {
		t.Fatal("mouse icon SVG should be cached")
	}
	if len(left.Unsupported()) != 0 || len(up.Unsupported()) != 0 {
		t.Fatalf("unsupported svg features: %v %v", left.Unsupported(), up.Unsupported())
	}
}

func TestMouseIconRendersLabels(t *testing.T) {
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			Surface(style.Center, style.Center, func() {
				Keycap("Ctrl", true)
				MouseIcon(MouseIconProps{State: MouseIconState{Left: true}, Label: "Left"})
				MouseIcon(MouseIconProps{State: MouseIconState{Scrolling: true, Scroll: ScrollDown}, Label: "Scroll down"})
			})
		})
	}
	tt := ui.NewTester(view, 500, 500)
	for range 200 {
		tt.Frame()
		_, hasLeft := tt.AccessByRole(ui.RoleImage, "Left")
		_, hasScroll := tt.AccessByRole(ui.RoleImage, "Scroll down")
		if tt.HasText("Ctrl") && hasLeft && hasScroll {
			return
		}
	}
	t.Fatalf("mouse icon labels missing: %v", tt.Texts())
}

func TestVisualsAreOpaque(t *testing.T) {
	light := color.NRGBA{29, 36, 48, 255}
	dark := color.NRGBA{242, 245, 249, 255}
	for _, pressed := range []bool{false, true} {
		for _, tc := range []struct {
			dark bool
			ink  color.NRGBA
		}{{false, light}, {true, dark}} {
			img := keycapSVG(60, pressed).WithDark(tc.dark).Image(60, 40, tc.ink)
			if a := img.RGBAAt(30, 15).A; a != 255 {
				t.Fatalf("keycap pressed=%v dark=%v alpha = %d", pressed, tc.dark, a)
			}
		}
	}
	states := []MouseIconState{{}, {Left: true}, {Middle: true}, {Scrolling: true, Scroll: ScrollUp}}
	for _, state := range states {
		for _, tc := range []struct {
			dark bool
			ink  color.NRGBA
		}{{false, light}, {true, dark}} {
			img := mouseSVG(state).WithDark(tc.dark).Image(64, 96, tc.ink)
			for _, pt := range []image.Point{{X: 32, Y: 70}, {X: 32, Y: 30}} {
				if a := img.RGBAAt(pt.X, pt.Y).A; a != 255 {
					t.Fatalf("mouse state=%+v dark=%v point=%v alpha = %d", state, tc.dark, pt, a)
				}
			}
		}
	}
}

func TestBoundVisualsRenderAndUpdate(t *testing.T) {
	pressed := ui.NewSignal(false)
	state := ui.NewSignal(MouseIconState{})
	revision := ui.NewSignal(uint64(0))
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			Surface(style.Center, style.Center, func() {
				KeycapBound("A", 40, func() bool { return pressed.Get() }, nil)
				MouseIconLive(MouseIconLiveProps{
					State:    func() MouseIconState { return state.Get() },
					Revision: func() uint64 { return revision.Get() },
					Label: func(s MouseIconState) string {
						if s.Left {
							return "Left"
						}
						return "Idle"
					},
					Size: 84,
				})
			})
		})
	}
	tt := ui.NewTester(view, 300, 300)
	wait := func(what string, cond func() bool) {
		t.Helper()
		for range 1000 {
			tt.Frame()
			if cond() {
				return
			}
		}
		t.Fatalf("timed out waiting for %s", what)
	}
	wait("initial visuals", func() bool {
		_, hasLeft := tt.AccessByRole(ui.RoleImage, "Idle")
		return tt.HasText("A") && hasLeft
	})
	state.Set(MouseIconState{Left: true})
	revision.Set(1)
	wait("updated mouse state", func() bool {
		_, hasLeft := tt.AccessByRole(ui.RoleImage, "Left")
		return hasLeft
	})
	pressed.Set(true)
	revision.Set(2)
	wait("pressed keycap", func() bool {
		_, hasLeft := tt.AccessByRole(ui.RoleImage, "Left")
		return hasLeft && tt.HasText("A")
	})
}

func TestKeycapBoundAnimatesCapEdge(t *testing.T) {
	pressed := ui.NewSignal(false)
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Of(style.Width(style.Fill), style.Height(style.Fill))).Children(func() {
			components.Install(ui.Current())
			Surface(style.Center, style.Center, func() {
				KeycapBound("A", 40, func() bool { return pressed.Get() }, nil)
			})
		})
	}
	tt := ui.NewTester(view, 300, 300)
	for range 20 {
		tt.Frame()
	}
	tt.Advance(300 * time.Millisecond)
	top := func(img *image.RGBA) int {
		bg := [4]uint8{img.Pix[0], img.Pix[1], img.Pix[2], img.Pix[3]}
		for y := range img.Bounds().Dy() {
			for x := 130; x < 170; x++ {
				i := y*img.Stride + x*4
				if img.Pix[i] != bg[0] || img.Pix[i+1] != bg[1] || img.Pix[i+2] != bg[2] || img.Pix[i+3] != bg[3] {
					return y
				}
			}
		}
		return -1
	}
	startY := top(tt.Image())
	pressed.Set(true)
	tt.Advance(60 * time.Millisecond)
	midY := top(tt.Image())
	tt.Advance(350 * time.Millisecond)
	endY := top(tt.Image())
	if startY < 0 || endY != startY+5 || midY <= startY || midY >= endY {
		t.Fatalf("cap edge did not sink gradually: start=%d mid=%d end=%d", startY, midY, endY)
	}
	pressed.Set(false)
	tt.Advance(60 * time.Millisecond)
	midUp := top(tt.Image())
	tt.Advance(350 * time.Millisecond)
	upY := top(tt.Image())
	if midUp >= endY || midUp <= startY || upY != startY {
		t.Fatalf("cap edge did not rise gradually: start=%d mid=%d end=%d", startY, midUp, upY)
	}
}
