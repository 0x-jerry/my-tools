//go:build !windows

package input

func start(Mask, func(func()), func(Event)) (Session, error) {
	return nil, ErrUnsupported
}

func layoutChar(uint32) string { return "" }

// ForegroundMonitor reports the foreground window's monitor.
func ForegroundMonitor() (Monitor, bool) { return Monitor{}, false }

// MonitorAtPoint reports the monitor containing a physical screen point.
func MonitorAtPoint(x, y int) (Monitor, bool) { return Monitor{}, false }

// MonitorByID returns physical details for a monitor handle.
func MonitorByID(id int64) (Monitor, bool) { return Monitor{}, false }
