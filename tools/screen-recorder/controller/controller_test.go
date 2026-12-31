package controller

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"my-tools/tools/screen-recorder/region"
)

type fakeSettings struct {
	mu      sync.Mutex
	raw     json.RawMessage
	watches []func()
}

func (s *fakeSettings) ToolSettings(string) json.RawMessage {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append(json.RawMessage(nil), s.raw...)
}

func (s *fakeSettings) SetToolSettings(_ string, raw json.RawMessage, normalize func(json.RawMessage) (json.RawMessage, error)) error {
	next, err := normalize(raw)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.raw = append(json.RawMessage(nil), next...)
	watches := append([]func(){}, s.watches...)
	s.mu.Unlock()
	for _, fn := range watches {
		fn()
	}
	return nil
}

func (s *fakeSettings) Watch(fn func()) func() {
	s.mu.Lock()
	s.watches = append(s.watches, fn)
	s.mu.Unlock()
	_ = fn
	return func() {}
}

func eventually(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatal("condition was not met")
}

func displays() []region.Display {
	return []region.Display{
		{ID: 1, Bounds: region.Rect{X: 0, Y: 0, Width: 1920, Height: 1080}, Work: region.Rect{X: 0, Y: 0, Width: 1920, Height: 1040}, Scale: 1},
		{ID: 2, Bounds: region.Rect{X: 1920, Y: 0, Width: 1280, Height: 720}, Work: region.Rect{X: 1920, Y: 0, Width: 1280, Height: 720}, Scale: 1},
	}
}

func newAttached(t *testing.T) (*Controller, *fakeSettings, <-chan Command) {
	t.Helper()
	store := &fakeSettings{}
	c, err := New(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	cmds, detach := c.AttachRuntime()
	t.Cleanup(detach)
	c.SetSources(displays(), []Window{{ID: 42, Title: "Notes", App: "editor"}})
	return c, store, cmds
}

func TestSettingsPersistAndValidate(t *testing.T) {
	c, store, _ := newAttached(t)
	if got := c.Settings(); got != Defaults() {
		t.Fatalf("defaults = %+v", got)
	}
	if err := c.SetFrameRate(60); err != nil {
		t.Fatal(err)
	}
	if err := c.SetShowCursor(false); err != nil {
		t.Fatal(err)
	}
	eventually(t, func() bool { return c.Settings() == (Settings{FrameRate: 60, ShowCursor: false}) })
	raw := store.ToolSettings(ToolID)
	var decoded Settings
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.FrameRate != 60 || decoded.ShowCursor {
		t.Fatalf("stored = %+v", decoded)
	}
	if err := c.SetFrameRate(24); !errors.Is(err, ErrInvalidSettings) {
		t.Fatalf("invalid frame rate error = %v", err)
	}
}

func TestStartRequiresRuntimeAndValidSource(t *testing.T) {
	c, err := New(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.Start(Source{Kind: SourceDisplay}); !errors.Is(err, ErrNotReady) {
		t.Fatalf("start without runtime = %v", err)
	}
	cmds, detach := c.AttachRuntime()
	defer detach()
	if err := c.Start(Source{Kind: SourceDisplay}); !errors.Is(err, ErrSourceMissing) {
		t.Fatalf("start without display = %v", err)
	}
	c.SetSources(displays(), nil)
	if err := c.Start(Source{Kind: SourceWindow, WindowID: 9}); !errors.Is(err, ErrSourceMissing) {
		t.Fatalf("start missing window = %v", err)
	}
	if err := c.Start(Source{Kind: SourceDisplay, DisplayID: 2}); err != nil {
		t.Fatal(err)
	}
	cmd := <-cmds
	if cmd.Kind != CommandStart || cmd.Request.Source.DisplayID != 2 || cmd.Request.Gen != 1 {
		t.Fatalf("cmd = %+v", cmd)
	}
	if !c.Dirty() {
		t.Fatal("starting should be dirty")
	}
}

func TestRegionGeometryLocksWhileActive(t *testing.T) {
	c, _, cmds := newAttached(t)
	if err := c.OpenRegion(1); err != nil {
		t.Fatal(err)
	}
	st := c.Snapshot()
	if !st.Region.Open {
		t.Fatal("region should be open")
	}
	start := st.Region.Selection.Rect
	if err := c.MoveRegion(10, 20); err != nil {
		t.Fatal(err)
	}
	moved := c.Snapshot().Region.Selection.Rect
	if moved.X == start.X && moved.Y == start.Y {
		t.Fatal("move did not change region")
	}
	if err := c.ResizeRegion(region.HandleSE, -20, -10); err != nil {
		t.Fatal(err)
	}
	resized := c.Snapshot().Region.Selection.Rect
	if resized.Width >= moved.Width || resized.Height >= moved.Height {
		t.Fatalf("resize = %+v from %+v", resized, moved)
	}
	if err := c.OpenRegion(1); err != nil {
		t.Fatal(err)
	}
	if got := c.Snapshot().Region.Selection.Rect; got != resized {
		t.Fatalf("reopening same display reset region: %+v != %+v", got, resized)
	}
	if err := c.Start(Source{Kind: SourceRegion}); err != nil {
		t.Fatal(err)
	}
	<-cmds
	for _, err := range []error{
		c.MoveRegion(1, 1),
		c.ResizeRegion(region.HandleSE, 1, 1),
		c.ResizeRegionAt(region.HandleSE, 500, 500),
		c.ResetRegion(),
		c.CloseRegion(),
		c.OpenRegion(2),
	} {
		if !errors.Is(err, ErrRegionLocked) {
			t.Fatalf("geometry command during start = %v", err)
		}
	}
	if got := c.Snapshot().Region.Selection.Rect; got != resized {
		t.Fatalf("locked geometry changed: %+v", got)
	}
	c.MarkRecording(1, "C:/out.mp4")
	c.MarkRecording(1, "C:/out.mp4")
	if got := c.Snapshot(); got.Phase != PhaseRecording || got.Region.Selection.Rect != resized {
		t.Fatalf("recording state = %+v", got)
	}
	if err := c.Stop(); err != nil {
		t.Fatal(err)
	}
	if got := c.Snapshot().Phase; got != PhaseFinalizing {
		t.Fatalf("phase after stop = %s", got)
	}
	if err := c.MoveRegion(1, 1); !errors.Is(err, ErrRegionLocked) {
		t.Fatalf("move during finalizing = %v", err)
	}
	c.Finish(1, "C:/out.mp4", ErrorNone, "")
	if got := c.Snapshot(); got.Phase != PhaseIdle || got.Output != "C:/out.mp4" || c.Dirty() {
		t.Fatalf("finished state = %+v dirty=%v", got, c.Dirty())
	}
	if err := c.MoveRegion(1, 1); err != nil {
		t.Fatalf("move after finish = %v", err)
	}
}

func TestStaleGenerationAndNoFramesCancellation(t *testing.T) {
	c, _, cmds := newAttached(t)
	if err := c.Start(Source{Kind: SourceDisplay, DisplayID: 1}); err != nil {
		t.Fatal(err)
	}
	<-cmds
	c.Finish(99, "stale.mp4", ErrorNone, "")
	if got := c.Snapshot(); got.Phase != PhaseStarting {
		t.Fatalf("stale finish changed phase to %s", got.Phase)
	}
	c.MarkRecording(1, "first.mp4")
	if got := c.Snapshot(); got.Phase != PhaseRecording || got.Output != "first.mp4" || got.StartedAt.IsZero() {
		t.Fatalf("mark recording = %+v", got)
	}
	c.Finish(1, "", ErrorNone, "")
	if got := c.Snapshot(); got.Phase != PhaseIdle || got.Output != "first.mp4" {
		t.Fatalf("success = %+v", got)
	}
	if err := c.Start(Source{Kind: SourceDisplay, DisplayID: 1}); err != nil {
		t.Fatal(err)
	}
	if got := c.Snapshot(); got.Output != "" {
		t.Fatalf("new recording kept old output %q", got.Output)
	}
	<-cmds
	c.Finish(2, "", ErrorNoFrames, "")
	if got := c.Snapshot(); got.Phase != PhaseIdle || got.ErrorKind != ErrorNoFrames || c.Dirty() {
		t.Fatalf("no frame cancellation = %+v", got)
	}
}

func TestWindowSourceAndStopErrors(t *testing.T) {
	c, _, cmds := newAttached(t)
	if err := c.Stop(); !errors.Is(err, ErrNothingToStop) {
		t.Fatalf("stop idle = %v", err)
	}
	if err := c.Start(Source{Kind: SourceWindow, WindowID: 42}); err != nil {
		t.Fatal(err)
	}
	cmd := <-cmds
	if cmd.Request.Source.WindowID != 42 {
		t.Fatalf("window start = %+v", cmd.Request)
	}
	if err := c.Start(Source{Kind: SourceDisplay, DisplayID: 1}); !errors.Is(err, ErrBusy) {
		t.Fatalf("double start = %v", err)
	}
	if err := c.Stop(); err != nil {
		t.Fatal(err)
	}
	if got := <-cmds; got.Kind != CommandStop {
		t.Fatalf("stop command = %+v", got)
	}
}
