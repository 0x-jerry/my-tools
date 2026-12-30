package tinyasr

import (
	"runtime/debug"
	"strings"

	"my-tools/tools/asr/adapter"
	lowlevel "my-tools/tools/asr/adapter/tinyasr/wasm"
)

type Engine struct {
	mgr   *Manager
	inner *wasmEngine
	spec  adapter.Spec
}

func newEngine(mgr *Manager, spec adapter.Spec) *Engine {
	return &Engine{mgr: mgr, spec: spec}
}

func (e *Engine) ensure() error {
	paths, err := e.mgr.EnginePaths()
	if err != nil {
		return err
	}
	if e.inner == nil || e.inner.wasmPath != paths.Wasm {
		_ = e.Close()
		e.inner = &wasmEngine{wasmPath: paths.Wasm}
	}
	return nil
}

func (e *Engine) Load(language string) error {
	spec, ok := e.mgr.Catalog().Models[language]
	if !ok {
		return adapter.ErrLanguage
	}
	paths, err := e.mgr.Paths(language)
	if err != nil {
		return err
	}
	if err := e.ensure(); err != nil {
		return err
	}
	detect := spec.DetectCode
	if detect == "" {
		detect = language
	}
	return e.inner.Load(paths.Model, paths.VAD, detect)
}

func (e *Engine) LoadLanguageID() error {
	if !e.spec.SupportsLanguageID {
		return adapter.ErrLanguageIDUnsupported
	}
	paths, err := e.mgr.EnginePaths()
	if err != nil {
		return err
	}
	if err := e.ensure(); err != nil {
		return err
	}
	return e.inner.LoadLanguageID(paths.LID, paths.VAD)
}

func (e *Engine) UnloadLanguageID() {
	if e.inner != nil {
		e.inner.UnloadLanguageID()
	}
}

func (e *Engine) DetectLanguage(samples []int16, candidates []string) (string, error) {
	if e.inner == nil {
		return "", adapter.ErrNoEngine
	}
	internal := make([]string, 0, len(candidates))
	for _, code := range candidates {
		spec, ok := e.mgr.Catalog().Models[code]
		if !ok {
			continue
		}
		detect := spec.DetectCode
		if detect == "" {
			detect = code
		}
		internal = append(internal, detect)
	}
	if len(internal) == 0 {
		return "", nil
	}
	found, err := e.inner.DetectLanguage(samples, internal)
	if err != nil || found == "" {
		return found, err
	}
	for _, lang := range candidates {
		spec, ok := e.mgr.Catalog().Models[lang]
		if !ok {
			continue
		}
		detect := spec.DetectCode
		if detect == "" {
			detect = lang
		}
		if strings.EqualFold(found, detect) {
			return lang, nil
		}
	}
	return found, nil
}

func (e *Engine) Start() (adapter.Session, error) {
	if e.inner == nil {
		return nil, adapter.ErrNoEngine
	}
	return e.inner.Start()
}

func (e *Engine) Close() error {
	if e.inner == nil {
		return nil
	}
	err := e.inner.Close()
	e.inner = nil
	return err
}

type wasmEngine struct {
	wasmPath string
	e        *lowlevel.Engine
}

func (w *wasmEngine) ensure() error {
	if w.e != nil {
		return nil
	}
	e, err := lowlevel.New(w.wasmPath)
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
		return "", adapter.ErrNoEngine
	}
	return w.e.DetectLanguagePCM16(samples, candidates)
}

func (w *wasmEngine) Start() (adapter.Session, error) {
	if w.e == nil {
		return nil, adapter.ErrNoEngine
	}
	s, err := w.e.Start()
	if err != nil {
		return nil, err
	}
	return wasmSession{s: s}, nil
}

type wasmSession struct{ s *lowlevel.Session }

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
