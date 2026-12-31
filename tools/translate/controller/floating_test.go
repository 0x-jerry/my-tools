package controller

import (
	"context"
	"sync"
	"testing"
	"time"

	"my-tools/tools/translate/adapter"
)

type engineCall struct {
	text string
	gate chan struct{}
}

type gatedEngine struct {
	calls  chan engineCall
	mu     sync.Mutex
	closed bool
}

func (e *gatedEngine) Translate(_ context.Context, text string) (string, error) {
	gate := make(chan struct{})
	e.calls <- engineCall{text: text, gate: gate}
	<-gate
	return "translated:" + text, nil
}

func (e *gatedEngine) Close() error {
	e.mu.Lock()
	e.closed = true
	e.mu.Unlock()
	return nil
}

func newGated(t *testing.T, installed bool) (*Controller, *fakeAdapter, *gatedEngine) {
	t.Helper()
	eng := &gatedEngine{calls: make(chan engineCall, 4)}
	ad := &fakeAdapter{installed: installed, newEngine: func() adapter.Engine { return eng }}
	reg, err := adapter.NewRegistry(fakeFactory{ad})
	if err != nil {
		t.Fatal(err)
	}
	c, err := New(context.Background(), nil, reg, "data", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c, ad, eng
}

func nextCall(t *testing.T, eng *gatedEngine) engineCall {
	t.Helper()
	select {
	case call := <-eng.calls:
		return call
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for translation")
		return engineCall{}
	}
}

func TestFloatingQueuesLatestWithoutTouchingPageState(t *testing.T) {
	c, _, eng := newGated(t, true)
	if err := c.Translate("page"); err != nil {
		t.Fatal(err)
	}
	pageCall := nextCall(t, eng)
	if pageCall.text != "page" {
		t.Fatalf("page call = %q", pageCall.text)
	}
	if err := c.TranslateFloating("first"); err != nil {
		t.Fatal(err)
	}
	if err := c.TranslateFloating("second"); err != nil {
		t.Fatal(err)
	}
	st := c.Floating()
	if st.Source != "second" || st.Phase != FloatingWaiting {
		t.Fatalf("floating while queued = %+v", st)
	}
	if c.Dirty() != true {
		t.Fatal("page translation should stay dirty")
	}
	close(pageCall.gate)
	next := nextCall(t, eng)
	if next.text != "second" {
		t.Fatalf("queued call = %q", next.text)
	}
	close(next.gate)
	wait(t, func() bool { return c.Floating().Phase == FloatingDone })
	if got := c.Floating().Result; got != "translated:second" {
		t.Fatalf("floating result = %q", got)
	}
	if got := c.Snapshot().Result; got != "translated:page" {
		t.Fatalf("page result = %q", got)
	}
}

func TestFloatingWhileInstallingWaitsForModels(t *testing.T) {
	c, ad, eng := newGated(t, false)
	started := make(chan struct{})
	release := make(chan struct{})
	ad.install = func(_ context.Context, _ func(adapter.Progress)) error {
		close(started)
		<-release
		ad.mu.Lock()
		ad.installed = true
		ad.mu.Unlock()
		return nil
	}
	if err := c.StartInstall(); err != nil {
		t.Fatal(err)
	}
	<-started
	if err := c.TranslateFloating("hello"); err != nil {
		t.Fatal(err)
	}
	if st := c.Floating(); st.Phase != FloatingWaiting || st.Source != "hello" {
		t.Fatalf("floating during install = %+v", st)
	}
	close(release)
	call := nextCall(t, eng)
	if call.text != "hello" {
		t.Fatalf("call = %q", call.text)
	}
	close(call.gate)
	wait(t, func() bool { return c.Floating().Phase == FloatingDone })
	if got := c.Floating().Result; got != "translated:hello" {
		t.Fatalf("result = %q", c.Floating().Result)
	}
}

func TestFloatingDoesNotMakePageDirty(t *testing.T) {
	c, _, eng := newGated(t, true)
	if err := c.TranslateFloating("hello"); err != nil {
		t.Fatal(err)
	}
	call := nextCall(t, eng)
	if c.Dirty() {
		t.Fatal("floating translation marked page dirty")
	}
	if err := c.SetTo("en"); err == nil {
		t.Fatal("settings changed while floating translation active")
	}
	close(call.gate)
	wait(t, func() bool { return c.Floating().Phase == FloatingDone })
}
