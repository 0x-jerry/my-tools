package placement

import "testing"

func TestPlaceAtClampsToWorkArea(t *testing.T) {
	area := Rect{X: 0, Y: 0, Width: 1000, Height: 700}
	pane := Rect{X: 16, Y: 48, Width: 200, Height: 30}
	got := PlaceAt(Point{X: 990, Y: 690}, area, 232, 94, pane, false)
	if got.X+232 > area.Width || got.Y+94 > area.Height {
		t.Fatalf("window overflowed work area: %+v", got)
	}
	if got.X < 0 || got.Y < 0 {
		t.Fatalf("window placed off-screen: %+v", got)
	}
	above := PlaceAt(Point{X: 100, Y: 690}, area, 232, 94, pane, false)
	if above.Y+pane.Y+pane.Height > 690 {
		t.Fatalf("pane should flip above near bottom: %+v", above)
	}
}

func TestPlaceAtKeepsPaneOffsetFromCursor(t *testing.T) {
	area := Rect{X: 0, Y: 0, Width: 1000, Height: 700}
	pane := Rect{X: 16, Y: 48, Width: 200, Height: 30}
	got := PlaceAt(Point{X: 300, Y: 300}, area, 232, 94, pane, false)
	if got.X+pane.X != 284 || got.Y+pane.Y != 316 {
		t.Fatalf("pane offset = (%d, %d), want (284, 316)", got.X+pane.X, got.Y+pane.Y)
	}
}

func TestContains(t *testing.T) {
	r := Rect{X: 100, Y: 200, Width: 232, Height: 94}
	if !Contains(r, 150, 220) {
		t.Fatal("inner point should be contained")
	}
	if Contains(r, 110, 190) {
		t.Fatal("point outside should not be contained")
	}
}
