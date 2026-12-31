package wasm

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

const (
	apiVersion = 3
	errBufSize = 512
	maxResult  = 16 << 20
)

type Engine struct {
	wasmPath string
	packs    [5]string

	mu      sync.Mutex
	closed  bool
	runtime wazero.Runtime
	module  api.Module
	mem     api.Memory
	tr      uint32
}

// New records the model files and does not read or compile them.
func New(wasmPath, core, srcLang, srcIn, tgtLang, tgtOut string) *Engine {
	return &Engine{wasmPath: wasmPath, packs: [5]string{core, srcLang, srcIn, tgtLang, tgtOut}}
}

func (e *Engine) Translate(ctx context.Context, text string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return "", errors.New("tinytranslate: engine is closed")
	}
	if e.tr == 0 {
		if err := e.load(); err != nil {
			e.release()
			return "", err
		}
	}
	result, err := e.callTranslate(text)
	if err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return result, nil
}

func (e *Engine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil
	}
	e.closed = true
	e.release()
	return nil
}

func (e *Engine) release() {
	if e.runtime != nil {
		_ = e.runtime.Close(context.Background())
	}
	e.runtime = nil
	e.mem = nil
	e.tr = 0
}

func (e *Engine) load() error {
	wasmBytes, err := os.ReadFile(e.wasmPath)
	if err != nil {
		return err
	}
	rt := wazero.NewRuntimeWithConfig(context.Background(), wazero.NewRuntimeConfigCompiler())
	cleanup := func(cause error) error {
		_ = rt.Close(context.Background())
		return cause
	}
	compiled, err := rt.CompileModule(context.Background(), wasmBytes)
	if err != nil {
		return cleanup(fmt.Errorf("compile tinytranslate: %w", err))
	}
	mod, err := rt.InstantiateModule(context.Background(), compiled, wazero.NewModuleConfig().WithName("tinytranslate"))
	if err != nil {
		return cleanup(fmt.Errorf("instantiate tinytranslate: %w", err))
	}
	mem := mod.ExportedMemory("memory")
	if mem == nil {
		return cleanup(errors.New("tinytranslate: missing memory"))
	}
	e.runtime, e.module, e.mem = rt, mod, mem
	version, err := e.call0("tinytranslate_version")
	if err != nil {
		return err
	}
	if uint32(version) != apiVersion {
		return fmt.Errorf("tinytranslate: wasm format %d, want %d", version, apiVersion)
	}
	errPtr, err := e.alloc(errBufSize)
	if err != nil {
		return err
	}
	defer e.free(errPtr, errBufSize)
	corePtr, coreLen, err := e.putFile(e.packs[0])
	if err != nil {
		return err
	}
	defer e.free(corePtr, coreLen)
	core, err := e.call4("tinytranslate_core_load", corePtr, coreLen, errPtr, errBufSize)
	if err != nil {
		return err
	}
	if core == 0 {
		return e.cError(errPtr, "load core")
	}
	tr, err := e.loadTranslator(core, errPtr)
	if err != nil {
		_, _ = e.call1("tinytranslate_core_free", core)
		return err
	}
	_, _ = e.call1("tinytranslate_core_free", core)
	e.tr = tr
	return nil
}

func (e *Engine) loadTranslator(core, errPtr uint32) (uint32, error) {
	langs := []uint32{}
	for _, path := range e.packs[1:] {
		ptr, size, err := e.putFile(path)
		if err != nil {
			for i := 0; i+1 < len(langs); i += 2 {
				e.free(langs[i], langs[i+1])
			}
			return 0, err
		}
		langs = append(langs, ptr, size)
	}
	defer func() {
		for i := 0; i+1 < len(langs); i += 2 {
			e.free(langs[i], langs[i+1])
		}
	}()
	args := []uint32{core, langs[0], langs[1], langs[2], langs[3], langs[4], langs[5], langs[6], langs[7], errPtr, errBufSize}
	tr, err := e.call("tinytranslate_load", args)
	if err != nil {
		return 0, err
	}
	if tr == 0 {
		return 0, e.cError(errPtr, "load model")
	}
	return tr, nil
}

func (e *Engine) callTranslate(text string) (string, error) {
	raw := []byte(text)
	textPtr, err := e.alloc(uint32(len(raw)))
	if err != nil {
		return "", err
	}
	if len(raw) > 0 {
		if !e.mem.Write(textPtr, raw) {
			e.free(textPtr, uint32(len(raw)))
			return "", errors.New("tinytranslate: write text")
		}
	}
	defer e.free(textPtr, uint32(len(raw)))
	outLenPtr, err := e.alloc(4)
	if err != nil {
		return "", err
	}
	defer e.free(outLenPtr, 4)
	if !e.mem.WriteUint32Le(outLenPtr, 0) {
		return "", errors.New("tinytranslate: clear output length")
	}
	ptr, err := e.call("tinytranslate_translate", []uint32{e.tr, textPtr, uint32(len(raw)), 0, 0, 0, outLenPtr})
	if err != nil {
		return "", err
	}
	if ptr == 0 {
		return "", errors.New("tinytranslate: translation failed")
	}
	defer e.callNoResult("tinytranslate_string_free", ptr)
	outLen, ok := e.mem.ReadUint32Le(outLenPtr)
	if !ok {
		return "", errors.New("tinytranslate: read output length")
	}
	if outLen > maxResult {
		return "", errors.New("tinytranslate: result is too large")
	}
	out, ok := e.mem.Read(ptr, outLen)
	if !ok {
		return "", errors.New("tinytranslate: read result")
	}
	return string(out), nil
}

func (e *Engine) putFile(path string) (uint32, uint32, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, 0, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return 0, 0, err
	}
	if info.Size() <= 0 || info.Size() > int64(^uint32(0)) {
		return 0, 0, errors.New("tinytranslate: invalid model file size")
	}
	size := uint32(info.Size())
	ptr, err := e.alloc(size)
	if err != nil {
		return 0, 0, err
	}
	buf := make([]byte, 128<<10)
	var off uint32
	for {
		n, rerr := file.Read(buf)
		if n > 0 {
			if !e.mem.Write(ptr+off, buf[:n]) {
				e.free(ptr, size)
				return 0, 0, errors.New("tinytranslate: write model")
			}
			off += uint32(n)
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			e.free(ptr, size)
			return 0, 0, rerr
		}
	}
	if off != size {
		e.free(ptr, size)
		return 0, 0, io.ErrUnexpectedEOF
	}
	return ptr, size, nil
}

func (e *Engine) alloc(n uint32) (uint32, error) {
	if n == 0 {
		n = 1
	}
	ptr, err := e.call("tinytranslate_alloc", []uint32{n})
	if err != nil {
		return 0, err
	}
	if ptr == 0 {
		return 0, errors.New("tinytranslate: out of memory")
	}
	return ptr, nil
}

func (e *Engine) free(ptr, n uint32) {
	e.callNoResult("tinytranslate_dealloc", ptr, n)
}

func (e *Engine) cError(errPtr uint32, action string) error {
	data, ok := e.mem.Read(errPtr, errBufSize)
	if !ok {
		return fmt.Errorf("tinytranslate: %s failed", action)
	}
	for i, b := range data {
		if b == 0 {
			data = data[:i]
			break
		}
	}
	if len(data) == 0 {
		return fmt.Errorf("tinytranslate: %s failed", action)
	}
	return fmt.Errorf("tinytranslate: %s: %s", action, string(data))
}

func (e *Engine) call0(name string) (uint32, error) {
	return e.call(name, nil)
}

func (e *Engine) call1(name string, a uint32) (uint32, error) { return e.call(name, []uint32{a}) }
func (e *Engine) call4(name string, a, b, c, d uint32) (uint32, error) {
	return e.call(name, []uint32{a, b, c, d})
}
func (e *Engine) call(name string, args []uint32) (uint32, error) {
	fn := e.moduleFunc(name)
	if fn == nil {
		return 0, fmt.Errorf("tinytranslate: missing export %s", name)
	}
	raw := make([]uint64, len(args))
	for i, arg := range args {
		raw[i] = api.EncodeU32(arg)
	}
	values, err := fn.Call(context.Background(), raw...)
	if err != nil {
		return 0, err
	}
	if len(values) != 1 {
		return 0, fmt.Errorf("tinytranslate: %s returned no value", name)
	}
	return uint32(values[0]), nil
}

func (e *Engine) callNoResult(name string, args ...uint32) {
	fn := e.moduleFunc(name)
	if fn == nil {
		return
	}
	raw := make([]uint64, len(args))
	for i, arg := range args {
		raw[i] = api.EncodeU32(arg)
	}
	_, _ = fn.Call(context.Background(), raw...)
}

func (e *Engine) moduleFunc(name string) api.Function {
	if e.runtime == nil {
		return nil
	}
	if e.module == nil {
		return nil
	}
	return e.module.ExportedFunction(name)
}
