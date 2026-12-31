package controller

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/tools/translate/adapter"
)

type fakeTimer struct {
	stopped atomic.Bool
}

func (t *fakeTimer) Stop() bool { return !t.stopped.Swap(true) }

type timerRequest struct {
	delay time.Duration
	fire  func()
	timer *fakeTimer
}

func installFakeScheduler(c *Controller) <-chan *timerRequest {
	reqs := make(chan *timerRequest, 8)
	c.idle.schedule = func(d time.Duration, fn func()) stopTimer {
		req := &timerRequest{delay: d, fire: fn, timer: &fakeTimer{}}
		reqs <- req
		return req.timer
	}
	return reqs
}

func awaitTimer(t *testing.T, reqs <-chan *timerRequest) *timerRequest {
	t.Helper()
	select {
	case req := <-reqs:
		return req
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for idle timer")
		return nil
	}
}

func TestIdleReleaseAfterDefaultDelay(t *testing.T) {
	c, ad := newTest(t)
	if err := c.StartInstall(); err != nil {
		t.Fatal(err)
	}
	wait(t, func() bool { return !c.Snapshot().Installing && len(c.Snapshot().Plan.Missing) == 0 })
	reqs := installFakeScheduler(c)
	if err := c.Translate("hello"); err != nil {
		t.Fatal(err)
	}
	wait(t, func() bool { return c.Snapshot().Result == "translated:hello" })
	req := awaitTimer(t, reqs)
	if req.delay != 5*time.Minute {
		t.Fatalf("delay = %v", req.delay)
	}
	req.fire()
	wait(t, func() bool {
		ad.mu.Lock()
		defer ad.mu.Unlock()
		return ad.engine != nil && ad.engine.closed
	})
}

func TestIdleTimerReschedulesOnDelayChange(t *testing.T) {
	settings := appsettings.NewController(appsettings.NewStore(t.TempDir()), appsettings.DefaultPreferences())
	ad := &fakeAdapter{installed: true}
	reg, err := adapter.NewRegistry(fakeFactory{ad})
	if err != nil {
		t.Fatal(err)
	}
	c, err := New(context.Background(), settings, reg, "data", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	reqs := installFakeScheduler(c)
	if err := c.Translate("hello"); err != nil {
		t.Fatal(err)
	}
	wait(t, func() bool { return c.Snapshot().Result == "translated:hello" })
	first := awaitTimer(t, reqs)
	model := SettingsModel{Registry: reg}
	if err := settings.SetToolSettings(ToolID, json.RawMessage(`{"engine":"fake","from":"en","to":"zh","unload_minutes":10}`), model.Normalize); err != nil {
		t.Fatal(err)
	}
	second := awaitTimer(t, reqs)
	if second.delay != 10*time.Minute {
		t.Fatalf("new delay = %v", second.delay)
	}
	if !first.timer.stopped.Load() {
		t.Fatal("old idle timer not stopped")
	}
	second.fire()
	wait(t, func() bool {
		ad.mu.Lock()
		defer ad.mu.Unlock()
		return ad.engine != nil && ad.engine.closed
	})
}
