// Package placement computes where a floating window goes beside the cursor.
package placement

// Point is a screen coordinate.
type Point struct{ X, Y int }

// Rect is a screen rectangle.
type Rect struct{ X, Y, Width, Height int }

// PlaceAt computes the window top-left beside cursor. width and height are
// the window content size; pane is the clickable toolbar rect relative to it.
func PlaceAt(cursor Point, area Rect, width, height int, pane Rect, above bool) Point {
	x := cursor.X - 16 - pane.X
	y := cursor.Y + 16 - pane.Y
	if above || y+pane.Y+pane.Height > area.Y+area.Height {
		y = cursor.Y - pane.Height - 16 - pane.Y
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
