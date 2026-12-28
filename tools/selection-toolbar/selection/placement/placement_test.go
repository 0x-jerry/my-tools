package placement

import "testing"

func TestPlaceAtCentersAboveAnchor(t *testing.T) {
	area := Rect{X: 0, Y: 0, Width: 1000, Height: 700}
	pane := Rect{X: 16, Y: 48, Width: 200, Height: 30}
	anchor := Rect{X: 300, Y: 300, Width: 100, Height: 20}
	got := PlaceAt(anchor, area, 232, 94, pane)
	if got.X+pane.X != 250 {
		t.Fatalf("pane left = %d, want 250", got.X+pane.X)
	}
	if got.Y+pane.Y+pane.Height != 288 {
		t.Fatalf("pane bottom = %d, want 288", got.Y+pane.Y+pane.Height)
	}
}

func TestPlaceAtClampsToWorkArea(t *testing.T) {
	area := Rect{X: 0, Y: 0, Width: 1000, Height: 700}
	pane := Rect{X: 16, Y: 48, Width: 200, Height: 30}
	anchor := Rect{X: 950, Y: 690, Width: 100, Height: 20}
	got := PlaceAt(anchor, area, 232, 94, pane)
	if got.X+232 > area.Width || got.Y+94 > area.Height {
		t.Fatalf("window overflowed work area: %+v", got)
	}
	if got.X < 0 || got.Y < 0 {
		t.Fatalf("window placed off-screen: %+v", got)
	}
}

func TestPlaceAtFlipsBelowNearTop(t *testing.T) {
	area := Rect{X: 0, Y: 0, Width: 1000, Height: 700}
	pane := Rect{X: 16, Y: 48, Width: 200, Height: 30}
	anchor := Rect{X: 300, Y: 20, Width: 100, Height: 20}
	got := PlaceAt(anchor, area, 232, 94, pane)
	if got.Y+pane.Y != anchor.Y+anchor.Height+gap {
		t.Fatalf("pane top = %d, want %d", got.Y+pane.Y, anchor.Y+anchor.Height+gap)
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
