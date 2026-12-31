package observer

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestNotifySnapshotsAndUnsubscribeIsIdempotent(t *testing.T) {
	var set Set
	var calls atomic.Int32
	off := set.Add(func() { calls.Add(1) })
	set.Notify()
	set.Notify()
	off()
	off()
	set.Notify()
	if calls.Load() != 2 {
		t.Fatalf("calls = %d, want 2", calls.Load())
	}
}

func TestNotifyAllowsCallbackToUnsubscribe(t *testing.T) {
	var set Set
	var calls atomic.Int32
	var off func()
	off = set.Add(func() {
		calls.Add(1)
		off()
	})
	set.Notify()
	set.Notify()
	if calls.Load() != 1 {
		t.Fatalf("calls = %d, want 1", calls.Load())
	}
}

func TestNotifyAsyncAndClear(t *testing.T) {
	var set Set
	done := make(chan struct{})
	set.Add(func() { close(done) })
	set.NotifyAsync()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("async notification did not run")
	}
	var calls atomic.Int32
	set.Add(func() { calls.Add(1) })
	set.Clear()
	set.Notify()
	if calls.Load() != 0 {
		t.Fatalf("calls after clear = %d, want 0", calls.Load())
	}
}
