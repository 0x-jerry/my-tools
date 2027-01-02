package runtime

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/tools/asr/adapter/tinyasr"
	"my-tools/tools/asr/controller"
	"my-tools/tools/asr/hotkey"
	"my-tools/tools/asr/platform"
	"my-tools/tools_kit/downloader"
)

type fakeStream struct {
	chunks  chan []int16
	once    sync.Once
	stopped chan struct{}
	mu      sync.Mutex
	err     error
}

func newFakeStream() *fakeStream {
	return &fakeStream{chunks: make(chan []int16, 8), stopped: make(chan struct{})}
}
func (s *fakeStream) Chunks() <-chan []int16 { return s.chunks }
func (s *fakeStream) Stop() {
	s.once.Do(func() {
		close(s.stopped)
		close(s.chunks)
	})
}
func (s *fakeStream) Err() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}
func (s *fakeStream) send(chunk []int16) {
	s.chunks <- chunk
}

type fakeCapture struct {
	mu      sync.Mutex
	streams []*fakeStream
	err     error
}

func (c *fakeCapture) Start() (Stream, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil {
		return nil, c.err
	}
	s := newFakeStream()
	c.streams = append(c.streams, s)
	return s, nil
}
func (c *fakeCapture) last() *fakeStream {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.streams) == 0 {
		return nil
	}
	return c.streams[len(c.streams)-1]
}

type fakeHook struct {
	mu     sync.Mutex
	chord  hotkey.Chord
	cb     platform.KeyboardCallbacks
	closed bool
}

func (h *fakeHook) Close() error {
	h.mu.Lock()
	h.closed = true
	h.mu.Unlock()
	return nil
}
func (h *fakeHook) isClosed() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.closed
}

type fakeInjector struct {
	mu     sync.Mutex
	err    error
	target uintptr
	text   string
	calls  int
}

func (i *fakeInjector) Type(target uintptr, text string) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.calls++
	i.target = target
	i.text = text
	return i.err
}
func (i *fakeInjector) snapshot() (int, uintptr, string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.calls, i.target, i.text
}

type fakeTimer struct {
	delay   time.Duration
	fn      func()
	stopped bool
	fired   bool
}

func (t *fakeTimer) active() bool { return !t.stopped && !t.fired }

type fakeSchedule struct {
	mu     sync.Mutex
	timers []*fakeTimer
}

func (s *fakeSchedule) schedule(d time.Duration, fn func()) func() {
	s.mu.Lock()
	t := &fakeTimer{delay: d, fn: fn}
	s.timers = append(s.timers, t)
	s.mu.Unlock()
	return func() {
		s.mu.Lock()
		t.stopped = true
		s.mu.Unlock()
	}
}
func (s *fakeSchedule) latestActive() *fakeTimer {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, v := range slices.Backward(s.timers) {
		if v.active() {
			return v
		}
	}
	return nil
}
func (s *fakeSchedule) latestDelay(delay time.Duration) *fakeTimer {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, v := range slices.Backward(s.timers) {
		if v.delay == delay && v.active() {
			return v
		}
	}
	return nil
}
func (s *fakeSchedule) fireTimer(t *fakeTimer) bool {
	if t == nil {
		return false
	}
	s.mu.Lock()
	if !t.active() {
		s.mu.Unlock()
		return false
	}
	t.fired = true
	fn := t.fn
	s.mu.Unlock()
	fn()
	return true
}
func (s *fakeSchedule) fire() {
	s.fireTimer(s.latestActive())
}
func (s *fakeSchedule) fireDelay(delay time.Duration) bool {
	return s.fireTimer(s.latestDelay(delay))
}
func (s *fakeSchedule) invokeTimer(t *fakeTimer) {
	if t == nil {
		return
	}
	s.mu.Lock()
	fn := t.fn
	s.mu.Unlock()
	if fn != nil {
		fn()
	}
}
func (s *fakeSchedule) hasActive(delay time.Duration) bool {
	return s.latestDelay(delay) != nil
}
func (s *fakeSchedule) activeCount(delay time.Duration) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, t := range s.timers {
		if t.delay == delay && t.active() {
			n++
		}
	}
	return n
}

type harness struct {
	t       *testing.T
	ctrl    *controller.Controller
	r       *Runtime
	engine  *fakeEngine
	capture *fakeCapture
	inject  *fakeInjector
	sched   *fakeSchedule
	mu      sync.Mutex
	hooks   []*fakeHook
}

func installedController(t *testing.T) *controller.Controller {
	t.Helper()
	root := t.TempDir()
	hashA := strings.Repeat("a", 64)
	hashB := strings.Repeat("b", 64)
	hashC := strings.Repeat("c", 64)
	hashD := strings.Repeat("d", 64)
	cat := tinyasr.DefaultCatalog()
	cat.Wasm = downloader.Spec{Size: 4, SHA256: hashA}
	cat.TinyLID = downloader.Spec{Size: 3, SHA256: hashD}
	cat.VAD = downloader.Spec{Size: 2, SHA256: hashC}
	makeModel := func(lang, detectCode, modelHash string) tinyasr.ModelSpec {
		return tinyasr.ModelSpec{
			Language: lang, DetectCode: detectCode, File: "model.tzf",
			Model: downloader.Spec{Size: 3, SHA256: modelHash},
		}
	}
	cat.Models = map[string]tinyasr.ModelSpec{
		"zh": makeModel("zh", "zh", hashB),
		"en": makeModel("en", "en", hashB),
	}
	writeMarker := func(dir string, v any) {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "installed.json"), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	asrRoot := filepath.Join(root, "asr")
	wasmDir := filepath.Join(asrRoot, "wasm", hashA[:12])
	writeMarker(wasmDir, map[string]string{"wasmSha": hashA, "lidSha": hashD, "vadSha": hashC})
	for name, data := range map[string]string{"tinyasr.wasm": "wasm", "tinylid.bin": "lid", "vad.onnx": "vd"} {
		if err := os.WriteFile(filepath.Join(wasmDir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for lang := range cat.Models {
		modelDir := filepath.Join(asrRoot, "models", lang+"-"+hashB[:12])
		writeMarker(modelDir, map[string]string{"modelSha": hashB})
		if err := os.WriteFile(filepath.Join(modelDir, "model.tzf"), []byte("mdl"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	settings := appsettings.NewController(appsettings.NewStore(t.TempDir()), appsettings.DefaultPreferences())
	ctrl := controller.New(context.Background(), settings, tinyasr.New(tinyasr.NewManager(root, cat)))
	t.Cleanup(func() { _ = ctrl.Close() })
	return ctrl
}

func newHarness(t *testing.T) *harness {
	return newHarnessWithLanguage(t, "zh")
}

func newHarnessWithLanguage(t *testing.T, language string) *harness {
	t.Helper()
	ctrl := installedController(t)
	if err := ctrl.SetLanguage(language); err != nil {
		t.Fatal(err)
	}
	h := &harness{
		t:       t,
		ctrl:    ctrl,
		engine:  &fakeEngine{finishText: "hello world"},
		capture: &fakeCapture{},
		inject:  &fakeInjector{},
		sched:   &fakeSchedule{},
	}
	h.r = newRuntime(h.ctrl, h.engine, h.capture, h.inject,
		func(chord hotkey.Chord, cb platform.KeyboardCallbacks) (platform.KeyboardHook, error) {
			hk := &fakeHook{chord: chord, cb: cb}
			h.mu.Lock()
			h.hooks = append(h.hooks, hk)
			h.mu.Unlock()
			return hk, nil
		}, h.sched.schedule)
	h.r.start()
	t.Cleanup(func() { h.r.Stop() })
	h.wait("ready", func() bool { return h.ctrl.Snapshot().Phase == controller.PhaseReady })
	return h
}

func (h *harness) wait(what string, cond func() bool) {
	h.t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	h.t.Fatalf("timed out waiting for %s (state=%+v)", what, h.ctrl.Snapshot())
}

func (h *harness) currentHook() *fakeHook {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.hooks) == 0 {
		return nil
	}
	return h.hooks[len(h.hooks)-1]
}
