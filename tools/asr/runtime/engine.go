package runtime

import (
	"runtime/debug"

	"my-tools/tools/asr/controller"
	"my-tools/tools/asr/tinyasr"
)

// lazyEngine resolves installed engine paths when Wasm must be instantiated.
type lazyEngine struct {
	ctrl  *controller.Controller
	inner *wasmEngine
}

func (l *lazyEngine) ensureEngine() error {
	paths, err := l.ctrl.EnginePaths()
	if err != nil {
		return err
	}
	if l.inner == nil || l.inner.wasmPath != paths.Wasm {
		_ = l.Close()
		l.inner = &wasmEngine{wasmPath: paths.Wasm}
	}
	return nil
}

func (l *lazyEngine) Load(modelPath, vadPath, lang string) error {
	if err := l.ensureEngine(); err != nil {
		return err
	}
	return l.inner.Load(modelPath, vadPath, lang)
}

func (l *lazyEngine) LoadLanguageID(lidPath, vadPath string) error {
	if err := l.ensureEngine(); err != nil {
		return err
	}
	return l.inner.LoadLanguageID(lidPath, vadPath)
}

func (l *lazyEngine) UnloadLanguageID() {
	if l.inner != nil {
		l.inner.UnloadLanguageID()
	}
}

func (l *lazyEngine) DetectLanguage(samples []int16, candidates []string) (string, error) {
	if l.inner == nil {
		return "", errNoEngine
	}
	return l.inner.DetectLanguage(samples, candidates)
}

func (l *lazyEngine) Start() (Session, error) {
	if l.inner == nil {
		return nil, errNoEngine
	}
	return l.inner.Start()
}

func (l *lazyEngine) Close() error {
	if l.inner == nil {
		return nil
	}
	err := l.inner.Close()
	l.inner = nil
	return err
}

// Session is one streaming recognition session.
type Session interface {
	Push(samples []int16) error
	LiveText() string
	Finish() (string, error)
	Close() error
}

// Engine owns one Wasm runtime and its loaded models.
type Engine interface {
	Load(modelPath, vadPath, lang string) error
	LoadLanguageID(lidPath, vadPath string) error
	UnloadLanguageID()
	DetectLanguage(samples []int16, candidates []string) (string, error)
	Start() (Session, error)
	Close() error
}

type wasmEngine struct {
	wasmPath string
	e        *tinyasr.Engine
}

func (w *wasmEngine) ensure() error {
	if w.e != nil {
		return nil
	}
	e, err := tinyasr.New(w.wasmPath)
	if err != nil {
		return err
	}
	w.e = e
	return nil
}

func (w *wasmEngine) Load(modelPath, vadPath, lang string) error {
	if err := w.ensure(); err != nil {
		return err
	}
	return w.e.Load(modelPath, vadPath, lang)
}

func (w *wasmEngine) LoadLanguageID(lidPath, vadPath string) error {
	if err := w.ensure(); err != nil {
		return err
	}
	return w.e.LoadLanguageID(lidPath, vadPath)
}

func (w *wasmEngine) UnloadLanguageID() {
	if w.e != nil {
		w.e.UnloadLanguageID()
	}
}

func (w *wasmEngine) DetectLanguage(samples []int16, candidates []string) (string, error) {
	if w.e == nil {
		return "", errNoEngine
	}
	return w.e.DetectLanguagePCM16(samples, candidates)
}

func (w *wasmEngine) Start() (Session, error) {
	if w.e == nil {
		return nil, errNoEngine
	}
	s, err := w.e.Start()
	if err != nil {
		return nil, err
	}
	return wasmSession{s: s}, nil
}

type wasmSession struct{ s *tinyasr.Session }

func (s wasmSession) Push(samples []int16) error { return s.s.PushPCM16(samples) }
func (s wasmSession) LiveText() string           { return s.s.LiveText() }
func (s wasmSession) Finish() (string, error)    { return s.s.Finish() }
func (s wasmSession) Close() error               { return s.s.Close() }

func (w *wasmEngine) Close() error {
	if w.e == nil {
		return nil
	}
	err := w.e.Close()
	w.e = nil
	debug.FreeOSMemory()
	return err
}
