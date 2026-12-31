package runtime

import (
	"context"
	"errors"
	"image"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"my-tools/tools/screen-recorder/controller"
	"my-tools/tools/screen-recorder/encoding"
	"my-tools/tools/screen-recorder/region"
)

type fakeStream struct {
	frames    chan Frame
	closeOnce sync.Once
	errMu     sync.Mutex
	err       error
}

func newStream(frames []Frame, closed bool) *fakeStream {
	ch := make(chan Frame, len(frames)+1)
	for _, f := range frames {
		ch <- f
	}
	s := &fakeStream{frames: ch}
	if closed {
		s.closeOnce.Do(func() { close(ch) })
	}
	return s
}

func (s *fakeStream) Frames() <-chan Frame { return s.frames }
func (s *fakeStream) Stop() error {
	s.closeOnce.Do(func() { close(s.frames) })
	return nil
}
func (s *fakeStream) Err() error {
	s.errMu.Lock()
	defer s.errMu.Unlock()
	return s.err
}
func (s *fakeStream) setErr(err error) {
	s.errMu.Lock()
	s.err = err
	s.errMu.Unlock()
}

type fakeCapture struct {
	mu       sync.Mutex
	stream   *fakeStream
	startErr error
	starts   int
	source   controller.Source
	settings controller.Settings
}

func (c *fakeCapture) Start(_ context.Context, src controller.Source, settings controller.Settings) (Stream, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.starts++
	c.source = src
	c.settings = settings
	if c.startErr != nil {
		return nil, c.startErr
	}
	return c.stream, nil
}

func (c *fakeCapture) List(context.Context) ([]region.Display, []controller.Window) {
	return []region.Display{{ID: 1, Bounds: region.Rect{X: 0, Y: 0, Width: 1000, Height: 500}, Work: region.Rect{X: 0, Y: 0, Width: 1000, Height: 500}, Scale: 2}}, nil
}

type written struct {
	crop image.Rectangle
	at   time.Duration
}

type fakeEncoder struct {
	mu        sync.Mutex
	path      string
	opts      encoding.Options
	frames    []written
	writeErr  error
	finishErr error
	finished  bool
	aborted   bool
	onWrite   func()
}

func (e *fakeEncoder) WriteFrame(img *image.RGBA, crop image.Rectangle, at time.Duration) error {
	if e.onWrite != nil {
		e.onWrite()
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.writeErr != nil {
		return e.writeErr
	}
	e.frames = append(e.frames, written{crop: crop, at: at})
	return nil
}

func (e *fakeEncoder) Finish() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.finished = true
	return e.finishErr
}

func (e *fakeEncoder) Abort() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.aborted = true
	return nil
}

func (e *fakeEncoder) snapshot() ([]written, bool, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]written(nil), e.frames...), e.finished, e.aborted
}

type fakeFactory struct {
	mu       sync.Mutex
	enc      *fakeEncoder
	err      error
	created  int
	blockNew chan struct{}
	started  chan struct{}
}

func (f *fakeFactory) create(path string, opts encoding.Options) (encoding.Encoder, error) {
	f.mu.Lock()
	f.created++
	block, started := f.blockNew, f.started
	f.mu.Unlock()
	if started != nil {
		close(started)
	}
	if block != nil {
		<-block
	}
	if f.err != nil {
		return nil, f.err
	}
	_ = os.WriteFile(path, []byte("video"), 0o600)
	enc := &fakeEncoder{path: path, opts: opts}
	f.mu.Lock()
	f.enc = enc
	f.mu.Unlock()
	return enc, nil
}

func (f *fakeFactory) snapshot() (*fakeEncoder, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.enc, f.created
}

func newTestController(t *testing.T) (*controller.Controller, *fakeCapture, *fakeFactory, string) {
	t.Helper()
	ctrl, err := controller.New(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "out")
	capture := &fakeCapture{stream: newStream(nil, true)}
	factory := &fakeFactory{}
	deps := Deps{
		Capture:        capture,
		NewEncoder:     factory.create,
		OutputDir:      func() (string, error) { return dir, nil },
		Now:            func() time.Time { return time.Date(2026, 1, 2, 15, 4, 5, 0, time.Local) },
		NewRegionFrame: func(*controller.Controller) func() { return func() {} },
	}
	stop := ActivateWith(ctrl, deps)
	t.Cleanup(func() {
		stop()
		_ = ctrl.Close()
	})
	ctrl.SetSources([]region.Display{{ID: 1, Bounds: region.Rect{Width: 1000, Height: 500}, Work: region.Rect{Width: 1000, Height: 500}, Scale: 2}}, nil)
	return ctrl, capture, factory, dir
}

func waitState(t *testing.T, ctrl *controller.Controller, cond func(controller.State) bool) controller.State {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		st := ctrl.Snapshot()
		if cond(st) {
			return st
		}
		time.Sleep(3 * time.Millisecond)
	}
	t.Fatalf("state condition not met: %+v", ctrl.Snapshot())
	return controller.State{}
}

func frame(width, height int, at time.Duration) Frame {
	return Frame{Image: image.NewRGBA(image.Rect(0, 0, width, height)), Time: int64(at)}
}

func files(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}
