package runtime

import (
	"context"
	"os"
	"runtime"
	"sync"
	"time"

	"my-tools/tools/screen-recorder/controller"
	"my-tools/tools/screen-recorder/encoding"
	"my-tools/tools/screen-recorder/region"
)

type session struct {
	ctrl       *controller.Controller
	req        controller.Request
	capture    Capture
	newEncoder encoding.Factory
	outDir     func() (string, error)
	now        func() time.Time

	stopCh   chan struct{}
	stopOnce sync.Once
	done     chan struct{}
	stream   Stream
	stopErr  error
	streamSt sync.Once
}

type sessionResult struct {
	output string
	kind   controller.ErrorKind
	detail string
}

func newSession(ctrl *controller.Controller, req controller.Request, capture Capture, factory encoding.Factory, outDir func() (string, error), now func() time.Time) *session {
	return &session{
		ctrl:       ctrl,
		req:        req,
		capture:    capture,
		newEncoder: factory,
		outDir:     outDir,
		now:        now,
		stopCh:     make(chan struct{}),
		done:       make(chan struct{}),
	}
}

func (s *session) stop() {
	s.stopOnce.Do(func() { close(s.stopCh) })
}

func (s *session) stopped() bool {
	select {
	case <-s.stopCh:
		return true
	default:
		return false
	}
}

func (s *session) stopStream() {
	if s.stream == nil {
		return
	}
	s.streamSt.Do(func() { s.stopErr = s.stream.Stop() })
}

func (s *session) run() {
	defer close(s.done)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	res := s.execute()
	s.ctrl.Finish(s.req.Gen, res.output, res.kind, res.detail)
}

func (s *session) execute() sessionResult {
	if s.stopped() || !s.ctrl.Starting(s.req.Gen) {
		return sessionResult{}
	}
	stream, err := s.capture.Start(context.Background(), s.req.Source, s.req.Settings)
	if err != nil {
		if s.stopped() {
			return sessionResult{}
		}
		return sessionResult{kind: controller.ErrorCapture, detail: err.Error()}
	}
	s.stream = stream
	if s.stopped() || !s.ctrl.Starting(s.req.Gen) {
		s.stopStream()
		s.drain()
		return sessionResult{}
	}
	first, ok, canceled := s.firstFrame()
	if canceled {
		return sessionResult{}
	}
	if !ok {
		err := stream.Err()
		s.stopStream()
		s.drain()
		if s.stopped() {
			return sessionResult{}
		}
		if err != nil {
			return sessionResult{kind: controller.ErrorCapture, detail: err.Error()}
		}
		return sessionResult{kind: controller.ErrorNoFrames, detail: "capture ended before the first frame"}
	}
	if s.stopped() || !s.ctrl.Starting(s.req.Gen) {
		s.stopStream()
		s.drain()
		return sessionResult{}
	}
	w, h := first.Image.Rect.Dx(), first.Image.Rect.Dy()
	crop := first.Image.Rect
	if s.req.Source.Kind == controller.SourceRegion {
		crop, ok = region.PixelCrop(s.req.Display, s.req.Region, first.Image.Rect)
		if !ok {
			s.stopStream()
			s.drain()
			return sessionResult{kind: controller.ErrorSource, detail: "capture region is outside the first frame"}
		}
	}
	outW, outH := encoding.EvenSize(crop.Dx(), crop.Dy())
	opts := encoding.Options{
		Width:     outW,
		Height:    outH,
		FrameRate: s.req.Settings.FrameRate,
		Bitrate:   encoding.DefaultBitrate(outW, outH, s.req.Settings.FrameRate),
	}
	dir, err := s.outDir()
	if err != nil {
		s.stopStream()
		s.drain()
		return sessionResult{kind: controller.ErrorOutput, detail: err.Error()}
	}
	final, part, err := reserveOutput(dir, s.now())
	if err != nil {
		s.stopStream()
		s.drain()
		return sessionResult{kind: controller.ErrorOutput, detail: err.Error()}
	}
	enc, err := s.newEncoder(part, opts)
	if err != nil {
		_ = os.Remove(part)
		s.stopStream()
		s.drain()
		return sessionResult{kind: controller.ErrorEncoder, detail: err.Error()}
	}
	if err := enc.WriteFrame(first.Image, crop, 0); err != nil {
		_ = enc.Abort()
		_ = os.Remove(part)
		s.stopStream()
		s.drain()
		return sessionResult{kind: controller.ErrorEncode, detail: err.Error()}
	}
	if s.stopped() || !s.ctrl.MarkRecording(s.req.Gen, final) {
		_ = enc.Abort()
		_ = os.Remove(part)
		s.stopStream()
		s.drain()
		return sessionResult{}
	}
	baseTime := first.Time
	kind, detail := controller.ErrorNone, ""
	frames := stream.Frames()
	stopDrain := false
loop:
	for {
		select {
		case f, ok := <-frames:
			if !ok {
				if err := stream.Err(); err != nil && !s.stopped() {
					kind, detail = controller.ErrorSource, err.Error()
				}
				break loop
			}
			if f.Image == nil || f.Image.Rect.Dx() != w || f.Image.Rect.Dy() != h {
				kind, detail = controller.ErrorSource, "capture size changed"
				s.stopStream()
				stopDrain = true
				break loop
			}
			at := max(time.Duration(f.Time-baseTime), 0)
			if err := enc.WriteFrame(f.Image, crop, at); err != nil {
				_ = enc.Abort()
				_ = os.Remove(part)
				s.stopStream()
				s.drain()
				return sessionResult{kind: controller.ErrorEncode, detail: err.Error()}
			}
		case <-s.stopCh:
			s.stopStream()
			stopDrain = true
			break loop
		}
	}
	if stopDrain {
		for f := range frames {
			if f.Image == nil || f.Image.Rect.Dx() != w || f.Image.Rect.Dy() != h {
				if kind == controller.ErrorNone {
					kind, detail = controller.ErrorSource, "capture size changed"
				}
				continue
			}
			at := max(time.Duration(f.Time-baseTime), 0)
			if err := enc.WriteFrame(f.Image, crop, at); err != nil {
				_ = enc.Abort()
				_ = os.Remove(part)
				for range frames {
				}
				return sessionResult{kind: controller.ErrorEncode, detail: err.Error()}
			}
		}
	}
	if err := enc.Finish(); err != nil {
		_ = enc.Abort()
		_ = os.Remove(part)
		return sessionResult{kind: controller.ErrorEncode, detail: err.Error()}
	}
	if err := os.Rename(part, final); err != nil {
		_ = os.Remove(part)
		return sessionResult{kind: controller.ErrorOutput, detail: err.Error()}
	}
	return sessionResult{output: final, kind: kind, detail: detail}
}

func (s *session) firstFrame() (Frame, bool, bool) {
	for {
		select {
		case f, ok := <-s.stream.Frames():
			if !ok {
				return Frame{}, false, false
			}
			if f.Image == nil {
				continue
			}
			return f, true, false
		case <-s.stopCh:
			s.stopStream()
			s.drain()
			return Frame{}, false, true
		}
	}
}

func (s *session) drain() {
	if s.stream == nil {
		return
	}
	for range s.stream.Frames() {
	}
}
