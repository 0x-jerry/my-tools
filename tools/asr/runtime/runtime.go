package runtime

import (
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"my-tools/tools/asr/assets"
	"my-tools/tools/asr/controller"
	"my-tools/tools/asr/hotkey"
	"my-tools/tools/asr/platform"

	audioPkg "my-tools/tools/asr/audio"
)

var errNoEngine = errors.New("asr: engine is not loaded")

// Stream is one microphone capture stream.
type Stream interface {
	Chunks() <-chan []int16
	Stop()
	Err() error
}

// Capture creates microphone streams.
type Capture interface {
	Start() (Stream, error)
}

type hookInstaller func(hotkey.Chord, platform.KeyboardCallbacks) (platform.KeyboardHook, error)

type controlKind int

const (
	controlStart controlKind = iota + 1
	controlStop
	controlIdleUnload
)

type controlMsg struct {
	kind   controlKind
	target uintptr
	gen    uint64
}

// Runtime wires the hotkey, microphone, Wasm engine and text injector.
type Runtime struct {
	ctrl      *controller.Controller
	engine    Engine
	capture   Capture
	injector  platform.Injector
	install   hookInstaller
	schedule  func(time.Duration, func()) func()
	maxRecord time.Duration

	control chan controlMsg
	config  chan struct{}
	quit    chan struct{}
	done    chan struct{}

	stopOnce sync.Once
	stopping atomic.Bool
	allowed  atomic.Bool
	unwatch  func()

	hook        platform.KeyboardHook
	loadedLang  string
	loadedChord hotkey.Chord
	lidReady    bool
	stream      Stream
	chunks      <-chan []int16
	recording   bool
	recordLang  string
	buffer      []int16
	session     Session
	partial     string
	nextDetect  int
	target      uintptr
	gen         uint64
	timerStop   func()
	idleStop    func()
	idleDelay   time.Duration
	idleGen     uint64
	pendingCfg  bool
	prepCh      chan prepResult
	prepErr     error
}

// Activate starts the runtime using the real Windows/Wasm implementations.
func Activate(ctrl *controller.Controller) (func(), error) {
	r := newRuntime(ctrl, &lazyEngine{ctrl: ctrl}, captureAdapter{audioPkg.NewCapture()}, platform.NewInjector(),
		platform.InstallKeyboardHook,
		func(d time.Duration, fn func()) func() {
			t := time.AfterFunc(d, fn)
			return func() { t.Stop() }
		})
	r.start()
	return func() { r.Stop() }, nil
}

type captureAdapter struct{ inner audioPkg.Capture }

func (a captureAdapter) Start() (Stream, error) {
	s, err := a.inner.Start()
	if err != nil {
		return nil, err
	}
	return s, nil
}

func newRuntime(ctrl *controller.Controller, engine Engine, capture Capture, injector platform.Injector, install hookInstaller, schedule func(time.Duration, func()) func()) *Runtime {
	if schedule == nil {
		schedule = func(d time.Duration, fn func()) func() {
			t := time.AfterFunc(d, fn)
			return func() { t.Stop() }
		}
	}
	return &Runtime{
		ctrl: ctrl, engine: engine, capture: capture, injector: injector, install: install, schedule: schedule,
		maxRecord: 120 * time.Second,
		control:   make(chan controlMsg, 16), config: make(chan struct{}, 1),
		quit: make(chan struct{}), done: make(chan struct{}),
	}
}

func (r *Runtime) start() {
	r.unwatch = r.ctrl.SubscribeConfig(r.requestConfig)
	go r.loop()
}

func (r *Runtime) requestConfig() {
	select {
	case r.config <- struct{}{}:
	default:
	}
}

func (r *Runtime) onDown(target uintptr) {
	if !r.allowed.Load() {
		return
	}
	select {
	case r.control <- controlMsg{kind: controlStart, target: target}:
	default:
	}
}

func (r *Runtime) onUp() {
	msg := controlMsg{kind: controlStop}
	select {
	case r.control <- msg:
	default:
		go func() {
			select {
			case r.control <- msg:
			case <-r.quit:
			}
		}()
	}
}

// Stop interrupts recording, releases devices and waits for cleanup.
func (r *Runtime) Stop() {
	r.stopOnce.Do(func() {
		r.stopping.Store(true)
		r.allowed.Store(false)
		if r.unwatch != nil {
			r.unwatch()
		}
		close(r.quit)
		<-r.done
	})
}

func (r *Runtime) loop() {
	defer close(r.done)
	r.reconcile()
	for {
		var chunks <-chan []int16
		if r.recording {
			chunks = r.chunks
		}
		var prep <-chan prepResult
		if r.prepCh != nil {
			prep = r.prepCh
		}
		select {
		case <-r.quit:
			r.cleanup()
			return
		case msg := <-r.control:
			switch msg.kind {
			case controlStart:
				r.startRecording(msg.target)
			case controlStop:
				r.stopRecording(msg.gen)
			case controlIdleUnload:
				if msg.gen == r.idleGen && !r.recording && !r.stopping.Load() {
					r.idleStop = nil
					r.idleDelay = 0
					r.releaseEngine()
				}
			}
		case <-r.config:
			if r.recording {
				r.pendingCfg = true
			} else {
				r.reconcile()
			}
		case res := <-prep:
			r.applyPrep(res)
		case chunk, ok := <-chunks:
			if !ok {
				if r.recording {
					r.stopRecording(0)
				}
				continue
			}
			if r.recording {
				if err := r.handleChunk(chunk); err != nil {
					r.failRecording(err)
				}
			}
		}
	}
}

func (r *Runtime) installHook(chord hotkey.Chord) error {
	if r.hook != nil {
		_ = r.hook.Close()
		r.hook = nil
	}
	h, err := r.install(chord, platform.KeyboardCallbacks{OnDown: r.onDown, OnUp: r.onUp})
	if err != nil {
		return err
	}
	r.hook = h
	r.loadedChord = chord
	return nil
}

func (r *Runtime) ensureHook(chord hotkey.Chord) error {
	if r.hook != nil && r.loadedChord == chord {
		return nil
	}
	return r.installHook(chord)
}

func (r *Runtime) releaseEngine() {
	r.cancelIdle()
	if r.session != nil {
		_ = r.session.Close()
		r.session = nil
	}
	if r.engine != nil {
		_ = r.engine.Close()
	}
	r.loadedLang = ""
	r.lidReady = false
	r.prepErr = nil
	r.buffer = nil
	r.partial = ""
	r.nextDetect = 0
}

func (r *Runtime) unloadEngine() {
	if r.hook != nil {
		_ = r.hook.Close()
		r.hook = nil
	}
	r.releaseEngine()
	r.clearPartial()
	r.loadedChord = hotkey.Chord{}
	r.recording = false
	r.stream = nil
	r.chunks = nil
	r.stopTimer()
	r.allowed.Store(false)
}

func (r *Runtime) loadModel(modelID string) error {
	paths, err := r.ctrl.Paths(modelID)
	if err != nil {
		return err
	}
	spec, ok := r.ctrl.Catalog().Models[modelID]
	if !ok {
		return assets.ErrLanguage
	}
	lang := spec.DetectCode
	if lang == "" {
		lang = spec.Language
	}
	if lang == "" {
		lang = modelID
	}
	return r.engine.Load(paths.Model, paths.VAD, lang)
}

func (r *Runtime) reconcile() {
	if r.stopping.Load() {
		return
	}
	settings := r.ctrl.Settings()
	chord, err := hotkey.Parse(settings.Hotkey)
	if err != nil {
		r.unloadEngine()
		r.ctrl.SetRuntimeState(controller.PhaseError, "", "invalid hotkey")
		return
	}
	if _, err := r.ctrl.EnginePaths(); err != nil {
		r.unloadEngine()
		r.ctrl.SetRuntimeState(controller.PhaseMissing, "", "")
		return
	}
	if settings.Language == controller.LanguageAuto {
		if len(r.ctrl.InstalledModels()) == 0 {
			r.unloadEngine()
			r.ctrl.SetRuntimeState(controller.PhaseMissing, "", "")
			return
		}
	} else if _, err := r.ctrl.Paths(settings.Language); err != nil {
		r.unloadEngine()
		r.ctrl.SetRuntimeState(controller.PhaseMissing, "", "")
		return
	}
	if err := r.ensureHook(chord); err != nil {
		r.unloadEngine()
		r.ctrl.SetRuntimeState(controller.PhaseError, "", err.Error())
		return
	}
	if !r.recording && r.idleStop != nil {
		delay := time.Duration(settings.UnloadMinutes) * time.Minute
		if delay != r.idleDelay {
			r.scheduleIdle()
		}
	}
	r.ctrl.SetRuntimeState(controller.PhaseReady, "", "")
	r.allowed.Store(true)
}

func (r *Runtime) cancelIdle() {
	r.idleGen++
	if r.idleStop != nil {
		r.idleStop()
		r.idleStop = nil
	}
	r.idleDelay = 0
}

func (r *Runtime) scheduleIdle() {
	r.cancelIdle()
	delay := time.Duration(r.ctrl.Settings().UnloadMinutes) * time.Minute
	if delay <= 0 {
		return
	}
	gen := r.idleGen
	r.idleDelay = delay
	r.idleStop = r.schedule(delay, func() {
		select {
		case r.control <- controlMsg{kind: controlIdleUnload, gen: gen}:
		case <-r.quit:
		}
	})
}

func (r *Runtime) cleanup() {
	r.allowed.Store(false)
	r.recording = false
	r.stopTimer()
	r.closeStream()
	if r.prepCh != nil {
		r.waitPrep()
	}
	if r.hook != nil {
		_ = r.hook.Close()
		r.hook = nil
	}
	r.releaseEngine()
	r.loadedChord = hotkey.Chord{}
	r.clearPartial()
}
