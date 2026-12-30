package update

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeRelease struct {
	version string
	install func(ctx context.Context, progress func(int64, int64)) error
}

func (r *fakeRelease) Version() string { return r.version }
func (r *fakeRelease) Install(ctx context.Context, progress func(int64, int64)) error {
	return r.install(ctx, progress)
}

type fakeBackend struct {
	mu       sync.Mutex
	check    func(context.Context) (Release, error)
	relaunch atomic.Int32
}

func (f *fakeBackend) Check(ctx context.Context) (Release, error) {
	f.mu.Lock()
	check := f.check
	f.mu.Unlock()
	if check == nil {
		return nil, nil
	}
	return check(ctx)
}
func (f *fakeBackend) Relaunch() { f.relaunch.Add(1) }

func waitState(t *testing.T, c *Controller, want State) Snapshot {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		s := c.Snapshot()
		if s.State == want {
			return s
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("state = %v, want %v", c.Snapshot().State, want)
	return Snapshot{}
}

func TestControllerFullFlow(t *testing.T) {
	var watched atomic.Int32
	rel := &fakeRelease{version: "2.0.0"}
	rel.install = func(_ context.Context, progress func(int64, int64)) error {
		progress(1<<20, 4<<20)
		progress(2<<20, 4<<20)
		return nil
	}
	be := &fakeBackend{check: func(context.Context) (Release, error) { return rel, nil }}
	c := New(be, func(fn func()) { fn() }, time.Hour)
	c.Watch(func() { watched.Add(1) })
	if c.Snapshot().State != StateIdle {
		t.Fatal("not idle")
	}
	c.StartCheck()
	waitState(t, c, StateAvailable)
	if c.Snapshot().Version != "2.0.0" {
		t.Fatalf("version = %q", c.Snapshot().Version)
	}
	c.StartCheck() // ignored while available
	c.StartDownload()
	s := waitState(t, c, StateReady)
	if s.Version != "2.0.0" {
		t.Fatalf("ready version = %q", s.Version)
	}
	c.Relaunch()
	c.Relaunch()
	if be.relaunch.Load() != 1 {
		t.Fatalf("relaunch = %d", be.relaunch.Load())
	}
	if watched.Load() == 0 {
		t.Fatal("no watcher calls")
	}
}

func TestControllerDownloadingProgress(t *testing.T) {
	gate := make(chan struct{})
	rel := &fakeRelease{version: "3.0.0"}
	rel.install = func(_ context.Context, progress func(int64, int64)) error {
		progress(1<<20, 4<<20)
		progress(2<<20, 4<<20)
		<-gate
		return nil
	}
	be := &fakeBackend{check: func(context.Context) (Release, error) { return rel, nil }}
	c := New(be, func(fn func()) { fn() }, time.Hour)
	c.StartCheck()
	waitState(t, c, StateAvailable)
	c.StartDownload()
	waitState(t, c, StateDownloading)
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		s := c.Snapshot()
		if s.Downloaded == 2<<20 && s.Total == 4<<20 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if s := c.Snapshot(); s.Downloaded != 2<<20 || s.Total != 4<<20 {
		t.Fatalf("progress = %d/%d", s.Downloaded, s.Total)
	}
	c.StartDownload() // ignored
	close(gate)
	waitState(t, c, StateReady)
}

func TestControllerNoticesAndErrors(t *testing.T) {
	var rel Release
	var checkErr error
	be := &fakeBackend{check: func(context.Context) (Release, error) { return rel, checkErr }}
	c := New(be, func(fn func()) { fn() }, time.Hour)

	c.StartCheck()
	s := waitState(t, c, StateIdle)
	if s.Notice != NoticeUpToDate || s.Err != nil {
		t.Fatalf("up to date snapshot = %+v", s)
	}

	checkErr = errors.New("offline")
	c.StartCheck()
	s = waitState(t, c, StateIdle)
	if s.Err == nil || s.ErrorKind != ErrorCheck || s.Notice != NoticeNone {
		t.Fatalf("check error snapshot = %+v", s)
	}

	checkErr = nil
	installErr := errors.New("disk full")
	fakeRel := &fakeRelease{version: "4.0.0", install: func(context.Context, func(int64, int64)) error { return installErr }}
	rel = fakeRel
	be.check = func(context.Context) (Release, error) { return fakeRel, nil }
	c.StartCheck()
	waitState(t, c, StateAvailable)
	c.StartDownload()
	s = waitState(t, c, StateAvailable)
	if s.Err != installErr || s.ErrorKind != ErrorInstall || s.Version != "4.0.0" {
		t.Fatalf("install error snapshot = %+v", s)
	}
	// retry succeeds
	fakeRel.install = func(context.Context, func(int64, int64)) error { return nil }
	c.StartDownload()
	waitState(t, c, StateReady)
}

func TestControllerBackgroundAndTimer(t *testing.T) {
	be := &fakeBackend{check: func(context.Context) (Release, error) {
		return &fakeRelease{version: "5.0.0", install: func(context.Context, func(int64, int64)) error { return nil }}, nil
	}}
	c := New(be, func(fn func()) { fn() }, 2*time.Hour)
	type scheduled struct {
		d  time.Duration
		fn func()
	}
	var mu sync.Mutex
	var timers []*scheduled
	c.afterFunc = func(d time.Duration, fn func()) func() bool {
		item := &scheduled{d: d, fn: fn}
		mu.Lock()
		timers = append(timers, item)
		mu.Unlock()
		return func() bool { return true }
	}
	c.Start(context.Background())
	mu.Lock()
	if len(timers) != 1 || timers[0].d != c.firstDelay {
		t.Fatalf("timers = %+v", timers)
	}
	fire := timers[0].fn
	mu.Unlock()
	fire()
	waitState(t, c, StateAvailable)
	if c.Snapshot().Notice == NoticeUpToDate {
		t.Fatal("background check showed up-to-date notice")
	}
	mu.Lock()
	if len(timers) != 2 || timers[1].d != 2*time.Hour {
		t.Fatalf("next timer = %+v", timers)
	}
	mu.Unlock()
	c.Close()
	if c.Snapshot().State != StateAvailable {
		t.Fatal("close changed state")
	}
}

func TestControllerErrorDetailsOpen(t *testing.T) {
	be := &fakeBackend{check: func(context.Context) (Release, error) { return nil, errors.New("offline") }}
	c := New(be, func(fn func()) { fn() }, time.Hour)
	c.ShowErrorDetails()
	if c.Snapshot().ErrorDetailsOpen {
		t.Fatal("opened without an error")
	}
	c.StartCheck()
	s := waitState(t, c, StateIdle)
	if s.Err == nil {
		t.Fatal("missing check error")
	}
	c.ShowErrorDetails()
	if !c.Snapshot().ErrorDetailsOpen || !c.ErrorDetailsOpen() {
		t.Fatal("error details did not open")
	}
	c.CloseErrorDetails()
	if c.Snapshot().ErrorDetailsOpen {
		t.Fatal("error details did not close")
	}
	c.ShowErrorDetails()
	c.StartCheck()
	waitState(t, c, StateIdle)
	if c.Snapshot().ErrorDetailsOpen {
		t.Fatal("new check did not close error details")
	}
}

func TestControllerNotificationsUseDispatch(t *testing.T) {
	var queueMu sync.Mutex
	var queued []func()
	dispatch := func(fn func()) {
		queueMu.Lock()
		queued = append(queued, fn)
		queueMu.Unlock()
	}
	drain := func() {
		for {
			queueMu.Lock()
			if len(queued) == 0 {
				queueMu.Unlock()
				return
			}
			fn := queued[0]
			queued = queued[1:]
			queueMu.Unlock()
			fn()
		}
	}
	be := &fakeBackend{check: func(context.Context) (Release, error) { return nil, nil }}
	c := New(be, dispatch, time.Hour)
	var fire func()
	c.afterFunc = func(_ time.Duration, fn func()) func() bool {
		fire = fn
		return func() bool { return true }
	}
	var calls atomic.Int32
	c.Watch(func() { calls.Add(1) })
	c.Start(context.Background())
	fire()
	waitState(t, c, StateChecking)
	if calls.Load() != 0 {
		t.Fatal("watcher ran before dispatch")
	}
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		drain()
		if c.Snapshot().State == StateIdle {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if c.Snapshot().State != StateIdle {
		t.Fatalf("state = %v, want idle", c.Snapshot().State)
	}
	if calls.Load() == 0 {
		t.Fatal("watcher did not run after dispatch")
	}
}
