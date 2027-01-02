package wasm

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

type symbolEntry struct {
	index  uint32
	handle uintptr
}

func (e *Engine) loadSymbols(data []byte) error {
	if err := e.reserve(data); err != nil {
		return err
	}
	out, err := e.call("synthesizer_from_reserved")
	if err != nil {
		return err
	}
	if len(out) > 2 && out[2] != 0 {
		return e.lastErr()
	}
	e.synth = uint32(out[0])
	e.host.beginOrder()
	indices, entries, err := e.symbolBatch()
	if err != nil {
		return err
	}
	if len(entries) != len(indices) {
		return fmt.Errorf("tts: symbol count mismatch %d != %d", len(entries), len(indices))
	}
	e.symbolNames = make([]string, len(entries))
	e.symbolPos = make(map[string]int, len(entries))
	for i, entry := range entries {
		e.symbolNames[i] = entry.text
		e.symbolPos[entry.text] = i
	}
	e.dropSymbolEntries(indices)
	return nil
}

func (e *Engine) symbolBatch() ([]uint32, []orderEntry, error) {
	out, err := e.call("synthesizer_symbols", uint64(e.synth))
	if err != nil {
		return nil, nil, err
	}
	if len(out) < 2 {
		return nil, nil, errors.New("tts: symbols missing")
	}
	ptr, n := uint32(out[0]), uint32(out[1])
	raw, ok := e.mem.Read(ptr, n*4)
	if !ok {
		return nil, nil, errors.New("tts: wasm memory read failed")
	}
	indices := make([]uint32, n)
	for i := range indices {
		indices[i] = binary.LittleEndian.Uint32(raw[i*4:])
	}
	_, _ = e.call("__wbindgen_free", uint64(ptr), uint64(n)*4, 4)
	return indices, e.host.takeOrder(), nil
}

func (e *Engine) dropSymbolEntries(indices []uint32) {
	if len(indices) == 0 {
		return
	}
	ptr, err := e.putU32(indices, 4)
	if err != nil {
		return
	}
	_, _ = e.call("__externref_drop_slice", uint64(ptr), uint64(len(indices)))
	_, _ = e.call("__wbindgen_free", uint64(ptr), uint64(len(indices))*4, 4)
}

func (e *Engine) Speak(symbols []string, tones []uint8, adapter int, speed, pitchShift float32, seed int) ([]float32, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil, errors.New("tts: wasm engine is closed")
	}
	if len(symbols) != len(tones) {
		return nil, errors.New("tts: symbol and tone count mismatch")
	}
	need := map[string]int{}
	maxNeed := 0
	for _, name := range symbols {
		if _, ok := e.symbolPos[name]; !ok {
			return nil, fmt.Errorf("tts: unknown symbol %q", name)
		}
		need[name]++
		if need[name] > maxNeed {
			maxNeed = need[name]
		}
	}
	pool := map[string][]symbolEntry{}
	var unused []uint32
	for range maxNeed {
		e.host.beginOrder()
		indices, entries, err := e.symbolBatch()
		if err != nil {
			return nil, err
		}
		if len(entries) != len(e.symbolNames) {
			return nil, fmt.Errorf("tts: symbol count mismatch %d != %d", len(entries), len(e.symbolNames))
		}
		for i, name := range e.symbolNames {
			if need[name] > 0 {
				pool[name] = append(pool[name], symbolEntry{index: indices[i], handle: entries[i].handle})
				need[name]--
			} else {
				unused = append(unused, indices[i])
			}
		}
	}
	e.dropSymbolEntries(unused)
	idx := make([]uint32, len(symbols))
	for i, name := range symbols {
		entries := pool[name]
		entry := entries[0]
		pool[name] = entries[1:]
		idx[i] = entry.index
		p, err := e.put([]byte(name), 1)
		if err != nil {
			return nil, err
		}
		e.host.bindBuffer(entry.handle, p, uint32(len(name)))
	}
	idPtr, err := e.putU32(idx, 4)
	if err != nil {
		return nil, err
	}
	tonePtr, err := e.put(tones, 1)
	if err != nil {
		return nil, err
	}
	e.host.err = ""
	out, err := e.call("mili_speak",
		uint64(e.mili),
		uint64(idPtr), uint64(len(idx)),
		uint64(tonePtr), uint64(len(tones)),
		uint64(adapter),
		uint64(math.Float32bits(speed)),
		uint64(math.Float32bits(pitchShift)),
		uint64(seed),
	)
	if err != nil {
		return nil, err
	}
	if len(out) > 2 && out[2] != 0 {
		return nil, e.lastErr()
	}
	if len(out) == 0 {
		return nil, errors.New("tts: speak returned no speech")
	}
	speech := uint32(out[0])
	defer func() { _, _ = e.call("__wbg_speech_free", uint64(speech), 0) }()
	audioOut, err := e.call("speech_audio", uint64(speech))
	if err != nil {
		return nil, err
	}
	if len(audioOut) < 2 {
		return nil, errors.New("tts: speech audio missing")
	}
	ptr, n := uint32(audioOut[0]), uint32(audioOut[1])
	raw, ok := e.mem.Read(ptr, n*4)
	if !ok {
		return nil, errors.New("tts: wasm memory read failed")
	}
	samples := make([]float32, n)
	for i := range samples {
		samples[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[i*4:]))
	}
	_, _ = e.call("__wbindgen_free", uint64(ptr), uint64(n)*4, 4)
	return samples, nil
}
