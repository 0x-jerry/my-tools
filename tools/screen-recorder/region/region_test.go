package region

import (
	"image"
	"testing"
)

func testDisplay() Display {
	return Display{
		ID:     1,
		Bounds: Rect{X: 0, Y: 0, Width: 1920, Height: 1080},
		Work:   Rect{X: 0, Y: 0, Width: 1920, Height: 1040},
		Scale:  1,
	}
}

func TestDefaultAndLayoutStayOnScreen(t *testing.T) {
	d := testDisplay()
	r := Default(d)
	if r.Width < MinWidth || r.Height < MinHeight {
		t.Fatalf("default too small: %+v", r)
	}
	l := LayoutFor(d, r)
	if l.Capture.Width != r.Width || l.Capture.Height != r.Height {
		t.Fatalf("capture %+v region %+v", l.Capture, r)
	}
	if l.Window.X < d.Work.X || l.Window.Y < d.Work.Y ||
		l.Window.Right() > d.Work.Right() || l.Window.Bottom() > d.Work.Bottom() {
		t.Fatalf("window %+v outside work %+v", l.Window, d.Work)
	}
	if l.Header.Bottom() <= 0 || l.Header.Y+l.Header.Height > l.Window.Height {
		t.Fatalf("header %+v outside window %+v", l.Header, l.Window)
	}
}

func TestMoveAndResizeClamp(t *testing.T) {
	d := testDisplay()
	r := Default(d)
	moved := Move(d, r, 10000, 10000)
	l := LayoutFor(d, moved)
	if l.Window.Bottom() > d.Work.Bottom() || l.Window.Right() > d.Work.Right() {
		t.Fatalf("moved outside: %+v work %+v", l.Window, d.Work)
	}
	if l.HeaderBelow {
		t.Fatal("at bottom, header should be above")
	}
	resized := Resize(d, r, HandleNW, 10000, 10000)
	if resized.Width < 1 || resized.Height < 1 {
		t.Fatalf("collapsed: %+v", resized)
	}
	if resized.Width < MinWidth || resized.Height < MinHeight {
		t.Fatalf("below minimum: %+v", resized)
	}
	grown := Resize(d, r, HandleSE, 10000, 10000)
	l = LayoutFor(d, grown)
	if l.Window.Bottom() > d.Work.Bottom() || l.Header.Y < 0 {
		t.Fatalf("grown outside: %+v", l.Window)
	}
}

func TestResizeAtAlignsBorderWithCursor(t *testing.T) {
	d := testDisplay()
	r := Rect{X: 100, Y: 100, Width: 400, Height: 300}
	right := ResizeAt(d, r, HandleE, 508, 0)
	if right != (Rect{X: 100, Y: 100, Width: 400, Height: 300}) {
		t.Fatalf("east edge did not follow cursor: %+v", right)
	}
	left := ResizeAt(d, r, HandleW, 92, 0)
	if left != (Rect{X: 100, Y: 100, Width: 400, Height: 300}) {
		t.Fatalf("west edge did not follow cursor: %+v", left)
	}
	shrunk := ResizeAt(d, r, HandleW, 292, 0)
	if shrunk.X != 180 || shrunk.Width != MinWidth {
		t.Fatalf("west edge ignored minimum size: %+v", shrunk)
	}
	grown := ResizeAt(d, r, HandleSE, 908, 708)
	if grown.Right() != 900 || grown.Bottom() != 700 {
		t.Fatalf("corner did not follow cursor: %+v", grown)
	}
}

func TestHeaderFlipsBelowAtTop(t *testing.T) {
	d := testDisplay()
	r := Default(d)
	r.Y = 8
	l := LayoutFor(d, r)
	if !l.HeaderBelow {
		t.Fatalf("header should be below at top: %+v", l)
	}
	if l.Window.Bottom() > d.Work.Bottom() {
		t.Fatalf("window below work: %+v", l.Window)
	}
}

func TestPixelCropAtScale(t *testing.T) {
	d := testDisplay()
	d.Bounds = Rect{0, 0, 1536, 864}
	d.Work = Rect{0, 0, 1536, 824}
	d.Scale = 1.25
	r := Rect{X: 100, Y: 60, Width: 400, Height: 240}
	got, ok := PixelCrop(d, r, image.Rect(0, 0, 1920, 1080))
	if !ok {
		t.Fatal("no crop")
	}
	want := image.Rect(125, 75, 625, 375)
	if got != want {
		t.Fatalf("crop = %v, want %v", got, want)
	}
}

func TestPixelCropClampsToFrame(t *testing.T) {
	d := testDisplay()
	got, ok := PixelCrop(d, Rect{X: -50, Y: -10, Width: 300, Height: 200}, image.Rect(0, 0, 1920, 1080))
	if !ok || got.Min.X != 0 || got.Min.Y != 0 {
		t.Fatalf("crop = %v ok=%v", got, ok)
	}
}
