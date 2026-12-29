package tinyasr

import (
	"encoding/json"
	"errors"
	"fmt"
)

// File transcribes a complete recording with the full-context sliding window.
type File struct {
	e   *Engine
	ptr uint32
	asm Assembler
}

// StartFile creates a full-context transcription over pushed audio.
func (e *Engine) StartFile() (*File, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed || e.model == 0 {
		return nil, errors.New("tinyasr: model is not loaded")
	}
	if e.sess != nil || e.file != nil {
		return nil, errors.New("tinyasr: session already active")
	}
	langPtr, langLen, err := e.allocString(e.lang)
	if err != nil {
		return nil, err
	}
	defer e.dealloc(langPtr, langLen)
	errPtr, err := e.alloc(errBufSize)
	if err != nil {
		return nil, err
	}
	defer e.dealloc(errPtr, errBufSize)
	res, err := e.call("tinyasr_file_new", uint64(e.model), uint64(langPtr), uint64(beamWidth), uint64(errPtr), uint64(errBufSize))
	if err != nil {
		return nil, err
	}
	ptr := first(res)
	if ptr == 0 {
		msg, _ := e.readCString(errPtr, errBufSize)
		if msg == "" {
			msg = "file transcription creation failed"
		}
		return nil, errors.New(msg)
	}
	f := &File{e: e, ptr: ptr}
	e.file = f
	return f, nil
}

func (f *File) drainLocked() error {
	for {
		res, err := f.e.call("tinyasr_file_next", uint64(f.ptr))
		if err != nil {
			return err
		}
		if len(res) == 0 || uint32(res[0]) == 0 {
			return nil
		}
		raw, err := f.e.readCString(uint32(res[0]), maxString)
		if err != nil {
			return err
		}
		var words []Word
		if err := json.Unmarshal([]byte(raw), &words); err != nil {
			return fmt.Errorf("tinyasr: bad file JSON: %w", err)
		}
		f.asm.Apply([]Event{{Type: "commit", Words: words}})
	}
}

func (f *File) push(n int, write func(ptr uint32) error) error {
	if n == 0 {
		return nil
	}
	f.e.mu.Lock()
	defer f.e.mu.Unlock()
	if f.e.closed || f.ptr == 0 {
		return errors.New("tinyasr: file transcription closed")
	}
	samples := uint32(n)
	ptr, err := f.e.alloc(samples * 4)
	if err != nil {
		return err
	}
	defer f.e.dealloc(ptr, samples*4)
	if err := write(ptr); err != nil {
		return err
	}
	if _, err := f.e.call("tinyasr_file_push", uint64(f.ptr), uint64(ptr), uint64(samples)); err != nil {
		return err
	}
	return f.drainLocked()
}

// Push feeds more audio and consumes any completed pieces.
func (f *File) Push(samples []float32) error {
	return f.push(len(samples), func(ptr uint32) error {
		return f.e.writeSamplesFloat32(ptr, samples)
	})
}

// PushPCM16 feeds signed 16-bit audio and consumes any completed pieces.
func (f *File) PushPCM16(samples []int16) error {
	return f.push(len(samples), func(ptr uint32) error {
		return f.e.writeSamplesPCM16(ptr, samples)
	})
}

// Finish flushes the final audio and returns the full transcript.
func (f *File) Finish() (string, error) {
	f.e.mu.Lock()
	defer f.e.mu.Unlock()
	if f.e.closed || f.ptr == 0 {
		return "", errors.New("tinyasr: file transcription closed")
	}
	if _, err := f.e.call("tinyasr_file_finish", uint64(f.ptr)); err != nil {
		return "", err
	}
	err := f.drainLocked()
	ptr := f.ptr
	f.ptr = 0
	if f.e.file == f {
		f.e.file = nil
	}
	_, _ = f.e.call("tinyasr_file_free", uint64(ptr))
	if err != nil {
		return "", err
	}
	return f.asm.Text(), nil
}

// Close releases the file transcription without a result.
func (f *File) Close() error {
	f.e.mu.Lock()
	defer f.e.mu.Unlock()
	if f.ptr == 0 {
		return nil
	}
	ptr := f.ptr
	f.ptr = 0
	if f.e.file == f {
		f.e.file = nil
	}
	if !f.e.closed {
		_, _ = f.e.call("tinyasr_file_free", uint64(ptr))
	}
	return nil
}
