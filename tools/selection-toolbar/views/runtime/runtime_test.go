package runtime

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"my-tools/internal/tool"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/selection"
	"my-tools/tools/selection-toolbar/selection/placement"
)

func TestRuntimeSelectionShortcutAndReleaseLifecycle(t *testing.T) {
	r, _, p, _ := newRuntimeTest(t)
	if p.win != nil || !p.gesture || p.windowCreates != 0 {
		t.Fatalf("activation created window or disabled triggers: win=%v creates=%d gesture=%v", p.win, p.windowCreates, p.gesture)
	}
	if len(p.registered) != 1 || p.registered["Alt+Shift+Space"] == nil {
		t.Fatalf("shortcut not registered: %v", p.registered)
	}
	p.emitSelection("   ")
	if p.win != nil && p.win.IsVisible() {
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
	if len(items) != 1 || items[0].Label != "测试按钮" || items[0].Name != "测试动作" {
		t.Fatalf("items = %+v", items)
	}
	if !p.mouseHook || !p.gesture {
		t.Fatalf("auto trigger should install hook: hook=%v gesture=%v", p.mouseHook, p.gesture)
	}
	if got := r.state.Selection(); got != "hello & world" {
		t.Fatalf("selection = %q", got)
	}
	p.win.blur()
	if p.win.IsVisible() {
		t.Fatal("blur did not hide toolbar")
	}
	if got := r.state.Selection(); got != "" {
		t.Fatalf("hidden toolbar kept selection: %q", got)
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

func TestRuntimeInvokesActionFailureAndItemLimit(t *testing.T) {
	r, ctrl, p, host := newRuntimeTest(t)
	p.emitSelection(" a&b=c#d\n中文 ")
	r.state.Open(0)
	if len(host.catalog.calls) != 1 {
		t.Fatalf("action not invoked: %v", host.catalog.calls)
	}
	if got := host.catalog.calls[0].Selection; got != "a&b=c#d\n中文" {
		t.Fatalf("selection = %q", got)
	}
	if r.visible {
		t.Fatal("successful action kept toolbar visible")
	}

	host.catalog.err = errors.New("disk full")
	p.emitSelection("keep open")
	r.state.Open(0)
	if !r.visible {
		t.Fatal("failed action hid toolbar")
	}
	_, _, msg, _ := r.state.Snapshot()
	if !strings.Contains(msg, "disk full") {
		t.Fatalf("failure message = %q", msg)
	}
	if p.win.lastH <= 30 {
		t.Fatalf("error message did not grow window height: %d", p.win.lastH)
	}
	host.catalog.err = nil

	ctrl.RemoveItem(0)
	for i := range controller.MaxItems {
		ctrl.AddItem(controller.Item{
			Action:  "tool/test/run",
			Label:   fmt.Sprintf("item %d", i),
			Config:  []byte(`{}`),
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
	disabled := ctrl.Draft().Items[0]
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
	if p.registerCalls != 1 || len(p.unregistered) != 0 {
		t.Fatalf("startup shortcut registrations = %d, unregistered = %v", p.registerCalls, p.unregistered)
	}
	if p.clipboardWatchCalls != 0 {
		t.Fatalf("clipboard watched while disabled: %d", p.clipboardWatchCalls)
	}
	p.emitSelection("reload me")
	ctrl.UpdateItem(0, controller.Item{Action: "tool/test/run", Label: "changed", Icon: "link", Config: []byte(`{}`), Enabled: true})
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	if p.registerCalls != 1 || len(p.unregistered) != 0 {
		t.Fatalf("unrelated save churned shortcut: reg=%d unreg=%v", p.registerCalls, p.unregistered)
	}
	if p.clipboardWatchCalls != 0 {
		t.Fatalf("unrelated save watched clipboard: %d", p.clipboardWatchCalls)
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
	if p.win.IsVisible() || p.gesture || p.mouseHook {
		t.Fatalf("auto trigger off: visible=%v gesture=%v hook=%v", p.win.IsVisible(), p.gesture, p.mouseHook)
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
	if p.clipboardWatchCalls != 1 || p.clipboardFn == nil {
		t.Fatalf("clipboard not watched: calls=%d fn=%v", p.clipboardWatchCalls, p.clipboardFn != nil)
	}
	if !p.mouseHook || !p.gesture {
		t.Fatalf("auto trigger restored hook: hook=%v gesture=%v", p.mouseHook, p.gesture)
	}
	ctrl.SetShowToolbarLabel(true)
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	if p.clipboardWatchCalls != 1 {
		t.Fatalf("unrelated save re-subscribed clipboard: %d", p.clipboardWatchCalls)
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
	attempts := p.registerCalls
	ctrl.SetShowToolbarLabel(false)
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	if p.registerCalls != attempts {
		t.Fatalf("failed shortcut retried on unrelated save: %d -> %d", attempts, p.registerCalls)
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
	ctrl.AddItem(controller.Item{Action: "tool/test/run", Config: []byte(`{}`), Enabled: true})
	ctrl.SetListenClipboard(true)
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	host := &fakeHost{catalog: &fakeCatalog{actions: []tool.ActionInfo{{
		ID: "tool/test/run", Name: func() string { return "测试动作" },
	}}}}
	r, stop := activate(ctrl, host, p)
	p.emitSelection("x")
	if !p.win.IsVisible() {
		t.Fatal("toolbar not visible before stop")
	}
	stop()
	stop()
	if !p.selectionStop || !p.clipboardOff || p.clipboardFn != nil || !p.win.closed || p.win.IsVisible() {
		t.Fatalf("stop did not release resources: selection=%v clip=%v/%v closed=%v visible=%v",
			p.selectionStop, p.clipboardOff, p.clipboardFn != nil, p.win.closed, p.win.IsVisible())
	}
	if p.releaseFn != nil || len(p.registered) != 0 || p.mouseHook {
		t.Fatalf("stop left callbacks: release=%v reg=%v hook=%v", p.releaseFn != nil, p.registered, p.mouseHook)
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

func TestRuntimeIdleClosesWindowAndRecreates(t *testing.T) {
	r, _, p, _ := newRuntimeTest(t)
	var scheduled func()
	cancelled := 0
	r.after = func(_ time.Duration, fn func()) func() {
		scheduled = fn
		return func() { cancelled++ }
	}
	p.emitSelection("first")
	if p.windowCreates != 1 || p.win == nil || !p.win.IsVisible() {
		t.Fatalf("first selection did not create window: creates=%d win=%v", p.windowCreates, p.win)
	}
	first := p.win
	p.win.blur()
	if scheduled == nil {
		t.Fatal("hide did not schedule idle close")
	}
	scheduled()
	scheduled = nil
	if !first.closed {
		t.Fatal("idle close did not destroy window")
	}
	if r.win != nil {
		t.Fatal("runtime kept destroyed window")
	}
	p.emitSelection("second")
	if p.windowCreates != 2 || p.win == nil || p.win == first || !p.win.IsVisible() {
		t.Fatalf("second selection did not recreate window: creates=%d win=%v", p.windowCreates, p.win)
	}
	p.win.blur()
	if cancelled == 0 {
		t.Fatal("showing again did not cancel previous idle close")
	}
}
