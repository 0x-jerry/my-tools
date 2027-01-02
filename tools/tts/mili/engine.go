package mili

import (
	"context"
	"errors"
	"fmt"

	"my-tools/tools/tts/mili/wasm"
)

const (
	SampleRate      = 24000
	MaxDurationSecs = 300
	MaxSamples      = SampleRate * MaxDurationSecs
)

var (
	ErrAudioTooLong = errors.New("tts: synthesized audio is too long")
	ErrNoSpeech     = errors.New("tts: text produced no speech")
)

type Engine struct {
	low      *wasm.Engine
	catalog  Catalog
	adapters map[string]int
}

func NewEngine(paths Paths, catalog Catalog) (*Engine, error) {
	low, err := wasm.New(paths.Wasm)
	if err != nil {
		return nil, err
	}
	e := &Engine{low: low, catalog: catalog, adapters: make(map[string]int, len(catalog.Voices))}
	if err := low.LoadYomi(paths.Yomi); err != nil {
		_ = low.Close()
		return nil, fmt.Errorf("tts: load yomi: %w", err)
	}
	if err := low.LoadTrunk(paths.Trunk); err != nil {
		_ = low.Close()
		return nil, fmt.Errorf("tts: load trunk: %w", err)
	}
	for _, v := range catalog.Voices {
		path, ok := paths.Adapters[v.ID]
		if !ok {
			_ = low.Close()
			return nil, fmt.Errorf("tts: missing adapter path for %q", v.ID)
		}
		handle, err := low.LoadAdapter(path)
		if err != nil {
			_ = low.Close()
			return nil, fmt.Errorf("tts: load adapter %s: %w", v.ID, err)
		}
		e.adapters[v.ID] = handle
	}
	return e, nil
}

func (e *Engine) Close() error {
	if e == nil || e.low == nil {
		return nil
	}
	return e.low.Close()
}

func (e *Engine) Synthesize(ctx context.Context, text, voice string, speed float64) ([]float32, int, error) {
	v, ok := e.catalog.Voice(voice)
	if !ok {
		return nil, 0, fmt.Errorf("tts: unknown voice %q", voice)
	}
	adapter, ok := e.adapters[v.ID]
	if !ok {
		return nil, 0, fmt.Errorf("tts: adapter not loaded for %q", voice)
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
	}
	sentences, err := e.low.Read(text)
	if err != nil {
		return nil, 0, err
	}
	if len(sentences) == 0 {
		return nil, 0, ErrNoSpeech
	}
	var out []float32
	for _, s := range sentences {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, 0, err
			}
		}
		if len(s.Symbols) != len(s.Tones) {
			return nil, 0, errors.New("tts: symbol and tone count mismatch")
		}
		defaultSpeed := float64(s.DefaultSpeed)
		if defaultSpeed == 0 {
			defaultSpeed = 1
		}
		effective := float32(min(max(speed*defaultSpeed, 0.25), 4.0))
		chunk, err := e.low.Speak(s.Symbols, s.Tones, adapter, effective, 0, 0)
		if err != nil {
			return nil, 0, err
		}
		if len(out)+len(chunk) > MaxSamples {
			return nil, 0, ErrAudioTooLong
		}
		out = append(out, chunk...)
	}
	if len(out) == 0 {
		return nil, 0, ErrNoSpeech
	}
	return out, SampleRate, nil
}
