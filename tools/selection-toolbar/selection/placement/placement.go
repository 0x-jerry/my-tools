// Package placement computes where a floating toolbar window goes relative
// to the selected region.
package placement

// Point is a screen coordinate.
type Point struct{ X, Y int }

// Rect is a screen rectangle.
type Rect struct{ X, Y, Width, Height int }

const gap = 12

// PlaceAt computes the window top-left above anchor, flipping below when the
// anchor is too close to the top edge. width and height are the window content
// size; pane is the clickable toolbar rect relative to it.
func PlaceAt(anchor, area Rect, width, height int, pane Rect) Point {
	x := anchor.X + anchor.Width/2 - pane.Width/2 - pane.X
	y := anchor.Y - gap - pane.Height - pane.Y
	if y+pane.Y < area.Y {
		y = anchor.Y + anchor.Height + gap - pane.Y
	}
	maxX := max(area.X, area.X+area.Width-width)
	maxY := max(area.Y, area.Y+area.Height-height)
	return Point{
		X: min(max(x, area.X), maxX),
		Y: min(max(y, area.Y), maxY),
	}
}

// Contains reports whether a point lies inside a rectangle.
func Contains(r Rect, x, y int) bool {
	return x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height
}
