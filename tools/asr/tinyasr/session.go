package tinyasr

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Start creates one streaming session.
func (e *Engine) Start() (*Session, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed || e.model == 0 {
		return nil, errors.New("tinyasr: model is not loaded")
	}
	if e.sess != nil {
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
	clockRes, err := e.call("tinyasr_clock")
	if err != nil {
		return nil, err
	}
	res, err := e.call("tinyasr_session_new",
		uint64(e.model), uint64(langPtr), clockRes[0], uint64(beamWidth), 0,
		uint64(errPtr), uint64(errBufSize))
	if err != nil {
		return nil, err
	}
	ptr := first(res)
	if ptr == 0 {
		msg, _ := e.readCString(errPtr, errBufSize)
		if msg == "" {
			msg = "session creation failed"
		}
		return nil, errors.New(msg)
	}
	s := &Session{e: e, ptr: ptr}
	e.sess = s
	return s, nil
}

// Session is one utterance with tinyasr change events.
type Session struct {
	e   *Engine
	ptr uint32
	asm Assembler
}

func parseEvents(raw string) ([]Event, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var events []Event
	if err := json.Unmarshal([]byte(raw), &events); err != nil {
		return nil, fmt.Errorf("tinyasr: bad event JSON: %w", err)
	}
	return events, nil
}

func (s *Session) readEventsLocked(res []uint64) error {
	if len(res) == 0 || uint32(res[0]) == 0 {
		return nil
	}
	raw, err := s.e.readCString(uint32(res[0]), maxString)
	if err != nil {
		return err
	}
	events, err := parseEvents(raw)
	if err != nil {
		return err
	}
	s.asm.Apply(events)
	return nil
}

func (s *Session) push(n int, write func(ptr uint32) error) error {
	if n == 0 {
		return nil
	}
	s.e.mu.Lock()
	defer s.e.mu.Unlock()
	if s.e.closed || s.ptr == 0 {
		return errors.New("tinyasr: session closed")
	}
	samples := uint32(n)
	ptr, err := s.e.alloc(samples * 4)
	if err != nil {
		return err
	}
	defer s.e.dealloc(ptr, samples*4)
	if err := write(ptr); err != nil {
		return err
	}
	res, err := s.e.call("tinyasr_session_push", uint64(s.ptr), uint64(ptr), uint64(samples))
	if err != nil {
		return err
	}
	return s.readEventsLocked(res)
}

// Push feeds sixteen-kilohertz mono float samples to the session.
func (s *Session) Push(samples []float32) error {
	return s.push(len(samples), func(ptr uint32) error {
		return s.e.writeSamplesFloat32(ptr, samples)
	})
}

// PushPCM16 feeds sixteen-kilohertz mono signed 16-bit samples to the session.
func (s *Session) PushPCM16(samples []int16) error {
	return s.push(len(samples), func(ptr uint32) error {
		return s.e.writeSamplesPCM16(ptr, samples)
	})
}

// LiveText returns committed words plus the current partial hypothesis.
func (s *Session) LiveText() string {
	s.e.mu.Lock()
	defer s.e.mu.Unlock()
	if s.ptr == 0 {
		return ""
	}
	return s.asm.LiveText()
}

// Finish completes the session and returns the final text.
func (s *Session) Finish() (string, error) {
	s.e.mu.Lock()
	defer s.e.mu.Unlock()
	if s.e.closed || s.ptr == 0 {
		return "", errors.New("tinyasr: session closed")
	}
	res, err := s.e.call("tinyasr_session_finish", uint64(s.ptr))
	if err == nil {
		err = s.readEventsLocked(res)
	}
	ptr := s.ptr
	s.ptr = 0
	if s.e.sess == s {
		s.e.sess = nil
	}
	_, _ = s.e.call("tinyasr_session_free", uint64(ptr))
	if err != nil {
		return "", err
	}
	return s.asm.Text(), nil
}

// Close frees the session without returning a result.
func (s *Session) Close() error {
	s.e.mu.Lock()
	defer s.e.mu.Unlock()
	if s.ptr == 0 {
		return nil
	}
	ptr := s.ptr
	s.ptr = 0
	if s.e.sess == s {
		s.e.sess = nil
	}
	if !s.e.closed {
		_, _ = s.e.call("tinyasr_session_free", uint64(ptr))
	}
	return nil
}
