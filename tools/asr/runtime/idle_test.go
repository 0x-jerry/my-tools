package runtime

import (
	"errors"
	"testing"
	"time"

	"my-tools/tools/asr/controller"
	"my-tools/tools/asr/platform"
)

func record(h *harness, target uintptr) {
	h.t.Helper()
	hk := h.currentHook()
	hk.cb.OnDown(target)
	h.wait("recording", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseRecording })
	hk.cb.OnUp()
}

func TestRuntimeIdleUnloadsAndReloads(t *testing.T) {
	h := newHarness(t)
	record(h, 1)
	h.wait("first ready", func() bool {
		calls, _, _ := h.inject.snapshot()
		return calls == 1 && h.ctrl.Snapshot().Phase == controller.PhaseReady
	})
	if h.engine.loadCount() != 1 || h.engine.closeCount() != 0 {
		t.Fatalf("loads=%d closed=%d", h.engine.loadCount(), h.engine.closeCount())
	}
	if !h.sched.hasActive(5 * time.Minute) {
		t.Fatal("idle timer not scheduled")
	}
	if !h.sched.fireDelay(5 * time.Minute) {
		t.Fatal("idle timer not fired")
	}
	h.wait("idle unload", func() bool {
		return h.engine.closeCount() == 1 && h.ctrl.Snapshot().Phase == controller.PhaseReady
	})
	if h.sched.hasActive(5 * time.Minute) {
		t.Fatal("idle timer still active after unload")
	}
	record(h, 2)
	h.wait("reloaded", func() bool {
		calls, _, _ := h.inject.snapshot()
		return calls == 2 && h.ctrl.Snapshot().Phase == controller.PhaseReady
	})
	if h.engine.loadCount() != 2 || h.engine.closeCount() != 1 {
		t.Fatalf("loads=%d closed=%d", h.engine.loadCount(), h.engine.closeCount())
	}
}

func TestRuntimeReusesEngineBeforeIdleTimeout(t *testing.T) {
	h := newHarness(t)
	record(h, 1)
	h.wait("first ready", func() bool {
		calls, _, _ := h.inject.snapshot()
		return calls == 1 && h.ctrl.Snapshot().Phase == controller.PhaseReady
	})
	oldTimer := h.sched.latestDelay(5 * time.Minute)
	if oldTimer == nil {
		t.Fatal("idle timer not scheduled")
	}

	hk := h.currentHook()
	hk.cb.OnDown(2)
	h.wait("second recording", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseRecording })
	if h.sched.activeCount(5*time.Minute) != 0 {
		t.Fatal("idle timer not cancelled on key down")
	}
	hk.cb.OnUp()
	h.wait("second ready", func() bool {
		calls, _, _ := h.inject.snapshot()
		return calls == 2 && h.ctrl.Snapshot().Phase == controller.PhaseReady
	})
	if h.engine.loadCount() != 1 || h.engine.closeCount() != 0 {
		t.Fatalf("reused loads=%d closed=%d", h.engine.loadCount(), h.engine.closeCount())
	}
	if h.sched.activeCount(5*time.Minute) != 1 {
		t.Fatalf("active idle timers = %d", h.sched.activeCount(5*time.Minute))
	}

	h.sched.invokeTimer(oldTimer)
	time.Sleep(20 * time.Millisecond)
	if h.engine.closeCount() != 0 {
		t.Fatal("stale idle timer unloaded engine")
	}
}

func TestRuntimeRetainsEngineAfterNoSpeechAndInjectionFailure(t *testing.T) {
	h := newHarness(t)
	h.engine.mu.Lock()
	h.engine.finishText = ""
	h.engine.mu.Unlock()
	record(h, 1)
	h.wait("no speech ready", func() bool {
		return h.ctrl.Snapshot().Phase == controller.PhaseReady && h.engine.closeCount() == 0
	})
	if h.engine.loadCount() != 1 || !h.sched.hasActive(5*time.Minute) {
		t.Fatalf("loads=%d idle=%v", h.engine.loadCount(), h.sched.hasActive(5*time.Minute))
	}

	h.engine.mu.Lock()
	h.engine.finishText = "hello"
	h.engine.mu.Unlock()
	h.inject.err = platform.ErrTargetChanged
	record(h, 2)
	h.wait("target changed ready", func() bool {
		return h.ctrl.Snapshot().Phase == controller.PhaseReady && h.ctrl.Snapshot().Notice == "target-changed"
	})
	if h.engine.closeCount() != 0 || !h.sched.hasActive(5*time.Minute) {
		t.Fatalf("closed=%d idle=%v", h.engine.closeCount(), h.sched.hasActive(5*time.Minute))
	}

	h.inject.err = errors.New("inject failed")
	record(h, 3)
	h.wait("inject error", func() bool {
		return h.ctrl.Snapshot().Phase == controller.PhaseError
	})
	if h.engine.closeCount() != 0 || !h.sched.hasActive(5*time.Minute) {
		t.Fatalf("closed=%d idle=%v", h.engine.closeCount(), h.sched.hasActive(5*time.Minute))
	}
}

func TestRuntimeIdleDelayChangeAndModelDelete(t *testing.T) {
	h := newHarness(t)
	record(h, 1)
	h.wait("ready", func() bool {
		calls, _, _ := h.inject.snapshot()
		return calls == 1 && h.ctrl.Snapshot().Phase == controller.PhaseReady
	})
	if err := h.ctrl.SetUnloadMinutes(10); err != nil {
		t.Fatal(err)
	}
	h.wait("rescheduled", func() bool {
		return h.sched.hasActive(10*time.Minute) && !h.sched.hasActive(5*time.Minute)
	})
	if h.engine.closeCount() != 0 {
		t.Fatal("reschedule closed engine")
	}
	hook := h.currentHook()
	if err := h.ctrl.DeleteModel("zh"); err != nil {
		t.Fatal(err)
	}
	h.wait("model delete unloaded", func() bool {
		return h.ctrl.Snapshot().Phase == controller.PhaseMissing && h.engine.closeCount() == 1
	})
	if h.sched.hasActive(10 * time.Minute) {
		t.Fatal("idle timer remained after model delete")
	}
	if !hook.isClosed() {
		t.Fatal("hook not closed after model delete")
	}
}

func TestRuntimeIdleDelayChangeDuringRecording(t *testing.T) {
	h := newHarness(t)
	hk := h.currentHook()
	hk.cb.OnDown(1)
	h.wait("recording", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseRecording })
	if err := h.ctrl.SetUnloadMinutes(10); err != nil {
		t.Fatal(err)
	}
	hk.cb.OnUp()
	h.wait("ready", func() bool {
		calls, _, _ := h.inject.snapshot()
		return calls == 1 && h.ctrl.Snapshot().Phase == controller.PhaseReady
	})
	if h.sched.activeCount(10*time.Minute) != 1 || h.sched.activeCount(5*time.Minute) != 0 {
		t.Fatalf("10m=%d 5m=%d", h.sched.activeCount(10*time.Minute), h.sched.activeCount(5*time.Minute))
	}
}

func TestRuntimeStartFailureDropsRetainedEngine(t *testing.T) {
	h := newHarness(t)
	record(h, 1)
	h.wait("ready", func() bool {
		calls, _, _ := h.inject.snapshot()
		return calls == 1 && h.ctrl.Snapshot().Phase == controller.PhaseReady
	})
	h.capture.mu.Lock()
	h.capture.err = errors.New("no mic")
	h.capture.mu.Unlock()
	hook := h.currentHook()
	hook.cb.OnDown(2)
	h.wait("capture error", func() bool {
		snap := h.ctrl.Snapshot()
		return snap.Phase == controller.PhaseError && snap.Error == "no mic"
	})
	if h.engine.closeCount() != 1 || h.sched.hasActive(5*time.Minute) {
		t.Fatalf("closed=%d idle=%v", h.engine.closeCount(), h.sched.hasActive(5*time.Minute))
	}
	if hook.isClosed() {
		t.Fatal("hook closed on start error")
	}
	h.capture.mu.Lock()
	h.capture.err = nil
	h.capture.mu.Unlock()
	record(h, 3)
	h.wait("recovered", func() bool {
		calls, _, _ := h.inject.snapshot()
		return calls == 2 && h.ctrl.Snapshot().Phase == controller.PhaseReady
	})
	if h.engine.loadCount() != 2 {
		t.Fatalf("loads=%d", h.engine.loadCount())
	}
}

func TestRuntimeAutoSameLanguageReusesModel(t *testing.T) {
	h := newHarnessWithLanguage(t, "auto")
	h.engine.detectResult = "en"
	record(h, 1)
	h.wait("first", func() bool {
		calls, _, _ := h.inject.snapshot()
		return calls == 1 && h.ctrl.Snapshot().Phase == controller.PhaseReady && h.engine.lastLang() == "en"
	})
	if h.engine.loadCount() != 1 || h.engine.lidLoadCount() != 1 || h.engine.closeCount() != 0 {
		t.Fatalf("loads=%d lid=%d closed=%d", h.engine.loadCount(), h.engine.lidLoadCount(), h.engine.closeCount())
	}
	record(h, 2)
	h.wait("second", func() bool {
		calls, _, _ := h.inject.snapshot()
		return calls == 2 && h.ctrl.Snapshot().Phase == controller.PhaseReady
	})
	if h.engine.loadCount() != 1 || h.engine.lidLoadCount() != 2 || h.engine.lidUnloadCount() != 2 || h.engine.closeCount() != 0 {
		t.Fatalf("loads=%d lid=%d unloads=%d closed=%d", h.engine.loadCount(), h.engine.lidLoadCount(), h.engine.lidUnloadCount(), h.engine.closeCount())
	}
}

func TestRuntimeStopCancelsIdleTimer(t *testing.T) {
	h := newHarness(t)
	record(h, 1)
	h.wait("ready", func() bool {
		calls, _, _ := h.inject.snapshot()
		return calls == 1 && h.ctrl.Snapshot().Phase == controller.PhaseReady
	})
	if !h.sched.hasActive(5 * time.Minute) {
		t.Fatal("idle timer not scheduled")
	}
	h.r.Stop()
	if h.engine.closeCount() != 1 {
		t.Fatalf("closed=%d", h.engine.closeCount())
	}
	if h.sched.hasActive(5 * time.Minute) {
		t.Fatal("idle timer remained after stop")
	}
}
