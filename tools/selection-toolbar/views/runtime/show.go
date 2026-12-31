package runtime

import (
	"strings"
	"time"

	"my-tools/tools/selection-toolbar/selection"
)

func (r *Runtime) showSelection(result selection.Selection) {
	text := strings.TrimSpace(result.Text)
	if text == "" || r.stopped.Load() {
		return
	}
	settings := r.ctrl.Settings()
	items := r.displayItems(settings)
	if len(items) == 0 {
		return
	}
	if !r.ensureWindow() {
		return
	}
	r.cancelWindowClose()
	r.anchor = result.Bounds
	r.hasAnchor = result.HasBounds
	r.visible = true
	r.syncMouseHook(settings)
	r.state.Show(items, text, settings.ShowToolbarLabel)
	r.shownAt = time.Now()
	r.win.ShowInactive()
	r.win.Invalidate()
}
