package controller

import (
	"context"
	"errors"
	"sync"
	"time"

	"my-tools/internal/observer"
	"my-tools/internal/tool"
	"my-tools/tools/screen-recorder/region"
)

type Phase string

const (
	PhaseIdle       Phase = "idle"
	PhaseStarting   Phase = "starting"
	PhaseRecording  Phase = "recording"
	PhaseFinalizing Phase = "finalizing"
	PhaseFailed     Phase = "failed"
)

func (p Phase) Active() bool {
	return p == PhaseStarting || p == PhaseRecording || p == PhaseFinalizing
}

type ErrorKind string

const (
	ErrorNone        ErrorKind = ""
	ErrorCapture     ErrorKind = "capture"
	ErrorEncoder     ErrorKind = "encoder"
	ErrorOutput      ErrorKind = "output"
	ErrorEncode      ErrorKind = "encode"
	ErrorSource      ErrorKind = "source"
	ErrorNoFrames    ErrorKind = "no-frames"
	ErrorUnsupported ErrorKind = "unsupported"
)

type SourceKind string

const (
	SourceDisplay SourceKind = "display"
	SourceWindow  SourceKind = "window"
	SourceRegion  SourceKind = "region"
)

type Source struct {
	Kind      SourceKind
	DisplayID int64
	WindowID  uint64
}

type Window struct {
	ID     uint64
	Title  string
	App    string
	Bounds region.Rect
}

type RegionState struct {
	Open      bool
	Selection region.Selection
	Layout    region.Layout
}

type State struct {
	Settings     Settings
	Phase        Phase
	Output       string
	OutputDir    string
	ErrorKind    ErrorKind
	ErrorDetail  string
	StartedAt    time.Time
	Displays     []region.Display
	Windows      []Window
	Region       RegionState
	ActiveSource Source
}

type CommandKind int

const (
	CommandStart CommandKind = iota + 1
	CommandStop
	CommandRefresh
)

type Request struct {
	Gen      uint64
	Source   Source
	Display  region.Display
	Region   region.Rect
	Settings Settings
}

type Command struct {
	Kind    CommandKind
	Request Request
}

var (
	ErrNotReady      = errors.New("screen-recorder: recorder is not available")
	ErrBusy          = errors.New("screen-recorder: already recording")
	ErrRegionClosed  = errors.New("screen-recorder: region is not open")
	ErrRegionLocked  = errors.New("screen-recorder: region is locked while recording")
	ErrNoDisplay     = errors.New("screen-recorder: no such display")
	ErrSourceMissing = errors.New("screen-recorder: source is not available")
	ErrNothingToStop = errors.New("screen-recorder: not recording")
)

// Controller owns the tool's settings, session state and editable region.
type Controller struct {
	settings  tool.Settings
	ctx       context.Context
	mu        sync.Mutex
	applied   Settings
	state     State
	gen       uint64
	attached  bool
	closed    bool
	commands  chan Command
	observers observer.Set
	unwatch   func()
}

func New(ctx context.Context, settings tool.Settings) (*Controller, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	c := &Controller{
		settings: settings,
		ctx:      ctx,
		applied:  Defaults(),
		commands: make(chan Command, 8),
	}
	c.state.Settings = c.applied
	c.state.Phase = PhaseIdle
	if settings != nil {
		c.applied = c.readSettings()
		c.state.Settings = c.applied
		c.unwatch = settings.Watch(c.settingsChanged)
	}
	return c, nil
}

func (c *Controller) Watch(fn func()) func() {
	return c.observers.Add(fn)
}

func (c *Controller) notify() {
	c.observers.NotifyAsync()
}

func (c *Controller) Snapshot() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	st := c.state
	st.Displays = append([]region.Display(nil), st.Displays...)
	st.Windows = append([]Window(nil), st.Windows...)
	return st
}

func (c *Controller) Settings() Settings {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.applied
}

func (c *Controller) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	unwatch := c.unwatch
	c.unwatch = nil
	c.mu.Unlock()
	if unwatch != nil {
		unwatch()
	}
	c.observers.Clear()
	return nil
}

func (c *Controller) Ready() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.attached && !c.closed
}

func (c *Controller) Dirty() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state.Phase.Active()
}

func (c *Controller) AttachRuntime() (<-chan Command, func()) {
	c.mu.Lock()
	c.attached = true
	c.mu.Unlock()
	var once sync.Once
	return c.commands, func() {
		once.Do(func() {
			c.mu.Lock()
			c.attached = false
			c.mu.Unlock()
		})
	}
}

func (c *Controller) SetSources(displays []region.Display, windows []Window) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.state.Displays = append([]region.Display(nil), displays...)
	c.state.Windows = append([]Window(nil), windows...)
	if c.state.Region.Open && !c.state.Phase.Active() {
		if d, ok := c.displayLocked(c.state.Region.Selection.Display.ID); ok {
			c.state.Region.Selection.Display = d
			c.state.Region.Selection.Rect = region.Move(d, c.state.Region.Selection.Rect, 0, 0)
			c.state.Region.Layout = region.LayoutFor(d, c.state.Region.Selection.Rect)
		}
	}
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) displayLocked(id int64) (region.Display, bool) {
	if len(c.state.Displays) == 0 {
		return region.Display{}, false
	}
	if id == 0 {
		return c.state.Displays[0], true
	}
	for _, d := range c.state.Displays {
		if d.ID == id {
			return d, true
		}
	}
	return region.Display{}, false
}

func (c *Controller) RefreshSources() {
	c.mu.Lock()
	attached := c.attached && !c.closed
	c.mu.Unlock()
	if attached {
		c.send(Command{Kind: CommandRefresh})
	}
}

func (c *Controller) send(cmd Command) {
	select {
	case c.commands <- cmd:
	default:
	}
}

func (c *Controller) Start(src Source) error {
	c.mu.Lock()
	if c.closed || !c.attached {
		c.mu.Unlock()
		return ErrNotReady
	}
	if c.state.Phase.Active() {
		c.mu.Unlock()
		return ErrBusy
	}
	var display region.Display
	switch src.Kind {
	case SourceDisplay:
		d, ok := c.displayLocked(src.DisplayID)
		if !ok {
			c.mu.Unlock()
			return ErrSourceMissing
		}
		display = d
		src.DisplayID = d.ID
	case SourceWindow:
		found := false
		for _, w := range c.state.Windows {
			if w.ID == src.WindowID {
				found = true
				break
			}
		}
		if !found {
			c.mu.Unlock()
			return ErrSourceMissing
		}
	case SourceRegion:
		if !c.state.Region.Open {
			c.mu.Unlock()
			return ErrRegionClosed
		}
		display = c.state.Region.Selection.Display
		src.DisplayID = display.ID
	default:
		c.mu.Unlock()
		return ErrSourceMissing
	}
	c.gen++
	req := Request{Gen: c.gen, Source: src, Settings: c.applied}
	if src.Kind == SourceRegion {
		req.Display = display
		req.Region = c.state.Region.Selection.Rect
	}
	c.state.Phase = PhaseStarting
	c.state.ActiveSource = src
	c.state.Output = ""
	c.state.StartedAt = time.Time{}
	c.state.ErrorKind = ErrorNone
	c.state.ErrorDetail = ""
	c.send(Command{Kind: CommandStart, Request: req})
	c.mu.Unlock()
	c.notify()
	return nil
}

func (c *Controller) Stop() error {
	c.mu.Lock()
	if c.closed || !c.attached {
		c.mu.Unlock()
		return ErrNotReady
	}
	switch c.state.Phase {
	case PhaseStarting, PhaseRecording:
		c.state.Phase = PhaseFinalizing
		c.send(Command{Kind: CommandStop})
	case PhaseFinalizing:
		c.mu.Unlock()
		return nil
	default:
		c.mu.Unlock()
		return ErrNothingToStop
	}
	c.mu.Unlock()
	c.notify()
	return nil
}

// SetOutputDir records the folder offered by the open-folder action before a file exists.
func (c *Controller) SetOutputDir(dir string) {
	c.mu.Lock()
	if c.closed || c.state.OutputDir == dir {
		c.mu.Unlock()
		return
	}
	c.state.OutputDir = dir
	c.mu.Unlock()
	c.notify()
}
