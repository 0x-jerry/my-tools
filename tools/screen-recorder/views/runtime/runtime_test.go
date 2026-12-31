package runtime

import (
	"errors"
	"image"
	"path/filepath"
	"testing"
	"time"

	"my-tools/tools/screen-recorder/controller"
	"my-tools/tools/screen-recorder/encoding"
	"my-tools/tools/screen-recorder/region"
)

func TestRuntimeRecordsAndStopDrainsFrames(t *testing.T) {
	ctrl, capture, factory, dir := newTestController(t)
	capture.stream = newStream([]Frame{frame(40, 20, 10*time.Second), frame(40, 20, 11*time.Second), frame(40, 20, 12*time.Second)}, false)
	if err := ctrl.Start(controller.Source{Kind: controller.SourceDisplay, DisplayID: 1}); err != nil {
		t.Fatal(err)
	}
	waitState(t, ctrl, func(st controller.State) bool { return st.Phase == controller.PhaseRecording })
	if err := ctrl.Stop(); err != nil {
		t.Fatal(err)
	}
	st := waitState(t, ctrl, func(st controller.State) bool { return st.Phase == controller.PhaseIdle && st.Output != "" })
	if st.ErrorKind != controller.ErrorNone {
		t.Fatalf("unexpected error %+v", st)
	}
	enc, _ := factory.snapshot()
	frames, finished, aborted := enc.snapshot()
	if finished == false || aborted || len(frames) != 3 {
		t.Fatalf("finished=%v aborted=%v frames=%v", finished, aborted, frames)
	}
	if frames[0].at != 0 || frames[1].at != time.Second || frames[2].at != 2*time.Second {
		t.Fatalf("timestamps = %+v", frames)
	}
	if enc.opts.Width != 40 || enc.opts.Height != 20 || enc.opts.FrameRate != 30 {
		t.Fatalf("opts = %+v", enc.opts)
	}
	if got := files(t, dir); len(got) != 1 || filepath.Ext(got[0]) != ".mp4" {
		t.Fatalf("output files = %v", got)
	}
}

func TestRuntimeRegionCropAndNoReframe(t *testing.T) {
	ctrl, capture, factory, _ := newTestController(t)
	if err := ctrl.OpenRegion(1); err != nil {
		t.Fatal(err)
	}
	sel := ctrl.Snapshot().Region.Selection
	capture.stream = newStream([]Frame{frame(2000, 1000, 0)}, true)
	if err := ctrl.Start(controller.Source{Kind: controller.SourceRegion}); err != nil {
		t.Fatal(err)
	}
	st := waitState(t, ctrl, func(st controller.State) bool { return st.Phase == controller.PhaseIdle && st.Output != "" })
	if st.ErrorKind != controller.ErrorNone {
		t.Fatalf("state = %+v", st)
	}
	enc, _ := factory.snapshot()
	want, ok := region.PixelCrop(sel.Display, sel.Rect, image.Rect(0, 0, 2000, 1000))
	if !ok {
		t.Fatal("expected crop")
	}
	frames, _, _ := enc.snapshot()
	if len(frames) != 1 || frames[0].crop != want {
		t.Fatalf("crop = %v want %v", frames, want)
	}
	ew, eh := encoding.EvenSize(want.Dx(), want.Dy())
	if enc.opts.Width != ew || enc.opts.Height != eh {
		t.Fatalf("encoder opts = %+v want %dx%d", enc.opts, ew, eh)
	}
}

func TestRuntimeNoFramesCancelsWithoutFiles(t *testing.T) {
	ctrl, capture, factory, dir := newTestController(t)
	capture.stream = newStream(nil, true)
	if err := ctrl.Start(controller.Source{Kind: controller.SourceDisplay, DisplayID: 1}); err != nil {
		t.Fatal(err)
	}
	st := waitState(t, ctrl, func(st controller.State) bool {
		return st.Phase == controller.PhaseIdle && st.ErrorKind == controller.ErrorNoFrames
	})
	if st.Output != "" || ctrl.Dirty() {
		t.Fatalf("state = %+v", st)
	}
	if _, created := factory.snapshot(); created != 0 {
		t.Fatalf("encoder created %d times", created)
	}
	if got := files(t, dir); len(got) != 0 {
		t.Fatalf("files = %v", got)
	}
}

func TestRuntimeStopDuringStartingCancels(t *testing.T) {
	ctrl, capture, factory, dir := newTestController(t)
	capture.stream = newStream(nil, false)
	if err := ctrl.Start(controller.Source{Kind: controller.SourceDisplay, DisplayID: 1}); err != nil {
		t.Fatal(err)
	}
	if err := ctrl.Stop(); err != nil {
		t.Fatal(err)
	}
	st := waitState(t, ctrl, func(st controller.State) bool { return st.Phase == controller.PhaseIdle })
	if st.Output != "" || st.ErrorKind != controller.ErrorNone {
		t.Fatalf("state = %+v", st)
	}
	if _, created := factory.snapshot(); created != 0 {
		t.Fatalf("encoder created %d times", created)
	}
	if got := files(t, dir); len(got) != 0 {
		t.Fatalf("files = %v", got)
	}
}

func TestRuntimeStopWhileEncoderOpeningRemovesPartial(t *testing.T) {
	ctrl, capture, factory, dir := newTestController(t)
	capture.stream = newStream([]Frame{frame(40, 20, 0)}, false)
	factory.blockNew = make(chan struct{})
	factory.started = make(chan struct{})
	if err := ctrl.Start(controller.Source{Kind: controller.SourceDisplay, DisplayID: 1}); err != nil {
		t.Fatal(err)
	}
	<-factory.started
	if err := ctrl.Stop(); err != nil {
		t.Fatal(err)
	}
	close(factory.blockNew)
	waitState(t, ctrl, func(st controller.State) bool { return st.Phase == controller.PhaseIdle })
	if got := files(t, dir); len(got) != 0 {
		t.Fatalf("partial files left: %v", got)
	}
	enc, _ := factory.snapshot()
	if enc == nil {
		t.Fatal("encoder was not created")
	}
	if _, finished, aborted := enc.snapshot(); finished || !aborted {
		t.Fatalf("finished=%v aborted=%v", finished, aborted)
	}
}

func TestRuntimeSourceChangeAndErrors(t *testing.T) {
	t.Run("capture start error", func(t *testing.T) {
		ctrl, capture, factory, dir := newTestController(t)
		capture.startErr = errors.New("capture failed")
		if err := ctrl.Start(controller.Source{Kind: controller.SourceDisplay, DisplayID: 1}); err != nil {
			t.Fatal(err)
		}
		st := waitState(t, ctrl, func(st controller.State) bool { return st.Phase == controller.PhaseFailed })
		if st.ErrorKind != controller.ErrorCapture {
			t.Fatalf("state = %+v", st)
		}
		if _, created := factory.snapshot(); created != 0 || len(files(t, dir)) != 0 {
			t.Fatalf("unexpected files/encoder")
		}
	})
	t.Run("encoder start error", func(t *testing.T) {
		ctrl, capture, factory, dir := newTestController(t)
		capture.stream = newStream([]Frame{frame(40, 20, 0)}, true)
		factory.err = errors.New("no encoder")
		if err := ctrl.Start(controller.Source{Kind: controller.SourceDisplay, DisplayID: 1}); err != nil {
			t.Fatal(err)
		}
		st := waitState(t, ctrl, func(st controller.State) bool { return st.Phase == controller.PhaseFailed })
		if st.ErrorKind != controller.ErrorEncoder {
			t.Fatalf("state = %+v", st)
		}
		if got := files(t, dir); len(got) != 0 {
			t.Fatalf("files = %v", got)
		}
	})
	t.Run("write error cleanup", func(t *testing.T) {
		ctrl, capture, factory, dir := newTestController(t)
		capture.stream = newStream([]Frame{frame(40, 20, 0)}, false)
		if err := ctrl.Start(controller.Source{Kind: controller.SourceDisplay, DisplayID: 1}); err != nil {
			t.Fatal(err)
		}
		waitState(t, ctrl, func(st controller.State) bool { return st.Phase == controller.PhaseRecording })
		enc, _ := factory.snapshot()
		enc.mu.Lock()
		enc.writeErr = errors.New("disk full")
		enc.mu.Unlock()
		capture.stream.frames <- frame(40, 20, time.Second)
		st := waitState(t, ctrl, func(st controller.State) bool { return st.Phase == controller.PhaseFailed })
		if st.ErrorKind != controller.ErrorEncode || len(files(t, dir)) != 0 {
			t.Fatalf("state = %+v files=%v", st, files(t, dir))
		}
	})
	t.Run("size change finalizes with failure", func(t *testing.T) {
		ctrl, capture, factory, dir := newTestController(t)
		capture.stream = newStream([]Frame{frame(40, 20, 0), frame(41, 20, time.Second)}, true)
		if err := ctrl.Start(controller.Source{Kind: controller.SourceDisplay, DisplayID: 1}); err != nil {
			t.Fatal(err)
		}
		st := waitState(t, ctrl, func(st controller.State) bool { return st.Phase == controller.PhaseFailed })
		if st.ErrorKind != controller.ErrorSource || st.Output == "" {
			t.Fatalf("state = %+v", st)
		}
		enc, _ := factory.snapshot()
		frames, finished, _ := enc.snapshot()
		if len(frames) != 1 || !finished {
			t.Fatalf("frames=%v finished=%v", len(frames), finished)
		}
		if len(files(t, dir)) != 1 {
			t.Fatalf("files = %v", files(t, dir))
		}
	})
}
