package runtime

import (
	"encoding/json"
	"errors"
	"log"
	"strings"
	"sync/atomic"
	"time"

	"my-tools/internal/tool"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/locales"
	"my-tools/tools/selection-toolbar/selection"
	"my-tools/tools/selection-toolbar/selection/placement"
	"my-tools/tools/selection-toolbar/views/toolbar"
)

// Runtime wires system triggers to the floating toolbar window.
type Runtime struct {
	ctrl     *controller.Controller
	host     tool.Host
	platform Platform
	state    *State
	win      Window

	stopped            atomic.Bool
	anchor             placement.Rect
	hasAnchor          bool
	reloading          bool
	visible            bool
	shownAt            time.Time
	lastClipboard      clipboardDigest
	registeredShortcut string
	shortcutTarget     string
	locale             string
	clipboardOff       func()
	unwatch            func()
	closeCancel        func()
	after              func(time.Duration, func()) func()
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
		after: func(d time.Duration, fn func()) func() {
			t := time.AfterFunc(d, fn)
			return func() { t.Stop() }
		},
	}
	r.state.SetCallbacks(r.open, r.hide, r.layout)

	platform.SelectionStart(func(result selection.Selection) {
		platform.Post(func() { r.onSelection(result) })
	})
	platform.OnRelease(func(ev selection.MouseRelease) {
		platform.Post(func() { r.onRelease(ev) })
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
	r.shortcutTarget = ""
	r.platform.OnRelease(nil)
	r.platform.SelectionStop()
	r.cancelWindowClose()
	r.visible = false
	r.state.Clear()
	r.destroyWindow()
}

func (r *Runtime) displayItems(settings controller.Settings) []toolbar.DisplayItem {
	var catalog tool.ActionCatalog
	if r.host != nil {
		catalog = r.host.ActionCatalog()
	}
	infos := map[string]tool.ActionInfo{}
	if catalog != nil {
		for _, info := range catalog.Actions() {
			infos[info.ID] = info
		}
	}
	items := make([]toolbar.DisplayItem, 0, len(settings.Items))
	for _, item := range settings.Items {
		if !item.Enabled {
			continue
		}
		info, ok := infos[item.Action]
		if !ok {
			continue
		}
		name := ""
		if info.Name != nil {
			name = info.Name()
		}
		label := item.Label
		if label == "" {
			label = name
		}
		items = append(items, toolbar.DisplayItem{
			Label: label, Name: name, Icon: item.Icon,
			Action: item.Action, Config: append([]byte(nil), item.Config...),
		})
		if len(items) == controller.MaxItems {
			break
		}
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
	r.syncShortcut(settings)
	r.syncClipboard(settings)
	if r.visible && r.win != nil {
		items := r.displayItems(settings)
		if len(items) == 0 {
			r.hide()
			return
		}
		r.state.Refresh(items, settings.ShowToolbarLabel)
	}
	r.syncMouseHook(settings)
}

func (r *Runtime) syncShortcut(settings controller.Settings) {
	acc := strings.TrimSpace(settings.Shortcut)
	if !settings.ShortcutEnabled {
		acc = ""
	}
	if acc == r.shortcutTarget {
		return
	}
	if r.registeredShortcut != "" {
		r.platform.UnregisterShortcut(r.registeredShortcut)
		r.registeredShortcut = ""
	}
	r.shortcutTarget = acc
	if acc == "" {
		r.ctrl.SetShortcutError("")
		return
	}
	if err := r.platform.RegisterShortcut(acc, func() {
		r.platform.Post(r.toggleShortcut)
	}); err != nil {
		log.Printf("selection-toolbar: shortcut register %q failed: %v", acc, err)
		r.ctrl.SetShortcutError(err.Error())
		return
	}
	r.registeredShortcut = acc
	r.ctrl.SetShortcutError("")
}

func (r *Runtime) syncClipboard(settings controller.Settings) {
	want := settings.AutoTrigger && settings.ListenClipboard
	if want {
		if r.clipboardOff == nil {
			r.clipboardOff = r.platform.ClipboardWatch(func() {
				r.platform.Post(r.onClipboard)
			})
		}
		return
	}
	if r.clipboardOff != nil {
		r.clipboardOff()
		r.clipboardOff = nil
	}
}

func (r *Runtime) syncMouseHook(settings controller.Settings) {
	r.platform.SetGesture(settings.AutoTrigger)
	r.platform.SetMouseHook(settings.AutoTrigger || r.visible)
}

func (r *Runtime) toggleShortcut() {
	if r.stopped.Load() {
		return
	}
	if r.visible {
		r.hide()
		return
	}
	r.platform.ReadSelection(func(result selection.Selection) {
		r.platform.Post(func() { r.showSelection(result) })
	})
}

func (r *Runtime) onSelection(result selection.Selection) {
	if r.stopped.Load() || !r.ctrl.Settings().AutoTrigger {
		return
	}
	r.showSelection(result)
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
	if text == "" || r.lastClipboard.matches(text) {
		return
	}
	r.lastClipboard = digestClipboard(text)
	r.showText(text)
}

func (r *Runtime) showText(text string) {
	r.showSelection(selection.Selection{Text: text})
}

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
	r.win.Show()
	r.win.Focus()
	r.win.Invalidate()
}

func (r *Runtime) hide() {
	wasVisible := r.visible
	r.visible = false
	if wasVisible && !r.stopped.Load() {
		r.syncMouseHook(r.ctrl.Settings())
	}
	r.state.ClearSelection()
	if r.win != nil {
		r.win.Hide()
		r.scheduleWindowClose()
	}
}

func (r *Runtime) onRelease(ev selection.MouseRelease) {
	if !r.visible || r.win == nil || !ev.At.After(r.shownAt) {
		return
	}
	if !r.win.Contains(ev.X, ev.Y) {
		r.hide()
	}
}

func (r *Runtime) open(_ int, item toolbar.DisplayItem) string {
	m := locales.In(r.locale)
	if r.host == nil {
		return m.SelectionToolbarErrorActionUnavailable()
	}
	catalog := r.host.ActionCatalog()
	if catalog == nil {
		return m.SelectionToolbarErrorActionUnavailable()
	}
	err := catalog.Invoke(item.Action, tool.ActionRequest{
		Selection: r.state.Selection(),
		Config:    append(json.RawMessage(nil), item.Config...),
	})
	if err == nil {
		return ""
	}
	if errors.Is(err, tool.ErrActionUnavailable) {
		return m.SelectionToolbarErrorActionUnavailable()
	}
	return m.SelectionToolbarErrorActionFailed(err.Error())
}

func (r *Runtime) layout() {
	if r.win == nil {
		return
	}
	items, _, message, showToolbarLabel := r.state.Snapshot()
	width := 180
	if len(items) > 0 {
		width = 0
		for i, item := range items {
			if i > 0 {
				width++
			}
			width += itemWidth(item.Label, showToolbarLabel)
		}
	}
	minWidth := 80
	if !showToolbarLabel {
		minWidth = 31
	}
	if width < minWidth {
		width = minWidth
	}
	height := toolbar.ItemHeight
	if message != "" {
		height += toolbar.ErrorGap + toolbar.ErrorHeight
		if width < 220 {
			width = 220
		}
	}
	edgePad := toolbar.Pad + toolbar.TooltipSpace
	r.win.Place(WindowLayout{
		Width:  width + 2*edgePad,
		Height: edgePad + height + toolbar.Pad,
		Pane: placement.Rect{
			X:      edgePad,
			Y:      edgePad,
			Width:  width,
			Height: toolbar.ItemHeight,
		},
	}, r.anchor, r.hasAnchor)
	r.win.Invalidate()
}

func itemWidth(label string, showToolbarLabel bool) int {
	if !showToolbarLabel {
		return 31
	}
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
