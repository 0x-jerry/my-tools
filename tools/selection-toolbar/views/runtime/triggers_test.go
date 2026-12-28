package runtime

import (
	"testing"
	"time"

	"my-tools/tools/selection-toolbar/selection"
	"my-tools/tools/selection-toolbar/selection/placement"
)

func TestRuntimeOnDemandTriggersAndShortcutLifecycle(t *testing.T) {
	r, ctrl, p, _ := newRuntimeTest(t)
	if !p.mouseHook || !p.gesture {
		t.Fatalf("default auto trigger: hook=%v gesture=%v", p.mouseHook, p.gesture)
	}
	if p.clipboardWatchCalls != 0 || p.clipboardFn != nil {
		t.Fatalf("clipboard watched by default: calls=%d fn=%v", p.clipboardWatchCalls, p.clipboardFn != nil)
	}
	if p.registerCalls != 1 || p.registered["Alt+Shift+Space"] == nil {
		t.Fatalf("shortcut not registered once: calls=%d reg=%v", p.registerCalls, p.registered)
	}

	ctrl.SetAutoTrigger(false)
	ctrl.SetListenClipboard(true)
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	if p.mouseHook || p.gesture || p.clipboardWatchCalls != 0 {
		t.Fatalf("disabled auto trigger kept listeners: hook=%v gesture=%v clipboard=%d",
			p.mouseHook, p.gesture, p.clipboardWatchCalls)
	}

	p.readSelection = selection.Selection{Text: "manual", Bounds: placement.Rect{X: 10, Y: 20, Width: 30, Height: 10}, HasBounds: true}
	p.hotkey("Alt+Shift+Space")
	if !p.win.IsVisible() || !p.mouseHook || p.gesture {
		t.Fatalf("shortcut with auto trigger off: visible=%v hook=%v gesture=%v",
			p.win.IsVisible(), p.mouseHook, p.gesture)
	}
	p.hotkey("Alt+Shift+Space")
	if p.win.IsVisible() || p.mouseHook {
		t.Fatalf("shortcut hide left hook: visible=%v hook=%v", p.win.IsVisible(), p.mouseHook)
	}

	p.hotkey("Alt+Shift+Space")
	p.releaseFn(selection.MouseRelease{X: 1, Y: 1, At: time.Now().Add(time.Second)})
	if p.win.IsVisible() || p.mouseHook {
		t.Fatalf("outside release left hook: visible=%v hook=%v", p.win.IsVisible(), p.mouseHook)
	}

	ctrl.SetAutoTrigger(true)
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	if !p.mouseHook || !p.gesture || p.clipboardWatchCalls != 1 || p.clipboardFn == nil {
		t.Fatalf("auto trigger on did not arm listeners: hook=%v gesture=%v clipboard=%d/%v",
			p.mouseHook, p.gesture, p.clipboardWatchCalls, p.clipboardFn != nil)
	}
	stale := p.clipboardFn
	ctrl.SetAutoTrigger(false)
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	if p.mouseHook || p.clipboardFn != nil || p.clipboardOffCalls != 1 {
		t.Fatalf("auto trigger off did not release listeners: hook=%v clipboard=%v off=%d",
			p.mouseHook, p.clipboardFn != nil, p.clipboardOffCalls)
	}
	p.clipboardText = "stale"
	stale()
	if p.win.IsVisible() {
		t.Fatal("stale clipboard callback showed toolbar")
	}

	ctrl.SetAutoTrigger(true)
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	if p.clipboardWatchCalls != 2 || p.clipboardFn == nil {
		t.Fatalf("clipboard not re-subscribed: calls=%d fn=%v", p.clipboardWatchCalls, p.clipboardFn != nil)
	}
	p.emitSelection("visible")
	if !p.win.IsVisible() || !p.mouseHook {
		t.Fatalf("selection did not show with hook: visible=%v hook=%v", p.win.IsVisible(), p.mouseHook)
	}
	ctrl.SetAutoTrigger(false)
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	if !p.win.IsVisible() || !p.mouseHook || p.gesture {
		t.Fatalf("visible toolbar lost hook after auto off: visible=%v hook=%v gesture=%v",
			p.win.IsVisible(), p.mouseHook, p.gesture)
	}
	if p.clipboardFn != nil || p.clipboardOffCalls != 2 {
		t.Fatalf("visible toolbar kept clipboard: fn=%v off=%d", p.clipboardFn != nil, p.clipboardOffCalls)
	}
	p.win.blur()
	if p.win.IsVisible() || p.mouseHook {
		t.Fatalf("hide kept hook: visible=%v hook=%v", p.win.IsVisible(), p.mouseHook)
	}

	before := p.registerCalls
	ctrl.SetShortcut("Ctrl+K")
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	if p.registerCalls != before+1 || p.registered["Ctrl+K"] == nil || p.registered["Alt+Shift+Space"] != nil {
		t.Fatalf("shortcut change failed: calls=%d reg=%v", p.registerCalls, p.registered)
	}
	ctrl.SetShortcutEnabled(false)
	ctrl.SetShortcut("   ")
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	if len(p.registered) != 0 {
		t.Fatalf("disabled shortcut still registered: %v", p.registered)
	}
	_ = r
}
