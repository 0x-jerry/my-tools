// Package placement computes where a floating window goes beside the cursor.
package placement

// Point is a screen coordinate.
type Point struct{ X, Y int }

// Rect is a screen rectangle.
type Rect struct{ X, Y, Width, Height int }

// PlaceAt computes the window top-left, width and height being the content
// size and pad the room kept around it for its shadow.
func PlaceAt(cursor Point, area Rect, width, height int, above bool, pad int) Point {
	x := cursor.X - 16
	y := cursor.Y + 16
	if above || y+height > area.Y+area.Height {
		y = cursor.Y - height - 16
	}
	if x+width > area.X+area.Width {
		x = area.X + area.Width - width - 8
	}
	if x < area.X {
		x = area.X + 8
	}
	if y < area.Y {
		y = area.Y + 8
	}
	return Point{X: x - pad, Y: y - pad}
}

// Contains reports whether a point lies inside a rectangle.
func Contains(r Rect, x, y int) bool {
	return x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height
}

// Inset shrinks a rectangle by pad on every side.
func Inset(r Rect, pad int) Rect {
	return Rect{X: r.X + pad, Y: r.Y + pad, Width: r.Width - 2*pad, Height: r.Height - 2*pad}
}
