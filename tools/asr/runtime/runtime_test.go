package runtime

import (
	"errors"
	"strings"
	"testing"
	"time"

	"my-tools/tools/asr/controller"
	"my-tools/tools/asr/platform"
)

func TestRuntimeRecordsAndInjects(t *testing.T) {
	h := newHarness(t)
	if h.engine.loadCount() != 0 || h.engine.lidLoadCount() != 0 {
		t.Fatalf("idle engine loaded: loads=%v lid=%d", h.engine.loads, h.engine.lidLoads)
	}
	hk := h.currentHook()
	if hk == nil || hk.chord.String() != "Ctrl+Alt+Space" {
		t.Fatalf("hook = %+v", hk)
	}
	hk.cb.OnDown(42)
	h.wait("recording", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseRecording })
	stream := h.capture.last()
	if stream == nil {
		t.Fatal("capture not started")
	}
	stream.send([]int16{100, 200})
	hk.cb.OnUp()
	h.wait("ready after inject", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseReady })
	calls, target, text := h.inject.snapshot()
	if calls != 1 || target != 42 || text != "hello world" {
		t.Fatalf("inject calls=%d target=%d text=%q", calls, target, text)
	}
	sess := h.engine.lastSession()
	sess.mu.Lock()
	defer sess.mu.Unlock()
	if sess.pushed != 2 || sess.finishes != 1 {
		t.Fatalf("session pushed=%d finishes=%d", sess.pushed, sess.finishes)
	}
	if h.ctrl.Snapshot().LastText != "hello world" {
		t.Fatalf("last text = %q", h.ctrl.Snapshot().LastText)
	}
	if h.engine.loadCount() != 1 || h.engine.lastLang() != "zh-Hans" || h.engine.closeCount() != 0 {
		t.Fatalf("loads=%d lang=%q closed=%d", h.engine.loadCount(), h.engine.lastLang(), h.engine.closeCount())
	}
	if !h.sched.hasActive(5 * time.Minute) {
		t.Fatal("idle unload timer not scheduled")
	}
}

func TestRuntimeTargetChangedKeepsResult(t *testing.T) {
	h := newHarness(t)
	h.inject.err = platform.ErrTargetChanged
	hk := h.currentHook()
	hk.cb.OnDown(7)
	h.wait("recording", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseRecording })
	hk.cb.OnUp()
	h.wait("ready", func() bool {
		return h.ctrl.Snapshot().Phase == controller.PhaseReady && h.ctrl.Snapshot().Notice == "target-changed"
	})
	if h.ctrl.Snapshot().LastText != "hello world" {
		t.Fatalf("last text = %q", h.ctrl.Snapshot().LastText)
	}
}

func TestRuntimeHotkeyAndLanguageChanges(t *testing.T) {
	h := newHarness(t)
	old := h.currentHook()
	if err := h.ctrl.SetHotkey("Ctrl+Shift+A"); err != nil {
		t.Fatal(err)
	}
	h.wait("new hook", func() bool {
		cur := h.currentHook()
		return cur != old && cur.chord.String() == "Ctrl+Shift+A"
	})
	if !old.isClosed() {
		t.Fatal("old hook not closed")
	}
	if h.engine.loadCount() != 0 {
		t.Fatalf("hotkey change loaded engine: %v", h.engine.loads)
	}
	if err := h.ctrl.SetLanguage("en"); err != nil {
		t.Fatal(err)
	}
	h.wait("english ready", func() bool {
		return h.ctrl.Snapshot().Phase == controller.PhaseReady
	})
	if h.currentHook().chord.String() != "Ctrl+Shift+A" {
		t.Fatalf("hook after language change = %q", h.currentHook().chord.String())
	}
	if h.engine.loadCount() != 0 {
		t.Fatalf("language change loaded engine: %v", h.engine.loads)
	}
	hk := h.currentHook()
	hk.cb.OnDown(3)
	h.wait("recording", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseRecording })
	hk.cb.OnUp()
	h.wait("english recorded", func() bool {
		return h.engine.lastLang() == "en" && h.ctrl.Snapshot().Phase == controller.PhaseReady
	})
}

func TestRuntimeMaxDurationStopsRecording(t *testing.T) {
	h := newHarness(t)
	hk := h.currentHook()
	hk.cb.OnDown(9)
	h.wait("recording", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseRecording })
	if !h.sched.hasActive(120 * time.Second) {
		t.Fatal("max record timer not scheduled")
	}
	h.sched.fireDelay(120 * time.Second)
	h.wait("injected after timeout", func() bool {
		calls, _, _ := h.inject.snapshot()
		return calls == 1 && h.ctrl.Snapshot().Phase == controller.PhaseReady
	})
}

func TestRuntimeAbortsOnPushFailureAndReloads(t *testing.T) {
	h := newHarness(t)
	h.engine.pushErr = errors.New("push failed")
	hk := h.currentHook()
	hk.cb.OnDown(1)
	h.wait("recording", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseRecording })
	stream := h.capture.last()
	stream.send([]int16{1})
	hk.cb.OnUp()
	h.wait("error", func() bool {
		return h.ctrl.Snapshot().Phase == controller.PhaseError && strings.Contains(h.ctrl.Snapshot().Error, "push failed")
	})
	h.engine.mu.Lock()
	h.engine.pushErr = nil
	h.engine.mu.Unlock()
	h.ctrl.RequestReload()
	h.wait("reloaded", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseReady })
	if h.engine.loadCount() != 1 {
		t.Fatalf("reload should stay lazy, loads = %d", h.engine.loadCount())
	}
	hk = h.currentHook()
	hk.cb.OnDown(2)
	h.wait("recording again", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseRecording })
	hk.cb.OnUp()
	h.wait("second injection", func() bool {
		calls, _, _ := h.inject.snapshot()
		return calls == 1 && h.ctrl.Snapshot().Phase == controller.PhaseReady && h.engine.loadCount() == 2
	})
}

func TestRuntimeStopCleansUp(t *testing.T) {
	h := newHarness(t)
	hk := h.currentHook()
	hk.cb.OnDown(1)
	h.wait("recording", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseRecording })
	h.r.Stop()
	if !hk.isClosed() {
		t.Fatal("hook not closed on stop")
	}
	h.engine.mu.Lock()
	closed := h.engine.closed
	h.engine.mu.Unlock()
	if closed == 0 {
		t.Fatal("engine not closed on stop")
	}
}

func TestRuntimeAutoDetectsLanguageAmongInstalled(t *testing.T) {
	h := newHarnessWithLanguage(t, "auto")
	if h.engine.lidLoadCount() != 0 || h.engine.loadCount() != 0 {
		t.Fatalf("idle lid=%d loads=%v", h.engine.lidLoadCount(), h.engine.loads)
	}
	hk := h.currentHook()
	h.engine.detectResult = "en"
	hk.cb.OnDown(11)
	h.wait("recording", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseRecording })
	h.capture.last().send([]int16{100})
	hk.cb.OnUp()
	h.wait("first injection", func() bool {
		calls, _, _ := h.inject.snapshot()
		return calls == 1 && h.ctrl.Snapshot().Phase == controller.PhaseReady && h.engine.lastLang() == "en"
	})
	if len(h.engine.detections) != 1 || strings.Join(h.engine.detections[0], ",") != "zh-Hans,en" {
		t.Fatalf("candidates = %v", h.engine.detections)
	}
	if h.engine.lidLoadCount() != 1 || h.engine.lidUnloadCount() != 1 || h.engine.closeCount() != 0 {
		t.Fatalf("lid loads=%d unloads=%d closed=%d", h.engine.lidLoadCount(), h.engine.lidUnloadCount(), h.engine.closeCount())
	}
	h.engine.detectResult = "zh-Hans"
	hk.cb.OnDown(12)
	h.wait("second recording", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseRecording })
	hk.cb.OnUp()
	h.wait("second injection", func() bool {
		calls, _, _ := h.inject.snapshot()
		return calls == 2 && h.ctrl.Snapshot().Phase == controller.PhaseReady && h.engine.lastLang() == "zh-Hans"
	})
	if h.engine.loadCount() != 2 || h.engine.lidLoadCount() != 2 || h.engine.closeCount() != 0 {
		t.Fatalf("loads=%d lid=%d closed=%d", h.engine.loadCount(), h.engine.lidLoadCount(), h.engine.closeCount())
	}
}

func TestRuntimeAutoNoSpeechSkipsRecognition(t *testing.T) {
	h := newHarnessWithLanguage(t, "auto")
	h.engine.detectEmpty = true
	hk := h.currentHook()
	hk.cb.OnDown(13)
	h.wait("recording", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseRecording })
	hk.cb.OnUp()
	h.wait("ready", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseReady })
	calls, _, _ := h.inject.snapshot()
	if calls != 0 || h.engine.loadCount() != 0 || h.engine.sessionCount() != 0 || h.engine.closeCount() != 0 {
		t.Fatalf("calls=%d loads=%v sessions=%d closed=%d", calls, h.engine.loads, h.engine.sessionCount(), h.engine.closeCount())
	}
	if !h.sched.hasActive(5 * time.Minute) {
		t.Fatal("idle unload timer not scheduled after no speech")
	}
}

func TestRuntimeAutoFollowsInstalledModels(t *testing.T) {
	h := newHarnessWithLanguage(t, "auto")
	if err := h.ctrl.DeleteModel("en"); err != nil {
		t.Fatal(err)
	}
	hook := h.currentHook()
	hook.cb.OnDown(4)
	h.wait("single auto recording", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseRecording })
	hook.cb.OnUp()
	h.wait("single model used", func() bool {
		return h.engine.lastLang() == "zh-Hans" && h.ctrl.Snapshot().Phase == controller.PhaseReady
	})
	if h.engine.lidLoadCount() != 0 || h.engine.loadCount() != 1 || h.engine.closeCount() != 0 {
		t.Fatalf("single auto loads=%d lid=%d closed=%d", h.engine.loadCount(), h.engine.lidLoadCount(), h.engine.closeCount())
	}
	if err := h.ctrl.DeleteModel("zh"); err != nil {
		t.Fatal(err)
	}
	h.wait("no models", func() bool {
		return h.ctrl.Snapshot().Phase == controller.PhaseMissing && h.engine.closeCount() == 1
	})
	if hook == nil || !hook.isClosed() {
		t.Fatal("hook not closed after all models removed")
	}
}

func TestRuntimeStreamsPartialDuringRecording(t *testing.T) {
	h := newHarness(t)
	h.engine.liveText = "hel"
	hk := h.currentHook()
	hk.cb.OnDown(5)
	h.wait("recording", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseRecording })
	if h.engine.sessionCount() != 1 {
		t.Fatalf("sessions = %d, want 1", h.engine.sessionCount())
	}
	stream := h.capture.last()
	stream.send([]int16{1, 2, 3})
	h.wait("first partial", func() bool { return h.ctrl.Snapshot().PartialText == "hel" })
	sess := h.engine.lastSession()
	sess.mu.Lock()
	sess.live = "hello"
	sess.mu.Unlock()
	stream.send([]int16{4})
	h.wait("updated partial", func() bool { return h.ctrl.Snapshot().PartialText == "hello" })
	hk.cb.OnUp()
	h.wait("ready", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseReady })
	snap := h.ctrl.Snapshot()
	if snap.LastText != "hello world" || snap.PartialText != "" {
		t.Fatalf("final state = %+v", snap)
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	if sess.pushed != 4 || sess.finishes != 1 {
		t.Fatalf("session pushed=%d finishes=%d", sess.pushed, sess.finishes)
	}
}

func TestRuntimeAutoMultiModelStreamsAfterEarlyDetection(t *testing.T) {
	h := newHarnessWithLanguage(t, "auto")
	h.engine.detectResult = "en"
	h.engine.liveText = "stream"
	hk := h.currentHook()
	hk.cb.OnDown(8)
	h.wait("recording", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseRecording })
	if h.engine.sessionCount() != 0 {
		t.Fatalf("session started before language detection: %d", h.engine.sessionCount())
	}
	h.capture.last().send(make([]int16, detectMinSamples))
	h.wait("detected streaming", func() bool {
		return h.engine.sessionCount() == 1 && h.ctrl.Snapshot().PartialText == "stream"
	})
	if h.engine.lastLang() != "en" || h.engine.lidUnloadCount() != 1 {
		t.Fatalf("lang=%q lid unloads=%d", h.engine.lastLang(), h.engine.lidUnloadCount())
	}
	hk.cb.OnUp()
	h.wait("injected", func() bool {
		return h.ctrl.Snapshot().Phase == controller.PhaseReady && h.ctrl.Snapshot().LastText == "hello world"
	})
	if len(h.engine.detections) != 1 || h.engine.closeCount() != 0 {
		t.Fatalf("detections=%d closed=%d", len(h.engine.detections), h.engine.closeCount())
	}
}

func TestRuntimeStripsStreamingContinuationMarker(t *testing.T) {
	h := newHarness(t)
	h.engine.finishText = "hello..."
	hk := h.currentHook()
	hk.cb.OnDown(6)
	h.wait("recording", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseRecording })
	hk.cb.OnUp()
	h.wait("injected", func() bool {
		calls, _, _ := h.inject.snapshot()
		return calls == 1 && h.ctrl.Snapshot().Phase == controller.PhaseReady
	})
	_, _, text := h.inject.snapshot()
	if text != "hello" {
		t.Fatalf("injected %q", text)
	}
}

func TestRuntimePrepFailureSurfacesOnRelease(t *testing.T) {
	h := newHarness(t)
	h.engine.loadErr = errors.New("load failed")
	hk := h.currentHook()
	hk.cb.OnDown(5)
	h.wait("loading", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseLoading })
	hk.cb.OnUp()
	h.wait("error", func() bool {
		return h.ctrl.Snapshot().Phase == controller.PhaseError && strings.Contains(h.ctrl.Snapshot().Error, "load failed")
	})
	if h.engine.closeCount() != 1 || !hk.isClosed() {
		t.Fatalf("closed=%d hookClosed=%v", h.engine.closeCount(), hk.isClosed())
	}
}
