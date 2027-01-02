package controller

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestInstallAssetsRunInParallelAndCancelOne(t *testing.T) {
	f := newFixture(t)
	started := map[string]chan struct{}{}
	release := map[string]chan struct{}{}
	for _, id := range []string{"engine", "voice:suqing"} {
		started[id] = make(chan struct{})
		release[id] = make(chan struct{})
	}
	var mu sync.Mutex
	f.mgr.install = func(ctx context.Context, id string, progress func(int64, int64)) error {
		mu.Lock()
		st, ok := started[id]
		rel := release[id]
		mu.Unlock()
		if ok {
			close(st)
		}
		if ok {
			select {
			case <-rel:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if progress != nil {
			progress(10, 10)
		}
		f.mgr.mark(id)
		return nil
	}
	if err := f.ctrl.StartInstallAsset("engine"); err != nil {
		t.Fatal(err)
	}
	if err := f.ctrl.StartInstallAsset("voice:suqing"); err != nil {
		t.Fatal(err)
	}
	<-started["engine"]
	<-started["voice:suqing"]
	if err := f.ctrl.StartInstallAsset("engine"); err != nil {
		t.Fatalf("duplicate active install: %v", err)
	}
	f.ctrl.CancelInstallAsset("voice:suqing")
	close(release["engine"])
	waitFor(t, func() bool { return !f.ctrl.Snapshot().Installing })
	f.mgr.mu.Lock()
	engine, suqing := f.mgr.assets["engine"], f.mgr.assets["voice:suqing"]
	f.mgr.mu.Unlock()
	if !engine || suqing {
		t.Fatalf("assets after cancel: engine=%v suqing=%v", engine, suqing)
	}
	if f.ctrl.Snapshot().Installed {
		t.Fatal("installed without voice")
	}
	if err := f.ctrl.Synthesize("你好"); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("without voice: %v", err)
	}
}

func TestSynthesisRequiresEngineAndSelectedVoice(t *testing.T) {
	f := newFixture(t)
	f.mgr.mark("engine")
	if err := f.ctrl.Synthesize("你好"); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("engine only: %v", err)
	}
	f.mgr.mark("voice:suqing")
	if err := f.ctrl.Synthesize("你好"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return f.ctrl.Snapshot().Phase == PhasePlaying })
	f.player.finish()
	waitFor(t, func() bool { return f.ctrl.Snapshot().Phase == PhaseIdle })
	if err := f.ctrl.SetVoice("linxi"); err != nil {
		t.Fatal(err)
	}
	if f.ctrl.Snapshot().Installed {
		t.Fatal("linxi voice should not be installed")
	}
	if err := f.ctrl.Synthesize("你好"); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("missing selected voice: %v", err)
	}
}
