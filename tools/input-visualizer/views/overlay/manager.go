package overlay

import (
	"time"

	"my-tools/tools/input-visualizer/controller"
	"my-tools/tools/input-visualizer/presentation"
)

// Options selects overlay visibility and placement.
type Options struct {
	ShowKeyboard bool
	ShowMouse    bool
	Position     string
}

type overlayWindow struct {
	win   Window
	state *overlayState
	shown bool
}

// Manager owns the single overlay window and places it from snapshots.
type Manager struct {
	platform Platform
	opts     Options
	window   *overlayWindow
	closed   bool
}

// New creates a manager and prewarms the overlay window when needed.
func New(platform Platform, opts Options) *Manager {
	if opts.Position == "" {
		opts.Position = controller.PositionBottom
	}
	m := &Manager{platform: platform, opts: opts}
	if opts.ShowKeyboard || opts.ShowMouse {
		m.ensureWindow()
	}
	return m
}

// NewDefault creates a manager with the real MyGo platform.
func NewDefault(opts Options) *Manager {
	return New(mygoPlatform{}, opts)
}

func (m *Manager) ensureWindow() *overlayWindow {
	if m.window != nil {
		return m.window
	}
	state := newOverlayState()
	win := m.platform.NewWindow(WindowOverlay, func() { OverlayView(state) })
	m.window = &overlayWindow{win: win, state: state}
	return m.window
}

// Render updates the overlay window from a snapshot.
func (m *Manager) Render(snap presentation.Snapshot, now time.Time) {
	if m.closed {
		return
	}
	if !m.opts.ShowKeyboard && !m.opts.ShowMouse {
		m.hide()
		return
	}
	displays := m.platform.Displays()
	if len(displays) == 0 {
		m.hide()
		return
	}
	view := buildOverlay(snap, m.opts.ShowKeyboard, m.opts.ShowMouse, now)
	if view.Width == 0 || view.Height == 0 {
		m.hide()
		return
	}
	display, ok := findDisplay(displays, snapshotDisplayID(snap))
	if !ok {
		m.hide()
		return
	}
	win := m.ensureWindow()
	win.state.Set(view)
	win.win.SetContentSize(view.Width, view.Height)
	x, y := placeInWork(display.Work, view.Width, view.Height, m.opts.Position)
	win.win.SetPosition(x, y)
	if !win.shown {
		win.win.ShowInactive()
		win.shown = true
	}
	win.win.Invalidate()
}

// Clear hides the overlay without destroying its window.
func (m *Manager) Clear() {
	if m.closed {
		return
	}
	m.hide()
}

func (m *Manager) hide() {
	if m.window != nil && m.window.shown {
		m.window.win.Hide()
		m.window.shown = false
	}
}

// Close destroys the overlay window.
func (m *Manager) Close() {
	if m.closed {
		return
	}
	m.closed = true
	m.hide()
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

func findDisplay(displays []Display, id int64) (Display, bool) {
	if len(displays) == 0 {
		return Display{}, false
	}
	for _, display := range displays {
		if display.ID == id {
			return display, true
		}
	}
	return displays[0], true
}

func placeInWork(work Rect, width, height int, position string) (int, int) {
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

func clampPos(work Rect, width, height, x, y int) (int, int) {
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
