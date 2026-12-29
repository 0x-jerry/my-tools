package tinyasr

import (
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
)

const maxLIDSamples = 30 * 16000

func (e *Engine) lidAlloc(size uint32) (uint32, error) {
	if size == 0 {
		size = 1
	}
	res, err := e.call("tinylid_alloc", uint64(size))
	if err != nil {
		return 0, err
	}
	p := first(res)
	if p == 0 {
		return 0, errors.New("tinylid: allocation failed")
	}
	return p, nil
}

func (e *Engine) lidDealloc(ptr, size uint32) {
	if ptr == 0 {
		return
	}
	if size == 0 {
		size = 1
	}
	_, _ = e.call("tinylid_dealloc", uint64(ptr), uint64(size))
}

func (e *Engine) freeLIDLocked() {
	if e.lid == 0 {
		return
	}
	ptr := e.lid
	e.lid = 0
	_, _ = e.call("tinylid_free", uint64(ptr))
}

// LoadLanguageID loads the spoken language identification model and its VAD.
func (e *Engine) LoadLanguageID(lidPath, vadPath string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return errors.New("tinyasr: engine closed")
	}
	e.freeLIDLocked()
	lidInfo, err := os.Stat(lidPath)
	if err != nil {
		return err
	}
	vadInfo, err := os.Stat(vadPath)
	if err != nil {
		return err
	}
	if lidInfo.Size() <= 0 || vadInfo.Size() <= 0 {
		return errors.New("tinyasr: empty language id or VAD file")
	}
	if lidInfo.Size() > math.MaxUint32 || vadInfo.Size() > math.MaxUint32 {
		return errors.New("tinyasr: language id file too large")
	}
	lidPtr, err := e.lidAlloc(uint32(lidInfo.Size()))
	if err != nil {
		return err
	}
	defer e.lidDealloc(lidPtr, uint32(lidInfo.Size()))
	if err := e.writeFile(lidPath, lidPtr, lidInfo.Size()); err != nil {
		return err
	}
	vadPtr, err := e.lidAlloc(uint32(vadInfo.Size()))
	if err != nil {
		return err
	}
	defer e.lidDealloc(vadPtr, uint32(vadInfo.Size()))
	if err := e.writeFile(vadPath, vadPtr, vadInfo.Size()); err != nil {
		return err
	}
	res, err := e.call("tinylid_load", uint64(lidPtr), uint64(lidInfo.Size()))
	if err != nil {
		return err
	}
	loaded := first(res)
	if loaded == 0 {
		return errors.New("tinylid: language identification model load failed")
	}
	res, err = e.call("tinylid_set_vad", uint64(loaded), uint64(vadPtr), uint64(vadInfo.Size()))
	if err != nil || int32(first(res)) != 0 {
		_, _ = e.call("tinylid_free", uint64(loaded))
		if err != nil {
			return err
		}
		return errors.New("tinylid: failed to set VAD")
	}
	e.lid = loaded
	return nil
}

func (e *Engine) UnloadLanguageID() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return
	}
	e.freeLIDLocked()
}

func (e *Engine) detectLanguage(n int, candidates []string, write func(ptr uint32) error) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return "", errors.New("tinyasr: engine closed")
	}
	if e.lid == 0 {
		return "", errors.New("tinylid: language identification model is not loaded")
	}
	if len(candidates) == 0 {
		return "", errors.New("tinylid: no candidate languages")
	}
	n = min(n, maxLIDSamples)
	if n == 0 {
		return "", nil
	}
	samples := uint32(n)
	audioPtr, err := e.lidAlloc(samples * 4)
	if err != nil {
		return "", err
	}
	defer e.lidDealloc(audioPtr, samples*4)
	if err := write(audioPtr); err != nil {
		return "", err
	}
	cand := append([]byte(strings.Join(candidates, ",")), 0)
	candPtr, err := e.lidAlloc(uint32(len(cand)))
	if err != nil {
		return "", err
	}
	defer e.lidDealloc(candPtr, uint32(len(cand)))
	if !e.mem.Write(candPtr, cand) {
		return "", errors.New("tinylid: candidate write out of memory bounds")
	}
	const outLen = 64
	outPtr, err := e.lidAlloc(outLen)
	if err != nil {
		return "", err
	}
	defer e.lidDealloc(outPtr, outLen)
	res, err := e.call("tinylid_detect", uint64(e.lid), uint64(audioPtr), uint64(samples),
		uint64(candPtr), uint64(outPtr), outLen, 0)
	if err != nil {
		return "", err
	}
	rc := int32(first(res))
	if rc < 0 {
		return "", fmt.Errorf("tinylid: detect failed (%d)", rc)
	}
	if rc == 0 {
		return "", nil
	}
	lang, err := e.readCString(outPtr, outLen)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(lang), nil
}

// DetectLanguage picks the most likely code among candidates; an empty string means no speech.
func (e *Engine) DetectLanguage(samples []float32, candidates []string) (string, error) {
	n := min(len(samples), maxLIDSamples)
	return e.detectLanguage(n, candidates, func(ptr uint32) error {
		return e.writeSamplesFloat32(ptr, samples[:n])
	})
}

// DetectLanguagePCM16 picks the most likely code from signed 16-bit audio.
func (e *Engine) DetectLanguagePCM16(samples []int16, candidates []string) (string, error) {
	n := min(len(samples), maxLIDSamples)
	return e.detectLanguage(n, candidates, func(ptr uint32) error {
		return e.writeSamplesPCM16(ptr, samples[:n])
	})
}
