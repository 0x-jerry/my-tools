package wasm

import (
	"context"
	"sync"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

type host struct {
	mu      sync.Mutex
	handles map[uintptr]string
	order   []uintptr
	buffers map[uintptr][2]uint32
	next    uintptr
	err     string
}

type orderEntry struct {
	handle uintptr
	text   string
}

func newHost() *host {
	return &host{
		handles: map[uintptr]string{},
		buffers: map[uintptr][2]uint32{},
	}
}

func (h *host) instantiate(ctx context.Context, rt wazero.Runtime) error {
	_, err := rt.NewHostModuleBuilder("./mili_web_bg.js").
		NewFunctionBuilder().WithFunc(func(_ context.Context, m api.Module, retptr uint32, externref uintptr) {
		h.mu.Lock()
		buf := h.buffers[externref]
		h.mu.Unlock()
		_ = m.Memory().WriteUint32Le(retptr, buf[0])
		_ = m.Memory().WriteUint32Le(retptr+4, buf[1])
	}).Export("__wbg___wbindgen_string_get_7ce8eee7fd327545").
		NewFunctionBuilder().WithFunc(func(_ context.Context, m api.Module, p, n uint32) {
		h.mu.Lock()
		h.err = readString(m.Memory(), p, n)
		h.mu.Unlock()
	}).Export("__wbg___wbindgen_throw_4c88d8bf264fd984").
		NewFunctionBuilder().WithFunc(func(_ context.Context, m api.Module, p, n uint32) uintptr {
		h.mu.Lock()
		h.err = readString(m.Memory(), p, n)
		h.mu.Unlock()
		return 0
	}).Export("__wbg_Error_208446807d0d1e30").
		NewFunctionBuilder().WithFunc(func(context.Context, api.Module) uintptr { return 0 }).
		Export("__wbg___wbindgen_memory_17a1178bc3328ea3").
		NewFunctionBuilder().WithFunc(func(context.Context, api.Module, uint32, uintptr, uintptr, uint32, uint32) {}).
		Export("__wbg_call_7c2a80e03efc391c").
		NewFunctionBuilder().WithFunc(func(context.Context, api.Module) {}).
		Export("__wbindgen_init_externref_table").
		NewFunctionBuilder().WithFunc(func(_ context.Context, m api.Module, p, n uint32) uintptr {
		s := readString(m.Memory(), p, n)
		h.mu.Lock()
		h.next++
		handle := h.next
		h.handles[handle] = s
		h.order = append(h.order, handle)
		h.mu.Unlock()
		return handle
	}).Export("__wbindgen_generic_0000000000000001").
		Instantiate(ctx)
	return err
}

func (h *host) beginOrder() {
	h.mu.Lock()
	h.order = h.order[:0]
	h.mu.Unlock()
}

func (h *host) takeOrder() []orderEntry {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]orderEntry, len(h.order))
	for i, handle := range h.order {
		out[i] = orderEntry{handle: handle, text: h.handles[handle]}
	}
	return out
}

func (h *host) bindBuffer(handle uintptr, ptr, n uint32) {
	h.mu.Lock()
	h.buffers[handle] = [2]uint32{ptr, n}
	h.mu.Unlock()
}

func readString(mem api.Memory, p, n uint32) string {
	b, ok := mem.Read(p, n)
	if !ok {
		return ""
	}
	return string(b)
}
