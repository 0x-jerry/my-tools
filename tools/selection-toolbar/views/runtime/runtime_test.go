package runtime

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/selection"
	"my-tools/tools/selection-toolbar/selection/placement"
)

func TestRuntimeSelectionShortcutAndReleaseLifecycle(t *testing.T) {
	r, _, p, _ := newRuntimeTest(t)
	if p.win == nil || !p.gesture {
		t.Fatal("activation did not create window or enable triggers")
	}
	if len(p.registered) != 1 || p.registered["Alt+Shift+Space"] == nil {
		t.Fatalf("shortcut not registered: %v", p.registered)
	}
	p.emitSelection("   ")
	if p.win.IsVisible() {
		t.Fatal("empty selection showed toolbar")
	}
	bounds := placement.Rect{X: 300, Y: 200, Width: 100, Height: 20}
	p.emitSelectionAt(selection.Selection{Text: "  hello & world  ", Bounds: bounds, HasBounds: true})
	if !p.win.IsVisible() {
		t.Fatal("selection did not show toolbar")
	}
	if !p.win.hasAnchor || p.win.anchor != bounds {
		t.Fatalf("toolbar anchor = %+v, %v; want %+v", p.win.anchor, p.win.hasAnchor, bounds)
	}
	items, _, _, _ := r.state.Snapshot()
	if len(items) != 1 || items[0].Label != "加入生词本" {
		t.Fatalf("items = %+v", items)
	}
	if got := r.state.Selection(); got != "hello & world" {
		t.Fatalf("selection = %q", got)
	}
	p.win.blur()
	if p.win.IsVisible() {
		t.Fatal("blur did not hide toolbar")
	}

	shortcutBounds := placement.Rect{X: 120, Y: 80, Width: 70, Height: 18}
	p.readSelection = selection.Selection{Text: "shortcut text", Bounds: shortcutBounds, HasBounds: true}
	p.hotkey("Alt+Shift+Space")
	if !p.win.IsVisible() || p.readCalls != 1 {
		t.Fatalf("shortcut did not open toolbar: visible=%v reads=%d", p.win.IsVisible(), p.readCalls)
	}
	if !p.win.hasAnchor || p.win.anchor != shortcutBounds {
		t.Fatalf("shortcut anchor = %+v, %v; want %+v", p.win.anchor, p.win.hasAnchor, shortcutBounds)
	}
	p.hotkey("Alt+Shift+Space")
	if p.win.IsVisible() || p.readCalls != 1 {
		t.Fatal("shortcut did not hide visible toolbar")
	}
	p.readSelection = selection.Selection{Text: "  "}
	p.hotkey("Alt+Shift+Space")
	if p.win.IsVisible() {
		t.Fatal("empty shortcut selection showed toolbar")
	}

	p.emitSelection("outside click")
	p.releaseFn(selection.MouseRelease{X: 1, Y: 1, At: time.Now().Add(-time.Second)})
	if !p.win.IsVisible() {
		t.Fatal("stale release hid toolbar")
	}
	p.win.contains = true
	p.releaseFn(selection.MouseRelease{X: 1, Y: 1, At: time.Now().Add(time.Second)})
	if !p.win.IsVisible() {
		t.Fatal("inside release hid toolbar")
	}
	p.win.contains = false
	p.releaseFn(selection.MouseRelease{X: 1, Y: 1, At: time.Now().Add(2 * time.Second)})
	if p.win.IsVisible() {
		t.Fatal("outside release did not hide toolbar")
	}
}

func TestRuntimeOpenLinkEncodingFailureAndItemLimit(t *testing.T) {
	r, ctrl, p, host := newRuntimeTest(t)
	p.emitSelection(" a&b=c#d\n中文 ")
	r.state.Open(0)
	if len(host.opened) != 1 {
		t.Fatalf("link not opened: %v", host.opened)
	}
	want := "mytools://tool/vocab?action=add&word=a%26b%3Dc%23d%0A%E4%B8%AD%E6%96%87"
	if host.opened[0] != want {
		t.Fatalf("link = %q, want %q", host.opened[0], want)
	}
	if r.visible {
		t.Fatal("successful open kept toolbar visible")
	}

	host.ok = false
	p.emitSelection("keep open")
	r.state.Open(0)
	if !r.visible {
		t.Fatal("failed open hid toolbar")
	}
	_, _, msg, _ := r.state.Snapshot()
	if msg == "" || !strings.Contains(msg, "mytools://tool/vocab") {
		t.Fatalf("failure message = %q", msg)
	}
	if p.win.lastH <= 30 {
		t.Fatalf("error message did not grow window height: %d", p.win.lastH)
	}

	ctrl.RemoveItem(0)
	for i := range controller.MaxItems {
		ctrl.AddItem(controller.Item{
			Label:   fmt.Sprintf("item %d", i),
			Link:    "mytools://tool/other?q={selection}",
			Enabled: true,
		})
	}
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	p.emitSelection("many")
	items, _, _, _ := r.state.Snapshot()
	if len(items) != controller.MaxItems {
		t.Fatalf("items shown = %d, want %d", len(items), controller.MaxItems)
	}
	disabled := items[0]
	disabled.Enabled = false
	ctrl.UpdateItem(0, disabled)
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	items, _, _, _ = r.state.Snapshot()
	if len(items) != controller.MaxItems-1 {
		t.Fatalf("disabled item not filtered: %d", len(items))
	}
}

func TestRuntimeReloadShortcutClipboardAndErrors(t *testing.T) {
	r, ctrl, p, _ := newRuntimeTest(t)
	p.emitSelection("reload me")
	ctrl.UpdateItem(0, controller.Item{Label: "changed", Icon: "link", Link: "mytools://tool/a", Enabled: true})
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	items, _, _, _ := r.state.Snapshot()
	if len(items) != 1 || items[0].Label != "changed" {
		t.Fatalf("visible toolbar not refreshed: %+v", items)
	}

	p.win.blur()
	ctrl.SetAutoTrigger(false)
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	p.emitSelection("ignored")
	if p.win.IsVisible() || p.gesture {
		t.Fatalf("auto trigger off: visible=%v gesture=%v", p.win.IsVisible(), p.gesture)
	}

	ctrl.SetShortcutEnabled(false)
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	if len(p.registered) != 0 || len(p.unregistered) == 0 {
		t.Fatalf("shortcut not unregistered: reg=%v unreg=%v", p.registered, p.unregistered)
	}

	ctrl.SetAutoTrigger(true)
	ctrl.SetListenClipboard(true)
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	p.clipboardText = " copied "
	p.emitClipboard()
	if !p.win.IsVisible() {
		t.Fatal("clipboard change did not show toolbar")
	}
	p.win.blur()
	p.emitClipboard()
	if p.win.IsVisible() {
		t.Fatal("duplicate clipboard text showed toolbar")
	}
	p.clipboardText = "other"
	p.emitClipboard()
	if !p.win.IsVisible() {
		t.Fatal("new clipboard text did not show toolbar")
	}
	p.win.blur()

	ctrl.SetShortcutEnabled(true)
	ctrl.SetShortcut("Alt+F6")
	p.registerErr = errors.New("taken")
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	if ctrl.ShortcutError() != "taken" || len(p.registered) != 0 {
		t.Fatalf("shortcut error = %q reg=%v", ctrl.ShortcutError(), p.registered)
	}
	p.registerErr = nil
	ctrl.SetShortcut("Alt+F7")
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	if ctrl.ShortcutError() != "" || p.registered["Alt+F7"] == nil {
		t.Fatalf("shortcut recovery failed: err=%q reg=%v", ctrl.ShortcutError(), p.registered)
	}
	_ = r
}

func TestRuntimeStopIsIdempotent(t *testing.T) {
	store := openRuntimeStore(t)
	ctrl, err := controller.NewController(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	p := newFakePlatform()
	r, stop := activate(ctrl, &fakeHost{ok: true}, p)
	p.emitSelection("x")
	if !p.win.IsVisible() {
		t.Fatal("toolbar not visible before stop")
	}
	stop()
	stop()
	if !p.selectionStop || !p.clipboardOff || !p.win.closed || p.win.IsVisible() {
		t.Fatalf("stop did not release resources: selection=%v clip=%v closed=%v visible=%v",
			p.selectionStop, p.clipboardOff, p.win.closed, p.win.IsVisible())
	}
	if p.releaseFn != nil || len(p.registered) != 0 {
		t.Fatalf("stop left callbacks: release=%v reg=%v", p.releaseFn != nil, p.registered)
	}
	r.state.Open(0)
	if p.win.IsVisible() {
		t.Fatal("stopped runtime opened toolbar")
	}
	_ = ctrl.Close()
}

func TestRuntimeFollowsShowToolbarLabelSetting(t *testing.T) {
	r, ctrl, p, _ := newRuntimeTest(t)
	p.emitSelection("hello")
	_, _, _, show := r.state.Snapshot()
	if show {
		t.Fatal("default settings should hide labels")
	}
	compact := p.win.lastW
	ctrl.SetShowToolbarLabel(true)
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	_, _, _, show = r.state.Snapshot()
	if !show {
		t.Fatal("toolbar did not follow show labels setting")
	}
	if p.win.lastW <= compact {
		t.Fatalf("toolbar width did not grow with labels: compact=%d wide=%d", compact, p.win.lastW)
	}
	ctrl.SetShowToolbarLabel(false)
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	if _, _, _, show = r.state.Snapshot(); show {
		t.Fatal("toolbar did not hide labels again")
	}
	if p.win.lastW != compact {
		t.Fatalf("toolbar width = %d, want %d", p.win.lastW, compact)
	}
}
