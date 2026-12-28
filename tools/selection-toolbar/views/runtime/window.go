package runtime

import (
	"time"

	"my-tools/tools/selection-toolbar/views/toolbar"
)

const toolbarIdleClose = 30 * time.Second

func (r *Runtime) ensureWindow() bool {
	if r.win != nil {
		return true
	}
	r.win = r.platform.NewWindow(func() { toolbar.View(r.state, r.hide, func(locale string) { r.locale = locale }) })
	if r.win == nil {
		return false
	}
	r.win.OnBlur(func() {
		r.platform.Post(r.hide)
	})
	return true
}

func (r *Runtime) cancelWindowClose() {
	if r.closeCancel != nil {
		r.closeCancel()
		r.closeCancel = nil
	}
}

func (r *Runtime) scheduleWindowClose() {
	r.cancelWindowClose()
	if r.stopped.Load() || r.win == nil {
		return
	}
	after := r.after
	if after == nil {
		after = func(d time.Duration, fn func()) func() {
			t := time.AfterFunc(d, fn)
			return func() { t.Stop() }
		}
	}
	r.closeCancel = after(toolbarIdleClose, func() {
		r.platform.Post(r.releaseWindow)
	})
}

func (r *Runtime) releaseWindow() {
	r.cancelWindowClose()
	if r.visible || r.stopped.Load() {
		return
	}
	r.destroyWindow()
}

func (r *Runtime) destroyWindow() {
	if r.win == nil {
		return
	}
	win := r.win
	r.win = nil
	win.Destroy()
}
