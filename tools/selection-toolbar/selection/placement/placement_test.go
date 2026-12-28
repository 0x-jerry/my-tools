package placement

import "testing"

func TestPlaceAtClampsToWorkArea(t *testing.T) {
	area := Rect{X: 0, Y: 0, Width: 1000, Height: 700}
	got := PlaceAt(Point{X: 990, Y: 690}, area, 200, 30, false, 16)
	if got.X+200+16 > area.Width || got.Y+30+16 > area.Height {
		t.Fatalf("toolbar overflowed work area: %+v", got)
	}
	if got.X < 0 || got.Y < 0 {
		t.Fatalf("toolbar placed off-screen: %+v", got)
	}
	above := PlaceAt(Point{X: 100, Y: 690}, area, 200, 30, false, 16)
	if above.Y+16+30 > 690 {
		t.Fatalf("toolbar should flip above near bottom: %+v", above)
	}
}

func TestContainsAndInset(t *testing.T) {
	r := Rect{X: 100, Y: 200, Width: 232, Height: 62}
	if !Contains(Inset(r, 16), 150, 220) {
		t.Fatal("inner point should be contained")
	}
	if Contains(Inset(r, 16), 110, 210) {
		t.Fatal("shadow padding should not be contained")
	}
}
