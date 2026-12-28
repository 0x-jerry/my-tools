//go:build windows

package windows

import (
	"math"
	"unsafe"

	"my-tools/tools/selection-toolbar/selection/placement"
)

const textRangeGetBoundingRectangles = 10

// boundsOfRange reads the screen rectangle union of a selected text range from
// UI Automation. Providers return one quadruple per visual line.
func boundsOfRange(textRange unsafe.Pointer) (placement.Rect, bool) {
	var array unsafe.Pointer
	hr := comCall(textRange, textRangeGetBoundingRectangles, uintptr(unsafe.Pointer(&array)))
	if failed(hr) || array == nil {
		return placement.Rect{}, false
	}
	defer procSafeArrayDestroy.Call(uintptr(array))

	var lower, upper int32
	if r, _, _ := procSafeArrayGetLBound.Call(uintptr(array), 1, uintptr(unsafe.Pointer(&lower))); failed(r) {
		return placement.Rect{}, false
	}
	if r, _, _ := procSafeArrayGetUBound.Call(uintptr(array), 1, uintptr(unsafe.Pointer(&upper))); failed(r) {
		return placement.Rect{}, false
	}
	count := int(upper-lower) + 1
	if count < 4 {
		return placement.Rect{}, false
	}

	var data unsafe.Pointer
	if r, _, _ := procSafeArrayAccessData.Call(uintptr(array), uintptr(unsafe.Pointer(&data))); failed(r) || data == nil {
		return placement.Rect{}, false
	}
	defer procSafeArrayUnaccessData.Call(uintptr(array))

	values := unsafe.Slice((*float64)(data), count)
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for i := 0; i+3 < len(values); i += 4 {
		left, top, width, height := values[i], values[i+1], values[i+2], values[i+3]
		if !finite(left) || !finite(top) || !finite(width) || !finite(height) {
			continue
		}
		if width <= 0 || height <= 0 {
			continue
		}
		minX = min(minX, left)
		minY = min(minY, top)
		maxX = max(maxX, left+width)
		maxY = max(maxY, top+height)
	}
	if math.IsInf(minX, 1) || math.IsInf(minY, 1) {
		return placement.Rect{}, false
	}
	x, y := int(math.Round(minX)), int(math.Round(minY))
	return placement.Rect{
		X:      x,
		Y:      y,
		Width:  int(math.Round(maxX)) - x,
		Height: int(math.Round(maxY)) - y,
	}, true
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func unionRect(a, b placement.Rect) placement.Rect {
	x := min(a.X, b.X)
	y := min(a.Y, b.Y)
	right := max(a.X+a.Width, b.X+b.Width)
	bottom := max(a.Y+a.Height, b.Y+b.Height)
	return placement.Rect{X: x, Y: y, Width: right - x, Height: bottom - y}
}
