package runtime

import (
	"log"
	"strings"
	"sync/atomic"
	"time"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"
	"my-tools/tools/selection-toolbar/selection"
)

// Runtime wires system triggers to the floating toolbar window.
type Runtime struct {
	ctrl     *controller.Controller
	host     tool.Host
	platform Platform
	state    *State
	win      Window

	stopped            atomic.Bool
	reloading          bool
	visible            bool
	shownAt            time.Time
	lastClipboard      string
	registeredShortcut string
	locale             string
	clipboardOff       func()
	unwatch            func()
}

// Activate starts the selection toolbar runtime with the OS platform.
func Activate(ctrl *controller.Controller, host tool.Host) (func(), error) {
	return ActivateWith(ctrl, host, mygoPlatform{})
}

// ActivateWith starts the runtime with injected platform dependencies.
func ActivateWith(ctrl *controller.Controller, host tool.Host, platform Platform) (func(), error) {
	_, stop := activate(ctrl, host, platform)
	return stop, nil
}

func activate(ctrl *controller.Controller, host tool.Host, platform Platform) (*Runtime, func()) {
	r := &Runtime{
		ctrl:     ctrl,
		host:     host,
		platform: platform,
		state:    NewState(),
	}
	r.state.SetCallbacks(r.open, r.hide, r.layout)
	r.win = platform.NewWindow(r.render)
	r.win.OnBlur(func() { platform.Post(r.hide) })

	platform.SelectionStart(func(text string) {
		platform.Post(func() { r.onSelection(text) })
	})
	platform.OnRelease(func(ev selection.MouseRelease) {
		platform.Post(func() { r.onRelease(ev) })
	})
	r.clipboardOff = platform.ClipboardWatch(func() {
		platform.Post(r.onClipboard)
	})
	r.unwatch = ctrl.Subscribe(func() {
		platform.Post(r.reload)
	})
	r.reload()
	return r, r.Stop
}

func (r *Runtime) Stop() {
	if !r.stopped.CompareAndSwap(false, true) {
		return
	}
	if r.unwatch != nil {
		r.unwatch()
		r.unwatch = nil
	}
	if r.clipboardOff != nil {
		r.clipboardOff()
		r.clipboardOff = nil
	}
	if r.registeredShortcut != "" {
		r.platform.UnregisterShortcut(r.registeredShortcut)
		r.registeredShortcut = ""
	}
	r.platform.OnRelease(nil)
	r.platform.SelectionStop()
	if r.win != nil {
		r.win.Hide()
		r.win.Close()
		r.win = nil
	}
	r.visible = false
}

func enabledItems(settings controller.Settings) []controller.Item {
	items := make([]controller.Item, 0, len(settings.Items))
	for _, item := range settings.Items {
		if item.Enabled {
			items = append(items, item)
		}
	}
	if len(items) > controller.MaxItems {
		items = items[:controller.MaxItems]
	}
	return items
}

func (r *Runtime) reload() {
	if r.stopped.Load() || r.reloading {
		return
	}
	r.reloading = true
	defer func() { r.reloading = false }()

	settings := r.ctrl.Settings()
	if r.registeredShortcut != "" {
		r.platform.UnregisterShortcut(r.registeredShortcut)
		r.registeredShortcut = ""
	}
	shortcut := strings.TrimSpace(settings.Shortcut)
	if settings.ShortcutEnabled && shortcut != "" {
		acc := shortcut
		if err := r.platform.RegisterShortcut(acc, func() {
			r.platform.Post(r.toggleShortcut)
		}); err != nil {
			r.ctrl.SetShortcutError(err.Error())
		} else {
			r.registeredShortcut = acc
			r.ctrl.SetShortcutError("")
		}
	} else {
		r.ctrl.SetShortcutError("")
	}
	r.platform.SetGesture(settings.AutoTrigger && settings.MouseGesture)
	r.platform.SetSelectionEvents(settings.AutoTrigger && settings.SelectionEvents)
	if r.visible && r.win != nil {
		r.state.Refresh(enabledItems(settings))
	}
}

func (r *Runtime) toggleShortcut() {
	if r.stopped.Load() {
		return
	}
	if r.visible {
		r.hide()
		return
	}
	r.platform.ReadSelection(func(text string) {
		r.platform.Post(func() { r.showText(text) })
	})
}

func (r *Runtime) onSelection(text string) {
	if r.stopped.Load() || !r.ctrl.Settings().AutoTrigger {
		return
	}
	r.showText(text)
}

func (r *Runtime) onClipboard() {
	if r.stopped.Load() {
		return
	}
	settings := r.ctrl.Settings()
	if !settings.AutoTrigger || !settings.ListenClipboard {
		return
	}
	text := strings.TrimSpace(r.platform.ReadClipboard())
	if text == "" || text == r.lastClipboard {
		return
	}
	r.lastClipboard = text
	r.showText(text)
}

func (r *Runtime) showText(text string) {
	text = strings.TrimSpace(text)
	if text == "" || r.stopped.Load() || r.win == nil {
		return
	}
	r.state.Show(enabledItems(r.ctrl.Settings()), text)
	r.visible = true
	r.shownAt = time.Now()
	r.win.Show()
	r.win.Focus()
	r.win.Invalidate()
}

func (r *Runtime) hide() {
	if r.win != nil {
		r.win.Hide()
	}
	r.visible = false
}

func (r *Runtime) onRelease(ev selection.MouseRelease) {
	if !r.visible || r.win == nil || !ev.At.After(r.shownAt) {
		return
	}
	if !r.win.Contains(ev.X, ev.Y) {
		r.hide()
	}
}

func (r *Runtime) open(_ int, item controller.Item) string {
	link, err := controller.BuildLinkForItem(item, r.state.Selection())
	if err != nil {
		log.Printf("selection-toolbar: build link: %v", err)
		m := locales.In(r.locale)
		return m.SelectionToolbarToolbarLinkFailed(m.SelectionToolbarErrorTemplateInvalid())
	}
	if r.host == nil || !r.host.OpenLink(link) {
		log.Printf("selection-toolbar: open link failed: %s", link)
		m := locales.In(r.locale)
		return m.SelectionToolbarToolbarLinkFailed(link)
	}
	return ""
}

func (r *Runtime) layout() {
	if r.win == nil {
		return
	}
	items, _, message := r.state.Snapshot()
	width := 180
	if len(items) > 0 {
		width = 0
		for i, item := range items {
			if i > 0 {
				width++
			}
			width += itemWidth(item.Label)
		}
	}
	if width < 80 {
		width = 80
	}
	height := components.ToolbarItemHeight
	if message != "" {
		height += components.ToolbarErrorGap + components.ToolbarErrorHeight
		if width < 220 {
			width = 220
		}
	}
	r.win.Place(width, height, components.ToolbarPad, false)
	r.win.Invalidate()
}

func itemWidth(label string) int {
	width := 20 + 15 + 5
	for _, r := range label {
		if r > 127 {
			width += 13
		} else {
			width += 7
		}
	}
	if width < 64 {
		return 64
	}
	return width
}
