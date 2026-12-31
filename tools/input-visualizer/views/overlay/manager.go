package overlay

import (
	"time"

	"my-tools/internal/components/nativewindow"

	"my-tools/tools/input-visualizer/controller"
	"my-tools/tools/input-visualizer/presentation"
)

// Options selects overlay visibility, placement and highlight color.
type Options struct {
	ShowKeyboard   bool
	ShowMouse      bool
	Position       string
	HighlightColor string
}

type overlayWindow struct {
	win       nativewindow.ManagedWindow
	state     *overlayState
	shown     bool
	displayID int64
	work      nativewindow.Rect
}

// Manager owns the single overlay window and places it from snapshots.
type Manager struct {
	displays  func() []nativewindow.Display
	newWindow func(func()) nativewindow.ManagedWindow
	opts      Options
	window    *overlayWindow
	closed    bool
}

func newManager(displays func() []nativewindow.Display, newWindow func(func()) nativewindow.ManagedWindow, opts Options) *Manager {
	if opts.Position == "" {
		opts.Position = controller.PositionBottom
	}
	m := &Manager{displays: displays, newWindow: newWindow, opts: opts}
	if opts.ShowKeyboard || opts.ShowMouse {
		m.ensureWindow()
	}
	return m
}

// NewDefault creates a manager backed by real MyGo windows.
func NewDefault(opts Options) *Manager {
	return newManager(nativewindow.Displays, func(content func()) nativewindow.ManagedWindow {
		return nativewindow.NewWindow(windowOptions(), content)
	}, opts)
}

func (m *Manager) ensureWindow() *overlayWindow {
	if m.window != nil {
		return m.window
	}
	state := newOverlayState()
	win := m.newWindow(func() { OverlayView(state) })
	m.window = &overlayWindow{win: win, state: state}
	return m.window
}

// Render updates the overlay window from a snapshot.
func (m *Manager) Render(snap presentation.Snapshot, _ time.Time) {
	if m.closed {
		return
	}
	if !m.opts.ShowKeyboard && !m.opts.ShowMouse {
		m.clearContent()
		return
	}
	view := buildOverlay(snap, m.opts.ShowKeyboard, m.opts.ShowMouse)
	view.Position = m.opts.Position
	view.HighlightColor = m.opts.HighlightColor
	if view.Empty() {
		m.clearContent()
		return
	}
	display, ok := findDisplay(m.displays(), snapshotDisplayID(snap))
	if !ok {
		m.clearContent()
		return
	}
	win := m.ensureWindow()
	win.state.Set(view)
	if !win.shown {
		win.win.SetContentSize(view.Width, view.Height)
		x, y := placeInWork(display.Work, view.Width, view.Height, m.opts.Position)
		win.win.SetPosition(x, y)
		win.win.ShowInactive()
		win.shown = true
		win.displayID = display.ID
		win.work = display.Work
	} else if win.displayID != display.ID || win.work != display.Work {
		x, y := placeInWork(display.Work, view.Width, view.Height, m.opts.Position)
		win.win.SetPosition(x, y)
		win.displayID = display.ID
		win.work = display.Work
	}
	win.win.Invalidate()
}

// SetHighlightColor updates the highlight color without recreating the window.
func (m *Manager) SetHighlightColor(color string) {
	if m.closed {
		return
	}
	m.opts.HighlightColor = color
	if m.window == nil {
		return
	}
	m.window.state.SetColor(color)
	if m.window.shown {
		m.window.win.Invalidate()
	}
}

// Clear removes the overlay content without hiding the window.
func (m *Manager) Clear() {
	if m.closed {
		return
	}
	m.clearContent()
}

func (m *Manager) clearContent() {
	if m.window == nil {
		return
	}
	m.window.state.Set(overlayView{
		Position:       m.opts.Position,
		Width:          overlayWidth,
		Height:         overlayHeight,
		HighlightColor: m.opts.HighlightColor,
	})
	if m.window.shown {
		m.window.win.Invalidate()
	}
}

// Close destroys the overlay window.
func (m *Manager) Close() {
	if m.closed {
		return
	}
	m.closed = true
	if m.window != nil {
		m.window.win.Destroy()
	}
}

func snapshotDisplayID(snap presentation.Snapshot) int64 {
	if snap.DisplayID != 0 {
		return snap.DisplayID
	}
	if snap.Keyboard.DisplayID != 0 {
		return snap.Keyboard.DisplayID
	}
	if len(snap.Effects) > 0 && snap.Effects[0].DisplayID != 0 {
		return snap.Effects[0].DisplayID
	}
	if snap.Scroll != nil {
		return snap.Scroll.DisplayID
	}
	return 0
}

func findDisplay(displays []nativewindow.Display, id int64) (nativewindow.Display, bool) {
	if len(displays) == 0 {
		return nativewindow.Display{}, false
	}
	for _, display := range displays {
		if display.ID == id {
			return display, true
		}
	}
	return displays[0], true
}

func placeInWork(work nativewindow.Rect, width, height int, position string) (int, int) {
	margin := overlayMargin
	x := work.X + (work.Width-width)/2
	y := work.Y + (work.Height-height)/2
	switch position {
	case controller.PositionTop:
		y = work.Y + margin
	case controller.PositionTopRight:
		x = work.X + work.Width - width - margin
		y = work.Y + margin
	case controller.PositionRight:
		x = work.X + work.Width - width - margin
	case controller.PositionBottomRight:
		x = work.X + work.Width - width - margin
		y = work.Y + work.Height - height - margin
	case controller.PositionBottom:
		y = work.Y + work.Height - height - margin
	case controller.PositionBottomLeft:
		x = work.X + margin
		y = work.Y + work.Height - height - margin
	case controller.PositionLeft:
		x = work.X + margin
	case controller.PositionTopLeft:
		x = work.X + margin
		y = work.Y + margin
	default:
		y = work.Y + work.Height - height - margin
	}
	return clampPos(work, width, height, x, y)
}

func clampPos(work nativewindow.Rect, width, height, x, y int) (int, int) {
	return clampAxis(work.X, work.Width, width, x), clampAxis(work.Y, work.Height, height, y)
}

func clampAxis(origin, available, size, pos int) int {
	if size >= available {
		return origin
	}
	if pos < origin {
		pos = origin
	}
	if maxPos := origin + available - size; pos > maxPos {
		pos = maxPos
	}
	return pos
}
