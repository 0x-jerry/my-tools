package runtime

import (
	"errors"
	"testing"
	"time"

	"my-tools/tools/input-visualizer/controller"
	"my-tools/tools/input-visualizer/input"
	"my-tools/tools/input-visualizer/presentation"
	"my-tools/tools/input-visualizer/views/overlay"
)

type fakeCapture struct {
	platform *fakePlatform
	mask     input.Mask
	deliver  func(input.Event)
	stopped  bool
}

func (c *fakeCapture) Stop() {
	if c.stopped {
		return
	}
	c.stopped = true
	c.platform.log = append(c.platform.log, "capture.stop")
}

type fakeSurface struct {
	platform     *fakePlatform
	opts         overlay.Options
	renders      []presentation.Snapshot
	colorUpdates []string
	cleared      int
	closed       int
}

func (s *fakeSurface) Render(snap presentation.Snapshot, now time.Time) {
	s.renders = append(s.renders, snap)
}
func (s *fakeSurface) SetHighlightColor(color string) {
	s.colorUpdates = append(s.colorUpdates, color)
}
func (s *fakeSurface) Clear() {
	s.cleared++
	s.platform.log = append(s.platform.log, "surface.clear")
}
func (s *fakeSurface) Close() {
	s.closed++
	s.platform.log = append(s.platform.log, "surface.close")
}

type fakeTimer struct {
	at       time.Time
	fn       func()
	canceled bool
}

type fakePlatform struct {
	supported  bool
	now        time.Time
	timers     []*fakeTimer
	captures   []*fakeCapture
	surfaces   []*fakeSurface
	failNext   error
	displayCB  func()
	foreground int64
	point      int64
	log        []string
}

func newFakePlatform() *fakePlatform {
	return &fakePlatform{
		supported:  true,
		now:        time.Unix(1000, 0),
		foreground: 11,
		point:      22,
	}
}

func (p *fakePlatform) Supported() bool { return p.supported }
func (p *fakePlatform) Post(fn func())  { fn() }
func (p *fakePlatform) Now() time.Time  { return p.now }
func (p *fakePlatform) After(d time.Duration, fn func()) func() {
	t := &fakeTimer{at: p.now.Add(d), fn: fn}
	p.timers = append(p.timers, t)
	return func() { t.canceled = true }
}
func (p *fakePlatform) StartCapture(mask input.Mask, post func(func()), deliver func(input.Event)) (input.Session, error) {
	if p.failNext != nil {
		err := p.failNext
		p.failNext = nil
		return nil, err
	}
	c := &fakeCapture{platform: p, mask: mask, deliver: deliver}
	p.captures = append(p.captures, c)
	p.log = append(p.log, "capture.start")
	return c, nil
}
func (p *fakePlatform) ForegroundDisplayID() int64    { return p.foreground }
func (p *fakePlatform) PointDisplayID(x, y int) int64 { return p.point }
func (p *fakePlatform) NewSurface(opts overlay.Options) Surface {
	s := &fakeSurface{platform: p, opts: opts}
	p.surfaces = append(p.surfaces, s)
	return s
}
func (p *fakePlatform) OnDisplaysChanged(fn func()) func() {
	p.displayCB = fn
	return func() { p.displayCB = nil }
}

func (p *fakePlatform) advance(d time.Duration) {
	p.now = p.now.Add(d)
	for range 10000 {
		found := -1
		for i, t := range p.timers {
			if t.canceled || t.at.After(p.now) {
				continue
			}
			if found < 0 || t.at.Before(p.timers[found].at) {
				found = i
			}
		}
		if found < 0 {
			return
		}
		t := p.timers[found]
		p.timers = append(p.timers[:found], p.timers[found+1:]...)
		t.fn()
	}
}

func (p *fakePlatform) liveTimers() int {
	n := 0
	for _, t := range p.timers {
		if !t.canceled {
			n++
		}
	}
	return n
}

func newRuntime(t *testing.T, supported bool) (*Runtime, *controller.Controller, *fakePlatform, func()) {
	t.Helper()
	ctrl := controller.New(nil)
	p := newFakePlatform()
	p.supported = supported
	stop := ActivateWith(ctrl, p)
	return nil, ctrl, p, func() {
		stop()
		_ = ctrl.Close()
	}
}

func key(kind input.Kind, text string) input.Event {
	return input.Event{
		At:   time.Unix(1000, 0),
		Kind: kind,
		Key:  input.Key{ID: input.KeyID{Scan: 1}, Label: input.KeyLabel{Text: text}},
	}
}

func TestDefaultOffAndUnsupported(t *testing.T) {
	_, ctrl, p, cleanup := newRuntime(t, true)
	defer cleanup()
	if st, _ := ctrl.Status(); st != controller.StatusOff {
		t.Fatalf("status = %q", st)
	}
	if len(p.captures) != 0 || len(p.surfaces) != 0 {
		t.Fatal("default off started capture or windows")
	}

	_, ctrl2, p2, cleanup2 := newRuntime(t, false)
	defer cleanup2()
	if st, _ := ctrl2.Status(); st != controller.StatusUnsupported {
		t.Fatalf("unsupported status = %q", st)
	}
	if len(p2.captures) != 0 || len(p2.surfaces) != 0 {
		t.Fatal("unsupported started capture or windows")
	}
}

func TestEnableRendersIdleMouseImmediately(t *testing.T) {
	_, ctrl, p, cleanup := newRuntime(t, true)
	defer cleanup()
	if err := ctrl.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	if len(p.surfaces) != 1 || len(p.surfaces[0].renders) != 1 {
		t.Fatalf("initial renders = %+v", p.surfaces)
	}
	if !p.surfaces[0].renders[0].Empty() {
		t.Fatalf("initial snapshot = %+v", p.surfaces[0].renders[0])
	}
}

func TestEnableRestartAndNoContent(t *testing.T) {
	_, ctrl, p, cleanup := newRuntime(t, true)
	defer cleanup()
	if err := ctrl.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	if st, _ := ctrl.Status(); st != controller.StatusRunning {
		t.Fatalf("status = %q", st)
	}
	if len(p.captures) != 1 || p.captures[0].mask != input.MaskKeyboard|input.MaskMouse {
		t.Fatalf("captures = %+v", p.captures)
	}
	if len(p.surfaces) != 1 || !p.surfaces[0].opts.ShowKeyboard || !p.surfaces[0].opts.ShowMouse || p.surfaces[0].opts.Position != controller.PositionBottom {
		t.Fatalf("surfaces = %+v", p.surfaces)
	}
	first := p.captures[0]
	firstSurface := p.surfaces[0]
	if err := ctrl.SetShowKeyboard(false); err != nil {
		t.Fatal(err)
	}
	if !first.stopped || firstSurface.closed == 0 {
		t.Fatal("old session was not stopped")
	}
	if len(p.captures) != 2 || p.captures[1].mask != input.MaskMouse {
		t.Fatalf("mask after hiding keyboard = %+v", p.captures)
	}
	if err := ctrl.SetPosition(controller.PositionTopRight); err != nil {
		t.Fatal(err)
	}
	if len(p.captures) != 3 || p.captures[2].mask != input.MaskMouse || p.surfaces[2].opts.Position != controller.PositionTopRight {
		t.Fatalf("position change did not restart: captures=%+v surfaces=%+v", p.captures, p.surfaces)
	}
	if err := ctrl.SetShowMouse(false); err != nil {
		t.Fatal(err)
	}
	if st, _ := ctrl.Status(); st != controller.StatusNoContent {
		t.Fatalf("status = %q", st)
	}
	if len(p.captures) != 3 || p.surfaces[2].closed == 0 {
		t.Fatal("no-content should stop capture and close windows")
	}
	if err := ctrl.SetEnabled(false); err != nil {
		t.Fatal(err)
	}
	if st, _ := ctrl.Status(); st != controller.StatusOff {
		t.Fatalf("status = %q", st)
	}
}

func TestColorChangeUpdatesColorLive(t *testing.T) {
	_, ctrl, p, cleanup := newRuntime(t, true)
	defer cleanup()
	if err := ctrl.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	surface := p.surfaces[0]
	if surface.opts.HighlightColor != controller.DefaultHighlightColor {
		t.Fatalf("default color in options = %+v", surface.opts)
	}
	if err := ctrl.SetHighlightColor("#ef4444"); err != nil {
		t.Fatal(err)
	}
	if err := ctrl.SetHighlightColor("#3b82f6"); err != nil {
		t.Fatal(err)
	}
	if len(p.captures) != 1 || len(p.surfaces) != 1 {
		t.Fatalf("color change restarted session: captures=%d surfaces=%d", len(p.captures), len(p.surfaces))
	}
	if len(surface.colorUpdates) != 2 || surface.colorUpdates[0] != "#ef4444" || surface.colorUpdates[1] != "#3b82f6" {
		t.Fatalf("color updates = %v", surface.colorUpdates)
	}
}

func TestFailureAndRetry(t *testing.T) {
	_, ctrl, p, cleanup := newRuntime(t, true)
	defer cleanup()
	p.failNext = errors.New("hook failed")
	if err := ctrl.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	st, msg := ctrl.Status()
	if st != controller.StatusFailed || msg != "hook failed" {
		t.Fatalf("status = %q %q", st, msg)
	}
	if len(p.surfaces) != 1 || p.surfaces[0].closed == 0 {
		t.Fatal("failed start did not close its surface")
	}
	ctrl.Retry()
	if st, _ := ctrl.Status(); st != controller.StatusRunning {
		t.Fatalf("retry status = %q", st)
	}
	if len(p.captures) != 1 {
		t.Fatalf("captures after retry = %d", len(p.captures))
	}
}

func TestStaleEventsIgnoredAndTimersStop(t *testing.T) {
	_, ctrl, p, cleanup := newRuntime(t, true)
	defer cleanup()
	if err := ctrl.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	cap1 := p.captures[0]
	cap1.deliver(key(input.KeyDown, "A"))
	if len(p.surfaces[0].renders) == 0 {
		t.Fatal("event was not rendered")
	}
	if err := ctrl.SetShowMouse(false); err != nil {
		t.Fatal(err)
	}
	cap2 := p.captures[1]
	before := len(p.surfaces[1].renders)
	cap1.deliver(key(input.KeyDown, "OLD"))
	if len(p.surfaces[1].renders) != before {
		t.Fatal("stale capture delivered into new session")
	}
	cap2.deliver(key(input.KeyDown, "B"))
	if len(p.surfaces[1].renders) != before+1 {
		t.Fatal("new capture event was not rendered")
	}
	cap2.deliver(key(input.KeyUp, "B"))
	if p.liveTimers() == 0 {
		t.Fatal("expected expiry timer after release")
	}
	p.advance(2 * time.Second)
	if p.liveTimers() != 0 {
		t.Fatalf("timers remain after expiry: %d", p.liveTimers())
	}
}

func TestStopOrderAndIdempotence(t *testing.T) {
	ctrl := controller.New(nil)
	p := newFakePlatform()
	stop := ActivateWith(ctrl, p)
	if err := ctrl.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	cap := p.captures[0]
	surface := p.surfaces[0]
	cap.deliver(key(input.KeyDown, "A"))
	p.log = nil
	stop()
	stop()
	if len(p.log) != 3 || p.log[0] != "capture.stop" || p.log[1] != "surface.clear" || p.log[2] != "surface.close" {
		t.Fatalf("stop order = %v", p.log)
	}
	if cap.deliver == nil || surface.closed != 1 {
		t.Fatal("stop closed surface wrong number of times")
	}
	renders := len(surface.renders)
	cap.deliver(key(input.KeyDown, "B"))
	if len(surface.renders) != renders {
		t.Fatal("event rendered after stop")
	}
	_ = ctrl.Close()
}

func TestDisplayChangeClearsMouseOnly(t *testing.T) {
	_, ctrl, p, cleanup := newRuntime(t, true)
	defer cleanup()
	if err := ctrl.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	cap := p.captures[0]
	cap.deliver(key(input.KeyDown, "A"))
	cap.deliver(input.Event{
		At: p.now, Kind: input.MouseDown, Button: input.ButtonLeft,
		Point: input.Point{X: 10, Y: 10},
	})
	snap := p.surfaces[0].renders[len(p.surfaces[0].renders)-1]
	if len(snap.Effects) != 1 || len(snap.Keyboard.Current) != 1 {
		t.Fatalf("before display change = %+v", snap)
	}
	p.displayCB()
	snap = p.surfaces[0].renders[len(p.surfaces[0].renders)-1]
	if len(snap.Effects) != 0 || len(snap.Keyboard.Current) != 1 {
		t.Fatalf("after display change = %+v", snap)
	}
	if len(p.captures) != 1 {
		t.Fatal("display change restarted capture")
	}
}
