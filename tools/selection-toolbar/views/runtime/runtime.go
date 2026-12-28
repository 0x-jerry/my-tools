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
	log.Printf("selection-toolbar: runtime activating")
	r := &Runtime{
		ctrl:     ctrl,
		host:     host,
		platform: platform,
		state:    NewState(),
	}
	r.state.SetCallbacks(r.open, r.hide, r.layout)
	r.win = platform.NewWindow(func() { toolbar.View(r.state, r.hide, func(locale string) { r.locale = locale }) })
	r.win.OnBlur(func() {
		log.Printf("selection-toolbar: window blur")
		platform.Post(r.hide)
	})

	platform.SelectionStart(func(result selection.Selection) {
		log.Printf("selection-toolbar: native selection callback len=%d", len(result.Text))
		platform.Post(func() { r.onSelection(result) })
	})
	platform.OnRelease(func(ev selection.MouseRelease) {
		platform.Post(func() { r.onRelease(ev) })
	})
	r.clipboardOff = platform.ClipboardWatch(func() {
		log.Printf("selection-toolbar: clipboard changed")
		platform.Post(r.onClipboard)
	})
	r.unwatch = ctrl.Subscribe(func() {
		log.Printf("selection-toolbar: config changed")
		platform.Post(r.reload)
	})
	r.reload()
	log.Printf("selection-toolbar: runtime activated")
	return r, r.Stop
}

func (r *Runtime) Stop() {
	if !r.stopped.CompareAndSwap(false, true) {
		return
	}
	log.Printf("selection-toolbar: runtime stopping")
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
	log.Printf("selection-toolbar: runtime stopped")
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
		label := item.Label
		if label == "" && info.Name != nil {
			label = info.Name()
		}
		description := ""
		if info.Description != nil {
			description = info.Description()
		}
		items = append(items, toolbar.DisplayItem{
			Label: label, Description: description, Icon: item.Icon,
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
	log.Printf("selection-toolbar: reload shortcutEnabled=%v shortcut=%q autoTrigger=%v items=%d", settings.ShortcutEnabled, settings.Shortcut, settings.AutoTrigger, len(settings.Items))
	if r.registeredShortcut != "" {
		r.platform.UnregisterShortcut(r.registeredShortcut)
		r.registeredShortcut = ""
	}
	shortcut := strings.TrimSpace(settings.Shortcut)
	if settings.ShortcutEnabled && shortcut != "" {
		acc := shortcut
		if err := r.platform.RegisterShortcut(acc, func() {
			log.Printf("selection-toolbar: shortcut triggered %q", acc)
			r.platform.Post(r.toggleShortcut)
		}); err != nil {
			log.Printf("selection-toolbar: shortcut register %q failed: %v", acc, err)
			r.ctrl.SetShortcutError(err.Error())
		} else {
			r.registeredShortcut = acc
			log.Printf("selection-toolbar: shortcut registered %q", acc)
			r.ctrl.SetShortcutError("")
		}
	} else {
		r.ctrl.SetShortcutError("")
	}
	r.platform.SetGesture(settings.AutoTrigger)
	if r.visible && r.win != nil {
		items := r.displayItems(settings)
		if len(items) == 0 {
			r.hide()
		} else {
			r.state.Refresh(items, settings.ShowToolbarLabel)
		}
	}
}

func (r *Runtime) toggleShortcut() {
	if r.stopped.Load() {
		return
	}
	log.Printf("selection-toolbar: toggle shortcut visible=%v", r.visible)
	if r.visible {
		r.hide()
		return
	}
	r.platform.ReadSelection(func(result selection.Selection) {
		log.Printf("selection-toolbar: shortcut selection len=%d", len(result.Text))
		r.platform.Post(func() { r.showSelection(result) })
	})
}

func (r *Runtime) onSelection(result selection.Selection) {
	if r.stopped.Load() || !r.ctrl.Settings().AutoTrigger {
		log.Printf("selection-toolbar: selection ignored stopped=%v autoTrigger=%v", r.stopped.Load(), r.ctrl.Settings().AutoTrigger)
		return
	}
	log.Printf("selection-toolbar: selection received len=%d", len(result.Text))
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
	if text == "" || text == r.lastClipboard {
		return
	}
	r.lastClipboard = text
	log.Printf("selection-toolbar: clipboard selection len=%d", len(text))
	r.showText(text)
}

func (r *Runtime) showText(text string) {
	r.showSelection(selection.Selection{Text: text})
}

func (r *Runtime) showSelection(result selection.Selection) {
	text := strings.TrimSpace(result.Text)
	if text == "" || r.stopped.Load() || r.win == nil {
		return
	}
	settings := r.ctrl.Settings()
	items := r.displayItems(settings)
	if len(items) == 0 {
		return
	}
	r.anchor = result.Bounds
	r.hasAnchor = result.HasBounds
	log.Printf("selection-toolbar: showing toolbar len=%d items=%d", len(text), len(items))
	r.state.Show(items, text, settings.ShowToolbarLabel)
	r.visible = true
	r.shownAt = time.Now()
	r.win.Show()
	r.win.Focus()
	r.win.Invalidate()
}

func (r *Runtime) hide() {
	if r.win != nil {
		if r.visible {
			log.Printf("selection-toolbar: hiding toolbar")
		}
		r.win.Hide()
	}
	r.visible = false
}

func (r *Runtime) onRelease(ev selection.MouseRelease) {
	if !r.visible || r.win == nil || !ev.At.After(r.shownAt) {
		return
	}
	if !r.win.Contains(ev.X, ev.Y) {
		log.Printf("selection-toolbar: click outside toolbar, hiding")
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
