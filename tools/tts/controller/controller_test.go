package controller

import (
	"errors"
	"testing"
	"time"

	ttsaudio "my-tools/tools/tts/audio"
	ttsmili "my-tools/tools/tts/mili"
)

func TestSettingsValidation(t *testing.T) {
	f := newFixture(t)
	st := f.ctrl.Snapshot()
	if st.Settings.Voice != "suqing" || st.Settings.Speed != 1 || st.Settings.UnloadMinutes != 5 {
		t.Fatalf("defaults: %+v", st.Settings)
	}
	if err := f.ctrl.SetVoice("linxi"); err != nil {
		t.Fatal(err)
	}
	if err := f.ctrl.SetSpeed(1.25); err != nil {
		t.Fatal(err)
	}
	if err := f.ctrl.SetUnloadMinutes(10); err != nil {
		t.Fatal(err)
	}
	if st := f.ctrl.Snapshot(); st.Settings.Voice != "linxi" || st.Settings.Speed != 1.25 || st.Settings.UnloadMinutes != 10 {
		t.Fatalf("settings: %+v", st.Settings)
	}
	if err := f.ctrl.SetVoice("bad"); !errors.Is(err, ErrInvalidVoice) {
		t.Fatalf("bad voice: %v", err)
	}
	if err := f.ctrl.SetSpeed(3); !errors.Is(err, ErrInvalidSpeed) {
		t.Fatalf("bad speed: %v", err)
	}
	if err := f.ctrl.SetUnloadMinutes(2); !errors.Is(err, ErrInvalidUnloadMinutes) {
		t.Fatalf("bad unload: %v", err)
	}
}

func TestInstallSynthesizePlayStopDelete(t *testing.T) {
	f := newFixture(t)
	if err := f.ctrl.Synthesize("你好"); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("before install: %v", err)
	}
	if err := f.ctrl.StartInstallAsset("engine"); err != nil {
		t.Fatal(err)
	}
	if err := f.ctrl.StartInstallAsset("voice:suqing"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return !f.ctrl.Snapshot().Installing && f.ctrl.Snapshot().Installed })
	if f.ctrl.Dirty() {
		t.Fatal("install still dirty")
	}
	if err := f.ctrl.Synthesize("   "); !errors.Is(err, ErrEmpty) {
		t.Fatalf("blank: %v", err)
	}
	long := make([]rune, MaxInputRunes+1)
	for i := range long {
		long[i] = '你'
	}
	if err := f.ctrl.Synthesize(string(long)); !errors.Is(err, ErrTooLong) {
		t.Fatalf("long: %v", err)
	}
	if err := f.ctrl.Synthesize("你好"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return f.ctrl.Snapshot().Phase == PhasePlaying })
	f.engine.mu.Lock()
	if f.engine.text != "你好" || f.engine.voice != "suqing" || f.engine.speed != 1 {
		t.Fatalf("engine args: %+v", f.engine)
	}
	f.engine.mu.Unlock()
	f.player.mu.Lock()
	if len(f.player.wav) == 0 || string(f.player.wav[:4]) != "RIFF" {
		t.Fatal("no wav played")
	}
	f.player.mu.Unlock()
	f.player.finish()
	waitFor(t, func() bool { return f.ctrl.Snapshot().Phase == PhaseIdle })
	if err := f.ctrl.Synthesize("再来"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return f.ctrl.Snapshot().Phase == PhasePlaying })
	f.ctrl.StopPlayback()
	if st := f.ctrl.Snapshot(); st.Phase != PhaseIdle {
		t.Fatalf("after stop: %+v", st.Phase)
	}
	if err := f.ctrl.DeleteAsset("voice:suqing"); err != nil {
		t.Fatal(err)
	}
	if !f.mgr.deleted["voice:suqing"] || f.ctrl.Snapshot().Installed {
		t.Fatal("delete failed")
	}
}

func TestSynthesizeErrorsAndBusy(t *testing.T) {
	f := newFixture(t)
	f.mgr.markAll()
	f.engine.err = ttsmili.ErrAudioTooLong
	if err := f.ctrl.Synthesize("hello"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return f.ctrl.Snapshot().Phase == PhaseFailed })
	if st := f.ctrl.Snapshot(); st.ErrorKind != "long" {
		t.Fatalf("kind = %q", st.ErrorKind)
	}
	f.engine.err = nil
	f.engine.block = make(chan struct{})
	f.engine.started = make(chan struct{})
	if err := f.ctrl.Synthesize("你好"); err != nil {
		t.Fatal(err)
	}
	<-f.engine.started
	if err := f.ctrl.Synthesize("你好"); !errors.Is(err, ErrBusy) {
		t.Fatalf("busy: %v", err)
	}
	if !f.ctrl.Dirty() {
		t.Fatal("synthesizing not dirty")
	}
	close(f.engine.block)
	waitFor(t, func() bool { return f.ctrl.Snapshot().Phase == PhasePlaying })
}

func TestLeaveConfirmAndCloseDuringSynth(t *testing.T) {
	f := newFixture(t)
	f.mgr.markAll()
	f.engine.block = make(chan struct{})
	f.engine.started = make(chan struct{})
	if err := f.ctrl.Synthesize("你好"); err != nil {
		t.Fatal(err)
	}
	<-f.engine.started
	if req := f.ctrl.LeaveConfirm(); req.Title == "" || !f.ctrl.Dirty() {
		t.Fatalf("leave confirm: %+v", req)
	}
	if err := f.ctrl.Close(); err != nil {
		t.Fatal(err)
	}
	close(f.engine.block)
	waitFor(t, func() bool {
		f.engine.mu.Lock()
		defer f.engine.mu.Unlock()
		return f.engine.closed
	})
	if !f.player.closed {
		t.Fatal("player not closed")
	}
	if err := f.ctrl.Synthesize("你好"); !errors.Is(err, ErrClosed) {
		t.Fatalf("after close: %v", err)
	}
}

type fakeTimer struct{ stopped bool }

func (t *fakeTimer) Stop() bool {
	was := t.stopped
	t.stopped = true
	return !was
}

type timerRequest struct {
	delay time.Duration
	fire  func()
	timer *fakeTimer
}

func TestIdleReleaseAndReschedule(t *testing.T) {
	f := newFixture(t)
	f.mgr.markAll()
	reqs := make(chan *timerRequest, 4)
	f.ctrl.idle.schedule = func(d time.Duration, fn func()) stopTimer {
		req := &timerRequest{delay: d, fire: fn, timer: &fakeTimer{}}
		reqs <- req
		return req.timer
	}
	if err := f.ctrl.Synthesize("你好"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return f.ctrl.Snapshot().Phase == PhasePlaying })
	var first *timerRequest
	select {
	case first = <-reqs:
	case <-time.After(2 * time.Second):
		t.Fatal("no idle timer")
	}
	if first.delay != 5*time.Minute {
		t.Fatalf("delay = %v", first.delay)
	}
	if err := f.ctrl.SetUnloadMinutes(10); err != nil {
		t.Fatal(err)
	}
	var second *timerRequest
	select {
	case second = <-reqs:
	case <-time.After(2 * time.Second):
		t.Fatal("no rescheduled timer")
	}
	if second.delay != 10*time.Minute {
		t.Fatalf("new delay = %v", second.delay)
	}
	if !first.timer.stopped {
		t.Fatal("old timer not stopped")
	}
	second.fire()
	waitFor(t, func() bool {
		f.engine.mu.Lock()
		defer f.engine.mu.Unlock()
		return f.engine.closed
	})
	// New synthesis recreates the engine.
	f.engine.closed = false
	if err := f.ctrl.Synthesize("再来"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return f.ctrl.Snapshot().Phase == PhasePlaying })
	if f.engine.calls < 2 {
		t.Fatal("engine not recreated")
	}
	_ = ttsaudio.WAVHeaderSize
}
