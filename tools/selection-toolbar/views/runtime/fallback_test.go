package runtime

import (
	"testing"
	"time"

	"my-tools/tools/selection-toolbar/selection"
	"my-tools/tools/selection-toolbar/selection/placement"
)

func manualAfter(r *Runtime) *[]func() {
	var tasks []func()
	r.after = func(_ time.Duration, fn func()) func() {
		tasks = append(tasks, fn)
		return func() {}
	}
	return &tasks
}

func step(tasks *[]func()) {
	if len(*tasks) == 0 {
		return
	}
	fn := (*tasks)[0]
	*tasks = (*tasks)[1:]
	fn()
}

func drain(tasks *[]func()) {
	for len(*tasks) > 0 {
		step(tasks)
	}
}

func withFallbackCopy(p *fakePlatform, text string) {
	p.clipboardText = "original clipboard"
	p.clipboardSeq = 10
	p.copyChangesClipboard = true
	p.copyText = text
}

func TestFallbackCopyShowsSelectionAndRestoresClipboard(t *testing.T) {
	r, _, p, _ := newRuntimeTest(t)
	tasks := manualAfter(r)
	withFallbackCopy(p, "selected text")

	bounds := placement.Rect{X: 100, Y: 200, Width: 80, Height: 20}
	p.emitMiss(selection.Miss{Bounds: bounds, HasBounds: true, Target: 4242})
	if p.snapshotCalls != 1 || p.sendCopyCalls != 1 || p.restoreCalls != 0 {
		t.Fatalf("start calls snapshot=%d copy=%d restore=%d", p.snapshotCalls, p.sendCopyCalls, p.restoreCalls)
	}
	drain(tasks)
	if p.restoreCalls != 1 || p.restoredText != "original clipboard" {
		t.Fatalf("clipboard not restored: calls=%d text=%q", p.restoreCalls, p.restoredText)
	}
	if p.win == nil || !p.win.IsVisible() {
		t.Fatal("fallback text did not show toolbar")
	}
	if got := r.state.Selection(); got != "selected text" {
		t.Fatalf("selection = %q", got)
	}
	if p.sendCopyTarget != 4242 {
		t.Fatalf("SendCopy target = %d, want 4242", p.sendCopyTarget)
	}
	if p.win.inactiveShows != 1 || p.win.activeShows != 0 {
		t.Fatalf("fallback show mode: inactive=%d active=%d", p.win.inactiveShows, p.win.activeShows)
	}
	if !p.win.hasAnchor || p.win.anchor != bounds {
		t.Fatalf("anchor = %+v/%v, want %+v", p.win.anchor, p.win.hasAnchor, bounds)
	}
}

func TestFallbackAbortsWhenSnapshotFails(t *testing.T) {
	r, _, p, _ := newRuntimeTest(t)
	manualAfter(r)
	p.snapshotErr = errFakeClipboard
	p.copyChangesClipboard = true
	p.emitMiss(selection.Miss{})
	if p.snapshotCalls != 1 || p.sendCopyCalls != 0 || p.restoreCalls != 0 {
		t.Fatalf("snapshot failure still copied: snapshot=%d copy=%d restore=%d", p.snapshotCalls, p.sendCopyCalls, p.restoreCalls)
	}
	if r.fallback.phase != fallbackIdle {
		t.Fatalf("fallback phase = %v", r.fallback.phase)
	}
}

func TestFallbackCopyTimeoutDoesNotRestoreOrShow(t *testing.T) {
	r, _, p, _ := newRuntimeTest(t)
	tasks := manualAfter(r)
	p.clipboardText = "original"
	p.clipboardSeq = 5
	p.copyChangesClipboard = false
	p.emitMiss(selection.Miss{})
	step(tasks)
	if r.fallback.phase != fallbackWaitClipboard {
		t.Fatalf("phase = %v, want wait clipboard", r.fallback.phase)
	}
	r.fallback.deadline = time.Now().Add(-time.Second)
	step(tasks)
	if r.fallback.phase != fallbackIdle || p.restoreCalls != 0 || (p.win != nil && p.win.IsVisible()) {
		t.Fatalf("timeout leaked: phase=%v restore=%d win=%v", r.fallback.phase, p.restoreCalls, p.win)
	}
}

func TestFallbackWaitsForModifiers(t *testing.T) {
	r, _, p, _ := newRuntimeTest(t)
	tasks := manualAfter(r)
	withFallbackCopy(p, "from fallback")
	p.modifiersDown = true
	p.emitMiss(selection.Miss{})
	if p.sendCopyCalls != 0 {
		t.Fatal("copied while modifier was held")
	}
	if r.fallback.phase != fallbackWaitModifiers {
		t.Fatalf("phase = %v", r.fallback.phase)
	}
	p.modifiersDown = false
	drain(tasks)
	if p.sendCopyCalls != 1 || p.restoreCalls != 1 || !p.win.IsVisible() {
		t.Fatalf("fallback after modifiers released: copy=%d restore=%d win=%v", p.sendCopyCalls, p.restoreCalls, p.win.IsVisible())
	}

	r2, _, p2, _ := newRuntimeTest(t)
	tasks2 := manualAfter(r2)
	p2.modifiersDown = true
	p2.emitMiss(selection.Miss{})
	r2.fallback.deadline = time.Now().Add(-time.Second)
	drain(tasks2)
	if p2.sendCopyCalls != 0 || r2.fallback.phase != fallbackIdle {
		t.Fatalf("modifier timeout still copied: calls=%d phase=%v", p2.sendCopyCalls, r2.fallback.phase)
	}
}

func TestFallbackStopRestoresCopiedClipboard(t *testing.T) {
	r, _, p, _ := newRuntimeTest(t)
	manualAfter(r)
	withFallbackCopy(p, "selected")
	p.emitMiss(selection.Miss{})
	if r.fallback.phase != fallbackWaitClipboard {
		t.Fatalf("phase = %v", r.fallback.phase)
	}
	stop := func() {
		r.Stop()
	}
	stop()
	if p.restoreCalls != 1 || p.restoredText != "original clipboard" {
		t.Fatalf("stop did not restore: calls=%d text=%q", p.restoreCalls, p.restoredText)
	}
	if r.fallback.phase != fallbackIdle {
		t.Fatalf("stop left fallback phase %v", r.fallback.phase)
	}
}

func TestFallbackWhitelistFiltersByTargetProcess(t *testing.T) {
	r, ctrl, p, _ := newRuntimeTest(t)
	tasks := manualAfter(r)
	ctrl.SetFallbackWhitelist([]string{"notepad.exe"})
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	withFallbackCopy(p, "selected")

	p.targetProcessName = "chrome.exe"
	p.emitMiss(selection.Miss{Target: 42})
	if p.snapshotCalls != 0 || p.sendCopyCalls != 0 || p.restoreCalls != 0 || r.fallback.phase != fallbackIdle || p.win != nil {
		t.Fatalf("non-whitelisted app triggered fallback: snapshot=%d copy=%d restore=%d phase=%v", p.snapshotCalls, p.sendCopyCalls, p.restoreCalls, r.fallback.phase)
	}

	p.targetProcessName = ""
	p.emitMiss(selection.Miss{Target: 42})
	if p.snapshotCalls != 0 || p.sendCopyCalls != 0 || r.fallback.phase != fallbackIdle {
		t.Fatal("unknown process should fail closed when whitelist is non-empty")
	}

	p.targetProcessName = "Notepad.EXE"
	p.emitMiss(selection.Miss{Target: 42})
	drain(tasks)
	if p.snapshotCalls != 1 || p.sendCopyCalls != 1 || p.restoreCalls != 1 || p.win == nil || !p.win.IsVisible() {
		t.Fatalf("whitelisted app did not fallback: snapshot=%d copy=%d restore=%d win=%v", p.snapshotCalls, p.sendCopyCalls, p.restoreCalls, p.win)
	}
}

func TestFallbackEmptyWhitelistAllowsUnknownProcess(t *testing.T) {
	r, _, p, _ := newRuntimeTest(t)
	tasks := manualAfter(r)
	withFallbackCopy(p, "selected")
	p.targetProcessName = ""
	p.emitMiss(selection.Miss{Target: 42})
	drain(tasks)
	if p.snapshotCalls != 1 || p.sendCopyCalls != 1 || p.restoreCalls != 1 || p.win == nil {
		t.Fatalf("empty whitelist blocked fallback: snapshot=%d copy=%d restore=%d", p.snapshotCalls, p.sendCopyCalls, p.restoreCalls)
	}
}

func TestFallbackDedupesRepeatedText(t *testing.T) {
	r, _, p, _ := newRuntimeTest(t)
	tasks := manualAfter(r)
	withFallbackCopy(p, "same")
	first := placement.Rect{X: 10, Y: 20}
	p.emitMiss(selection.Miss{Bounds: first, HasBounds: true})
	drain(tasks)
	if !p.win.IsVisible() || p.win.anchor != first {
		t.Fatal("first fallback did not show")
	}

	second := placement.Rect{X: 50, Y: 60}
	p.emitMiss(selection.Miss{Bounds: second, HasBounds: true})
	drain(tasks)
	if p.win.anchor != first {
		t.Fatalf("duplicate fallback moved toolbar to %+v", p.win.anchor)
	}

	r.lastFallbackAt = time.Now().Add(-time.Second)
	third := placement.Rect{X: 70, Y: 80}
	p.emitMiss(selection.Miss{Bounds: third, HasBounds: true})
	drain(tasks)
	if p.win.anchor != third {
		t.Fatalf("fallback after dedupe window kept anchor %+v", p.win.anchor)
	}
}
