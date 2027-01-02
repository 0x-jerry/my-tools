package wasm

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime/debug"
	"sync"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

type Sentence struct {
	Symbols      []string `json:"symbols"`
	Tones        []uint8  `json:"tones"`
	Language     string   `json:"language"`
	DefaultSpeed float32  `json:"default_speed"`
}

type Engine struct {
	mu          sync.Mutex
	rt          wazero.Runtime
	mod         api.Module
	mem         api.Memory
	host        *host
	mili        uint32
	synth       uint32
	symbolNames []string
	symbolPos   map[string]int
	stringBufs  map[string][2]uint32
	closed      bool
}

func New(wasmPath string) (*Engine, error) {
	wasmBytes, err := os.ReadFile(wasmPath)
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	rt := wazero.NewRuntime(ctx)
	h := newHost()
	if err := h.instantiate(ctx, rt); err != nil {
		_ = rt.Close(ctx)
		return nil, err
	}
	cm, err := rt.CompileModule(ctx, wasmBytes)
	if err != nil {
		_ = rt.Close(ctx)
		return nil, err
	}
	mod, err := rt.InstantiateModule(ctx, cm, wazero.NewModuleConfig().WithName("mili").WithStartFunctions())
	if err != nil {
		_ = rt.Close(ctx)
		return nil, err
	}
	e := &Engine{rt: rt, mod: mod, mem: mod.Memory(), host: h}
	if err := e.callVoid("__wbindgen_start"); err != nil {
		_ = e.Close()
		return nil, err
	}
	out, err := e.call("mili_new")
	if err != nil {
		_ = e.Close()
		return nil, err
	}
	e.mili = uint32(out[0])
	return e, nil
}

func (e *Engine) Close() error {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return nil
	}
	if e.synth != 0 {
		_, _ = e.call("__wbg_synthesizer_free", uint64(e.synth), 0)
		e.synth = 0
	}
	if e.mili != 0 {
		_, _ = e.call("__wbg_mili_free", uint64(e.mili), 0)
		e.mili = 0
	}
	e.closed = true
	rt := e.rt
	e.mu.Unlock()
	if rt != nil {
		_ = rt.Close(context.Background())
	}
	debug.FreeOSMemory()
	return nil
}

func (e *Engine) call(name string, args ...uint64) ([]uint64, error) {
	if e.closed {
		return nil, errors.New("tts: wasm engine is closed")
	}
	f := e.mod.ExportedFunction(name)
	if f == nil {
		return nil, fmt.Errorf("tts: missing wasm export %s", name)
	}
	out, err := f.Call(context.Background(), args...)
	if err != nil {
		return nil, fmt.Errorf("tts: %s: %w", name, err)
	}
	return out, nil
}

func (e *Engine) callVoid(name string, args ...uint64) error {
	_, err := e.call(name, args...)
	return err
}

func (e *Engine) put(data []byte, align uint32) (uint32, error) {
	out, err := e.call("__wbindgen_malloc", uint64(len(data)), uint64(align))
	if err != nil {
		return 0, err
	}
	p := uint32(out[0])
	if len(data) > 0 && !e.mem.Write(p, data) {
		return 0, errors.New("tts: wasm memory write failed")
	}
	return p, nil
}

func (e *Engine) putU32(values []uint32, align uint32) (uint32, error) {
	data := make([]byte, len(values)*4)
	for i, v := range values {
		binary.LittleEndian.PutUint32(data[i*4:], v)
	}
	return e.put(data, align)
}

func (e *Engine) lastErr() error {
	if e.host.err != "" {
		return errors.New(e.host.err)
	}
	return errors.New("tts: wasm operation failed")
}

func (e *Engine) LoadYomi(path string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	e.host.err = ""
	p, err := e.put(data, 1)
	if err != nil {
		return err
	}
	out, err := e.call("mili_load_yomi", uint64(e.mili), uint64(p), uint64(len(data)))
	if err != nil {
		return err
	}
	if len(out) > 1 && out[1] != 0 {
		return e.lastErr()
	}
	return nil
}

func (e *Engine) Read(text string) ([]Sentence, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.host.err = ""
	data := []byte(text)
	p, err := e.put(data, 1)
	if err != nil {
		return nil, err
	}
	out, err := e.call("mili_read", uint64(e.mili), uint64(p), uint64(len(data)))
	if err != nil {
		return nil, err
	}
	if len(out) > 3 && out[3] != 0 {
		return nil, e.lastErr()
	}
	raw, ok := e.mem.Read(uint32(out[0]), uint32(out[1]))
	if !ok {
		return nil, errors.New("tts: wasm memory read failed")
	}
	copied := append([]byte(nil), raw...)
	_, _ = e.call("__wbindgen_free", out[0], out[1], 1)
	var sentences []Sentence
	if err := json.Unmarshal(copied, &sentences); err != nil {
		return nil, fmt.Errorf("tts: invalid read result: %w", err)
	}
	return sentences, nil
}

func (e *Engine) reserve(data []byte) error {
	e.host.err = ""
	out, err := e.call("reserve", uint64(len(data)))
	if err != nil {
		return err
	}
	if len(out) > 2 && out[2] != 0 {
		return e.lastErr()
	}
	if len(out) == 0 {
		return errors.New("tts: reserve returned no pointer")
	}
	p := uint32(out[0])
	if len(data) > 0 && !e.mem.Write(p, data) {
		return errors.New("tts: wasm memory write failed")
	}
	return nil
}

func (e *Engine) LoadTrunk(path string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := e.loadSymbols(data); err != nil {
		return err
	}
	if err := e.reserve(data); err != nil {
		return err
	}
	out, err := e.call("mili_load_trunk", uint64(e.mili))
	if err != nil {
		return err
	}
	if len(out) > 1 && out[1] != 0 {
		return e.lastErr()
	}
	return nil
}

func (e *Engine) LoadAdapter(path string) (int, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	if err := e.reserve(data); err != nil {
		return 0, err
	}
	out, err := e.call("mili_load_adapter", uint64(e.mili))
	if err != nil {
		return 0, err
	}
	if len(out) > 2 && out[2] != 0 {
		return 0, e.lastErr()
	}
	if len(out) == 0 {
		return 0, errors.New("tts: adapter handle missing")
	}
	return int(uint32(out[0])), nil
}
