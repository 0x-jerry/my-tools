package runtime

import (
	stdruntime "runtime"
	"time"

	"my-tools/internal/components/nativewindow"
	"my-tools/tools/input-visualizer/input"
	"my-tools/tools/input-visualizer/presentation"
	"my-tools/tools/input-visualizer/views/overlay"
)

// Surface is the overlay window manager used by the runtime.
type Surface interface {
	Render(snapshot presentation.Snapshot, now time.Time)
	SetHighlightColor(color string)
	Clear()
	Close()
}

// Platform abstracts capture, timing and surfaces for tests.
type Platform interface {
	Supported() bool
	Post(fn func())
	Now() time.Time
	After(d time.Duration, fn func()) func()
	StartCapture(mask input.Mask, post func(func()), deliver func(input.Event)) (input.Session, error)
	ForegroundDisplayID() int64
	PointDisplayID(x, y int) int64
	NewSurface(opts overlay.Options) Surface
	OnDisplaysChanged(fn func()) func()
}

type osPlatform struct{}

func (osPlatform) Supported() bool { return stdruntime.GOOS == "windows" }

func (osPlatform) Post(fn func()) { nativewindow.Post(fn) }

func (osPlatform) Now() time.Time { return time.Now() }

func (osPlatform) After(d time.Duration, fn func()) func() {
	t := time.AfterFunc(d, fn)
	return func() { t.Stop() }
}

func (osPlatform) StartCapture(mask input.Mask, post func(func()), deliver func(input.Event)) (input.Session, error) {
	return input.Start(mask, post, deliver)
}

func (osPlatform) ForegroundDisplayID() int64 {
	mon, ok := input.ForegroundMonitor()
	if !ok {
		return 0
	}
	return mon.ID
}

func (osPlatform) PointDisplayID(x, y int) int64 {
	mon, ok := input.MonitorAtPoint(x, y)
	if !ok {
		return 0
	}
	return mon.ID
}

func (osPlatform) NewSurface(opts overlay.Options) Surface {
	return overlay.NewDefault(opts)
}

func (osPlatform) OnDisplaysChanged(fn func()) func() {
	return nativewindow.OnDisplaysChanged(fn)
}
