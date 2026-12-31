package region

import (
	"image"
	"math"
)

const (
	MinWidth       = 320
	MinHeight      = 180
	Chrome         = 8
	VisualBorder   = 2
	HeaderHeight   = 44
	HeaderMinWidth = 460
)

// Rect is a rectangle in DIPs. Region rectangles are relative to their display's top-left.
type Rect struct {
	X, Y, Width, Height int
}

func (r Rect) Right() int  { return r.X + r.Width }
func (r Rect) Bottom() int { return r.Y + r.Height }
func (r Rect) Empty() bool { return r.Width <= 0 || r.Height <= 0 }

// Display describes one monitor in DIPs as MyGo reports it.
type Display struct {
	ID     int64
	Bounds Rect
	Work   Rect
	Scale  float64
}

// Selection is the editable region and the monitor it belongs to.
type Selection struct {
	Display Display
	Rect    Rect
}

// Handle names one of the eight resize directions.
type Handle string

const (
	HandleNone Handle = ""
	HandleN    Handle = "n"
	HandleS    Handle = "s"
	HandleE    Handle = "e"
	HandleW    Handle = "w"
	HandleNE   Handle = "ne"
	HandleNW   Handle = "nw"
	HandleSE   Handle = "se"
	HandleSW   Handle = "sw"
)

// Layout is everything the window and capture need, in DIPs.
type Layout struct {
	Window      Rect // absolute screen coordinates
	Capture     Rect // absolute screen coordinates, the transparent recording area
	Header      Rect // relative to Window
	HeaderBelow bool
	Handles     map[Handle]Rect // relative to Window
	InputHeader []Rect          // relative to Window
}

// Default returns a centered 16:9 region that fits the display's work area.
func Default(display Display) Rect {
	work := localWork(display)
	maxW, maxH := limits(work)
	w := min(960, maxW)
	h := w * 9 / 16
	if h > maxH {
		h = maxH
		w = h * 16 / 9
	}
	w = max(MinWidth, w)
	h = max(MinHeight, h)
	if w > maxW {
		w = maxW
	}
	if h > maxH {
		h = maxH
	}
	return Rect{
		X:      work.X + (work.Width-w)/2,
		Y:      work.Y + (work.Height-h)/2,
		Width:  w,
		Height: h,
	}
}

func localWork(d Display) Rect {
	return Rect{X: d.Work.X - d.Bounds.X, Y: d.Work.Y - d.Bounds.Y, Width: d.Work.Width, Height: d.Work.Height}
}

func limits(work Rect) (int, int) {
	maxW := max(1, work.Width-2*Chrome)
	maxH := max(1, work.Height-2*Chrome-2*HeaderHeight)
	return maxW, maxH
}

func normalize(d Display, r Rect) Rect {
	work := localWork(d)
	maxW, maxH := limits(work)
	loW, loH := MinWidth, MinHeight
	if maxW < loW {
		loW = maxW
	}
	if maxH < loH {
		loH = maxH
	}
	r.Width = min(max(r.Width, loW), maxW)
	r.Height = min(max(r.Height, loH), maxH)
	left := work.X + Chrome
	right := work.Right() - Chrome - r.Width
	top := work.Y + Chrome
	bottom := work.Bottom() - Chrome - r.Height
	r.X = clamp(r.X, left, max(left, right))
	r.Y = clamp(r.Y, top, max(top, bottom))
	return r
}

// Move translates the region, clamped to its display's work area.
func Move(d Display, r Rect, dx, dy int) Rect {
	r.X += dx
	r.Y += dy
	return normalize(d, r)
}

// Resize changes one or two edges by the delta and keeps the region on screen.
func Resize(d Display, r Rect, h Handle, dx, dy int) Rect {
	left, top, right, bottom := r.X, r.Y, r.Right(), r.Bottom()
	if h == HandleW || h == HandleNW || h == HandleSW {
		left += dx
	}
	if h == HandleE || h == HandleNE || h == HandleSE {
		right += dx
	}
	if h == HandleN || h == HandleNW || h == HandleNE {
		top += dy
	}
	if h == HandleS || h == HandleSW || h == HandleSE {
		bottom += dy
	}
	work := localWork(d)
	loX, loY := work.X+Chrome, work.Y+Chrome
	hiX, hiY := work.Right()-Chrome, work.Bottom()-Chrome
	left, right = clamp(left, loX, hiX), clamp(right, loX, hiX)
	top, bottom = clamp(top, loY, hiY), clamp(bottom, loY, hiY)
	if right-left < 1 {
		if h == HandleW || h == HandleNW || h == HandleSW {
			left = right - 1
		} else {
			right = left + 1
		}
	}
	if bottom-top < 1 {
		if h == HandleN || h == HandleNW || h == HandleNE {
			top = bottom - 1
		} else {
			bottom = top + 1
		}
	}
	return normalize(d, Rect{X: left, Y: top, Width: right - left, Height: bottom - top})
}

// ResizeAt moves the dragged edges so the outer border follows the cursor,
// in display-local DIPs, keeping the opposite edges fixed.
func ResizeAt(d Display, r Rect, h Handle, cursorX, cursorY int) Rect {
	left, top, right, bottom := r.X, r.Y, r.Right(), r.Bottom()
	work := localWork(d)
	maxW, maxH := limits(work)
	loW, loH := MinWidth, MinHeight
	if maxW < loW {
		loW = maxW
	}
	if maxH < loH {
		loH = maxH
	}
	loX, hiX := work.X+Chrome, work.Right()-Chrome
	loY, hiY := work.Y+Chrome, work.Bottom()-Chrome
	if h == HandleW || h == HandleNW || h == HandleSW {
		left = clamp(cursorX+Chrome, max(loX, right-maxW), min(hiX, right-loW))
	}
	if h == HandleE || h == HandleNE || h == HandleSE {
		right = clamp(cursorX-Chrome, max(loX, left+loW), min(hiX, left+maxW))
	}
	if h == HandleN || h == HandleNW || h == HandleNE {
		top = clamp(cursorY+Chrome, max(loY, bottom-maxH), min(hiY, bottom-loH))
	}
	if h == HandleS || h == HandleSW || h == HandleSE {
		bottom = clamp(cursorY-Chrome, max(loY, top+loH), min(hiY, top+maxH))
	}
	return normalize(d, Rect{X: left, Y: top, Width: right - left, Height: bottom - top})
}

// Layout computes the floating window, its header and the exact capture rectangle.
func LayoutFor(d Display, r Rect) Layout {
	r = normalize(d, r)
	capAbs := Rect{
		X:      d.Bounds.X + r.X,
		Y:      d.Bounds.Y + r.Y,
		Width:  r.Width,
		Height: r.Height,
	}
	frameW, frameH := r.Width+2*Chrome, r.Height+2*Chrome
	windowW := max(frameW, min(HeaderMinWidth, d.Work.Width))
	windowX := clamp(capAbs.X+capAbs.Width/2-windowW/2, d.Work.X, d.Work.X+d.Work.Width-windowW)
	headerAbove := capAbs.Y-Chrome-HeaderHeight >= d.Work.Y
	var windowY, captureY, headerY int
	if headerAbove {
		windowY = capAbs.Y - Chrome - HeaderHeight
		captureY = HeaderHeight + Chrome
		headerY = 0
	} else {
		windowY = capAbs.Y - Chrome
		captureY = Chrome
		headerY = frameH
	}
	windowH := frameH + HeaderHeight
	l := Layout{
		Window:      Rect{X: windowX, Y: windowY, Width: windowW, Height: windowH},
		Capture:     capAbs,
		Header:      Rect{X: 0, Y: headerY, Width: windowW, Height: HeaderHeight},
		HeaderBelow: !headerAbove,
		Handles:     map[Handle]Rect{},
	}
	cx := capAbs.X - windowX
	cy := captureY
	topY, bottomY := cy-Chrome, cy+r.Height
	leftX, rightX := cx-Chrome, cx+r.Width
	l.Handles[HandleN] = Rect{leftX + Chrome, topY, r.Width - 2*Chrome, Chrome}
	l.Handles[HandleS] = Rect{leftX + Chrome, bottomY, r.Width - 2*Chrome, Chrome}
	l.Handles[HandleW] = Rect{leftX, cy, Chrome, r.Height}
	l.Handles[HandleE] = Rect{rightX, cy, Chrome, r.Height}
	l.Handles[HandleNW] = Rect{leftX, topY, Chrome, Chrome}
	l.Handles[HandleNE] = Rect{rightX, topY, Chrome, Chrome}
	l.Handles[HandleSW] = Rect{leftX, bottomY, Chrome, Chrome}
	l.Handles[HandleSE] = Rect{rightX, bottomY, Chrome, Chrome}
	l.InputHeader = []Rect{l.Header}
	return l
}

// PixelCrop maps the DIP region to pixels of a full-display capture frame.
func PixelCrop(d Display, r Rect, frame image.Rectangle) (image.Rectangle, bool) {
	if frame.Dx() <= 0 || frame.Dy() <= 0 {
		return image.Rectangle{}, false
	}
	if d.Bounds.Width <= 0 || d.Bounds.Height <= 0 {
		return image.Rectangle{}, false
	}
	sx := float64(frame.Dx()) / float64(d.Bounds.Width)
	sy := float64(frame.Dy()) / float64(d.Bounds.Height)
	x0 := frame.Min.X + int(math.Round(float64(r.X)*sx))
	y0 := frame.Min.Y + int(math.Round(float64(r.Y)*sy))
	x1 := frame.Min.X + int(math.Round(float64(r.Right())*sx))
	y1 := frame.Min.Y + int(math.Round(float64(r.Bottom())*sy))
	x0, x1 = clamp(x0, frame.Min.X, frame.Max.X), clamp(x1, frame.Min.X, frame.Max.X)
	y0, y1 = clamp(y0, frame.Min.Y, frame.Max.Y), clamp(y1, frame.Min.Y, frame.Max.Y)
	if x1 <= x0 || y1 <= y0 {
		return image.Rectangle{}, false
	}
	return image.Rect(x0, y0, x1, y1), true
}

func clamp(v, lo, hi int) int {
	if hi < lo {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
