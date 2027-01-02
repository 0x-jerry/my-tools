package controller

import (
	"context"
	"testing"
	"time"

	"my-tools/tools/translate/adapter"
)

func TestInstallAssetsRunInParallel(t *testing.T) {
	c, ad := newTest(t)
	started := make(chan string, 2)
	release := make(chan struct{})
	ad.mu.Lock()
	ad.installAsset = func(ctx context.Context, id string, progress func(adapter.Progress)) error {
		started <- id
		progress(adapter.Progress{Downloaded: 1, Total: 2})
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-release:
		}
		progress(adapter.Progress{Downloaded: 2, Total: 2})
		return nil
	}
	ad.mu.Unlock()
	if err := c.StartInstallAsset("a"); err != nil {
		t.Fatal(err)
	}
	if err := c.StartInstallAsset("b"); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for i := 0; i < 2; i++ {
		select {
		case id := <-started:
			seen[id] = true
		case <-time.After(time.Second):
			t.Fatal("downloads did not start in parallel")
		}
	}
	if !seen["a"] || !seen["b"] {
		t.Fatalf("started: %v", seen)
	}
	if st := c.Snapshot(); !st.Installing || st.Progress.Total == 0 {
		t.Fatalf("state: %+v", st)
	}
	close(release)
	wait(t, func() bool { return !c.Snapshot().Installing })
}

func TestCancelInstallAssetCancelsOnlyOne(t *testing.T) {
	c, ad := newTest(t)
	started := make(chan string, 2)
	ad.mu.Lock()
	ad.installAsset = func(ctx context.Context, id string, progress func(adapter.Progress)) error {
		started <- id
		<-ctx.Done()
		return ctx.Err()
	}
	ad.mu.Unlock()
	if err := c.StartInstallAsset("a"); err != nil {
		t.Fatal(err)
	}
	if err := c.StartInstallAsset("b"); err != nil {
		t.Fatal(err)
	}
	<-started
	<-started
	c.CancelInstallAsset("a")
	wait(t, func() bool { return c.Snapshot().Installing })
	c.CancelInstallAsset("b")
	wait(t, func() bool { return !c.Snapshot().Installing })
}
