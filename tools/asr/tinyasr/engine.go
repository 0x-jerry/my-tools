package tinyasr

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

const (
	apiVersion = 10
	beamWidth  = 4
	errBufSize = 512
	maxString  = 2 << 20
)

// Engine owns one single-threaded tinyasr Wasm module.
type Engine struct {
	mu      sync.Mutex
	ctx     context.Context
	cancel  context.CancelFunc
	runtime wazero.Runtime
	module  api.Module
	mem     api.Memory
	scratch []byte

	model  uint32
	lid    uint32
	lang   string
	sess   *Session
	file   *File
	closed bool
}

// New instantiates tinyasr.wasm without touching the network or audio devices.
func New(wasmPath string) (*Engine, error) {
	wasm, err := os.ReadFile(wasmPath)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	start := time.Now()
	rt := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfigCompiler())
	cleanup := func() {
		_ = rt.Close(context.Background())
		cancel()
	}
	_, err = rt.NewHostModuleBuilder("env").
		NewFunctionBuilder().
		WithFunc(func() float64 { return time.Since(start).Seconds() }).
		Export("now").
		Instantiate(ctx)
	if err != nil {
		cleanup()
		return nil, err
	}
	compiled, err := rt.CompileModule(ctx, wasm)
	if err != nil {
		cleanup()
		return nil, fmt.Errorf("compile tinyasr.wasm: %w", err)
	}
	mod, err := rt.InstantiateModule(ctx, compiled, wazero.NewModuleConfig().WithName("tinyasr"))
	if err != nil {
		cleanup()
		return nil, fmt.Errorf("instantiate tinyasr.wasm: %w", err)
	}
	mem := mod.ExportedMemory("memory")
	if mem == nil {
		cleanup()
		return nil, errors.New("tinyasr.wasm: missing memory export")
	}
	e := &Engine{ctx: ctx, cancel: cancel, runtime: rt, module: mod, mem: mem}
	required := []string{
		"tinyasr_alloc", "tinyasr_dealloc", "tinyasr_version", "tinyasr_load", "tinyasr_free",
		"tinyasr_lang_count", "tinyasr_lang", "tinyasr_clock",
		"tinyasr_session_new", "tinyasr_session_push", "tinyasr_session_finish", "tinyasr_session_free",
		"tinyasr_file_new", "tinyasr_file_push", "tinyasr_file_finish", "tinyasr_file_next", "tinyasr_file_free",
		"tinylid_alloc", "tinylid_dealloc", "tinylid_load", "tinylid_free", "tinylid_set_vad", "tinylid_detect",
	}
	for _, name := range required {
		if mod.ExportedFunction(name) == nil {
			e.Close()
			return nil, fmt.Errorf("tinyasr.wasm: missing export %s", name)
		}
	}
	res, err := e.call("tinyasr_version")
	if err != nil {
		e.Close()
		return nil, err
	}
	if len(res) == 0 || uint32(res[0]) != apiVersion {
		e.Close()
		return nil, fmt.Errorf("tinyasr.wasm: unsupported API version %d", first(res))
	}
	return e, nil
}

func first(v []uint64) uint32 {
	if len(v) == 0 {
		return 0
	}
	return uint32(v[0])
}

func (e *Engine) call(name string, args ...uint64) ([]uint64, error) {
	fn := e.module.ExportedFunction(name)
	if fn == nil {
		return nil, fmt.Errorf("tinyasr: missing export %s", name)
	}
	res, err := fn.Call(e.ctx, args...)
	if err != nil {
		return nil, fmt.Errorf("tinyasr %s: %w", name, err)
	}
	return res, nil
}

func (e *Engine) alloc(size uint32) (uint32, error) {
	if size == 0 {
		size = 1
	}
	res, err := e.call("tinyasr_alloc", uint64(size))
	if err != nil {
		return 0, err
	}
	p := first(res)
	if p == 0 {
		return 0, errors.New("tinyasr: allocation failed")
	}
	return p, nil
}

func (e *Engine) dealloc(ptr, size uint32) {
	if ptr == 0 {
		return
	}
	if size == 0 {
		size = 1
	}
	_, _ = e.call("tinyasr_dealloc", uint64(ptr), uint64(size))
}

func (e *Engine) readCString(ptr uint32, limit int) (string, error) {
	if ptr == 0 {
		return "", nil
	}
	out := make([]byte, 0, 64)
	for len(out) < limit {
		remaining := uint32(limit - len(out))
		off := ptr + uint32(len(out))
		avail := e.mem.Size()
		if off >= avail {
			break
		}
		n := min(min(avail-off, remaining), 256)
		b, ok := e.mem.Read(off, n)
		if !ok {
			return "", errors.New("tinyasr: string out of memory bounds")
		}
		if i := strings.IndexByte(string(b), 0); i >= 0 {
			out = append(out, b[:i]...)
			return string(out), nil
		}
		out = append(out, b...)
	}
	return string(out), nil
}

func (e *Engine) allocBytes(data []byte) (uint32, error) {
	ptr, err := e.alloc(uint32(len(data)))
	if err != nil {
		return 0, err
	}
	if len(data) > 0 && !e.mem.Write(ptr, data) {
		e.dealloc(ptr, uint32(len(data)))
		return 0, errors.New("tinyasr: write out of memory bounds")
	}
	return ptr, nil
}

func (e *Engine) allocString(s string) (uint32, uint32, error) {
	data := append([]byte(s), 0)
	ptr, err := e.allocBytes(data)
	if err != nil {
		return 0, 0, err
	}
	return ptr, uint32(len(data)), nil
}

func (e *Engine) writeFile(path string, ptr uint32, size int64) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	buf := make([]byte, 64<<10)
	var off uint32
	for {
		n, rerr := f.Read(buf)
		if n > 0 {
			if !e.mem.Write(ptr+off, buf[:n]) {
				return errors.New("tinyasr: model write out of memory bounds")
			}
			off += uint32(n)
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return rerr
		}
	}
	if int64(off) != size {
		return fmt.Errorf("tinyasr: short read %d of %d", off, size)
	}
	return nil
}

func (e *Engine) freeSessionLocked() {
	if e.sess != nil && e.sess.ptr != 0 {
		ptr := e.sess.ptr
		e.sess.ptr = 0
		_, _ = e.call("tinyasr_session_free", uint64(ptr))
	}
	e.sess = nil
	if e.file != nil && e.file.ptr != 0 {
		ptr := e.file.ptr
		e.file.ptr = 0
		_, _ = e.call("tinyasr_file_free", uint64(ptr))
	}
	e.file = nil
}

func (e *Engine) freeModelLocked() {
	if e.model == 0 {
		return
	}
	ptr := e.model
	e.model = 0
	e.lang = ""
	_, _ = e.call("tinyasr_free", uint64(ptr))
}

// Load replaces the resident model and checks the requested language.
func (e *Engine) Load(modelPath, vadPath, lang string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return errors.New("tinyasr: engine closed")
	}
	e.freeSessionLocked()
	e.freeModelLocked()
	modelInfo, err := os.Stat(modelPath)
	if err != nil {
		return err
	}
	vadInfo, err := os.Stat(vadPath)
	if err != nil {
		return err
	}
	if modelInfo.Size() <= 0 || vadInfo.Size() <= 0 {
		return errors.New("tinyasr: empty model file")
	}
	if modelInfo.Size() > math.MaxUint32 || vadInfo.Size() > math.MaxUint32 {
		return errors.New("tinyasr: model file too large")
	}
	modelPtr, err := e.alloc(uint32(modelInfo.Size()))
	if err != nil {
		return err
	}
	defer e.dealloc(modelPtr, uint32(modelInfo.Size()))
	if err := e.writeFile(modelPath, modelPtr, modelInfo.Size()); err != nil {
		return err
	}
	vadPtr, err := e.alloc(uint32(vadInfo.Size()))
	if err != nil {
		return err
	}
	defer e.dealloc(vadPtr, uint32(vadInfo.Size()))
	if err := e.writeFile(vadPath, vadPtr, vadInfo.Size()); err != nil {
		return err
	}
	errPtr, err := e.alloc(errBufSize)
	if err != nil {
		return err
	}
	defer e.dealloc(errPtr, errBufSize)
	res, err := e.call("tinyasr_load",
		uint64(modelPtr), uint64(modelInfo.Size()),
		uint64(vadPtr), uint64(vadInfo.Size()),
		uint64(errPtr), uint64(errBufSize))
	if err != nil {
		return err
	}
	loaded := first(res)
	if loaded == 0 {
		msg, _ := e.readCString(errPtr, errBufSize)
		if msg == "" {
			msg = "model load failed"
		}
		return errors.New(msg)
	}
	e.model = loaded
	e.lang = strings.ToLower(lang)
	if err := e.checkLanguageLocked(lang); err != nil {
		e.freeModelLocked()
		return err
	}
	return nil
}

func (e *Engine) checkLanguageLocked(lang string) error {
	lang = strings.ToLower(lang)
	res, err := e.call("tinyasr_lang_count", uint64(e.model))
	if err != nil {
		return err
	}
	count := first(res)
	if count == 0 {
		return errors.New("tinyasr: model has no languages")
	}
	var available []string
	matched := false
	for i := range count {
		r, err := e.call("tinyasr_lang", uint64(e.model), uint64(i))
		if err != nil {
			return err
		}
		code, err := e.readCString(first(r), 64)
		if err != nil {
			return err
		}
		available = append(available, code)
		lower := strings.ToLower(code)
		if lower == lang || strings.HasPrefix(lower, lang+"-") {
			matched = true
		}
	}
	if !matched {
		return fmt.Errorf("tinyasr: language %q not in model (%s)", lang, strings.Join(available, ", "))
	}
	return nil
}

// Close releases Wasm resources. It is safe to call more than once.
func (e *Engine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil
	}
	e.closed = true
	e.freeSessionLocked()
	e.freeModelLocked()
	e.freeLIDLocked()
	var errs []error
	if e.module != nil {
		if err := e.module.Close(context.Background()); err != nil {
			errs = append(errs, err)
		}
		e.module = nil
	}
	if e.runtime != nil {
		if err := e.runtime.Close(context.Background()); err != nil {
			errs = append(errs, err)
		}
		e.runtime = nil
	}
	e.cancel()
	return errors.Join(errs...)
}
