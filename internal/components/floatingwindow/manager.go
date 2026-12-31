package floatingwindow

import "sync"

type Config struct {
	Platform      Platform
	Title         func() string
	Width, Height int
	Content       func()
	Pinned        func() bool
	DestroyOnBlur func() bool
	OnClose       func()
	OnStop        func()
}

type Manager struct {
	cfg Config

	mu      sync.Mutex
	win     Window
	stopped bool
}

func New(cfg Config) *Manager {
	if cfg.Platform == nil {
		cfg.Platform = DefaultPlatform()
	}
	return &Manager{cfg: cfg}
}

func (m *Manager) Stopped() bool {
	if m == nil {
		return true
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stopped
}

func (m *Manager) Post(fn func()) {
	if m == nil || fn == nil {
		return
	}
	m.cfg.Platform.Post(fn)
}

func (m *Manager) Show() {
	if m == nil {
		return
	}
	m.Post(func() {
		if !m.Stopped() {
			m.ShowNow()
		}
	})
}

func (m *Manager) ShowNow() {
	if m == nil || !m.ensureWindow() {
		return
	}
	m.mu.Lock()
	win := m.win
	m.mu.Unlock()
	if win == nil {
		return
	}
	cx, cy := m.cfg.Platform.Cursor()
	area := m.cfg.Platform.WorkArea(cx, cy)
	x, y := Place(cx, cy, area, m.cfg.Width, m.cfg.Height)
	win.SetPosition(x, y)
	if m.cfg.Pinned != nil {
		win.SetAlwaysOnTop(m.cfg.Pinned())
	}
	win.Show()
}

func (m *Manager) HideNow() {
	if m == nil {
		return
	}
	m.mu.Lock()
	win := m.win
	m.mu.Unlock()
	if win != nil {
		win.Hide()
	}
}

func (m *Manager) ApplyPin() {
	if m == nil || m.cfg.Pinned == nil {
		return
	}
	m.mu.Lock()
	win := m.win
	stopped := m.stopped
	m.mu.Unlock()
	if win != nil && !stopped {
		win.SetAlwaysOnTop(m.cfg.Pinned())
	}
}

func (m *Manager) Stop() {
	if m == nil {
		return
	}
	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return
	}
	m.stopped = true
	win := m.win
	m.win = nil
	m.mu.Unlock()
	m.cfg.Platform.Post(func() {
		if win != nil {
			win.Hide()
			win.Destroy()
		}
		if m.cfg.OnStop != nil {
			m.cfg.OnStop()
		}
	})
}

func (m *Manager) ensureWindow() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.stopped {
		return false
	}
	if m.win != nil {
		return true
	}
	win := m.cfg.Platform.NewWindow(Options{
		Title:  m.cfg.Title,
		Width:  m.cfg.Width,
		Height: m.cfg.Height,
	}, m.cfg.Content)
	if win == nil {
		return false
	}
	if m.cfg.OnClose != nil {
		win.OnClose(m.cfg.OnClose)
	}
	win.OnBlur(func() {
		m.cfg.Platform.Post(m.handleBlur)
	})
	if m.cfg.Pinned != nil {
		win.SetAlwaysOnTop(m.cfg.Pinned())
	}
	m.win = win
	return true
}

func (m *Manager) handleBlur() {
	if m.Stopped() {
		return
	}
	if m.cfg.DestroyOnBlur == nil || !m.cfg.DestroyOnBlur() {
		return
	}
	m.destroyNow()
}

func (m *Manager) destroyNow() {
	m.mu.Lock()
	win := m.win
	m.win = nil
	m.mu.Unlock()
	if win != nil {
		win.Hide()
		win.Destroy()
	}
}

func Place(cursorX, cursorY int, area Rect, width, height int) (int, int) {
	offset := 12
	x := cursorX + offset
	y := cursorY + offset
	if x+width > area.X+area.Width {
		x = cursorX - width - offset
	}
	if y+height > area.Y+area.Height {
		y = cursorY - height - offset
	}
	x = clamp(x, area.X, area.X+max(area.Width-width, 0))
	y = clamp(y, area.Y, area.Y+max(area.Height-height, 0))
	return x, y
}

func clamp(v, low, high int) int {
	if v < low {
		return low
	}
	if v > high {
		return high
	}
	return v
}
