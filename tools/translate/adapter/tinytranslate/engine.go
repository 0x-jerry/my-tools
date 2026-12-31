package tinytranslate

import (
	"context"
	"sync"

	"my-tools/tools/translate/adapter"
	"my-tools/tools/translate/adapter/tinytranslate/wasm"
)

type engine struct {
	paths  [6]string
	mu     sync.Mutex
	wasm   *wasm.Engine
	closed bool
}

func newEngine(wasmPath string, files []string) *engine {
	e := &engine{}
	e.paths[0] = wasmPath
	copy(e.paths[1:], files)
	return e
}

func (e *engine) Translate(ctx context.Context, text string) (string, error) {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return "", adapter.ErrEngine
	}
	if e.wasm == nil {
		e.wasm = wasm.New(e.paths[0], e.paths[1], e.paths[2], e.paths[3], e.paths[4], e.paths[5])
	}
	w := e.wasm
	e.mu.Unlock()
	return w.Translate(ctx, text)
}

func (e *engine) Close() error {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return nil
	}
	e.closed = true
	w := e.wasm
	e.wasm = nil
	e.mu.Unlock()
	if w != nil {
		return w.Close()
	}
	return nil
}
