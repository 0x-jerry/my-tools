package update

import (
	"context"
	"errors"
	"sync"
	"time"

	"my-tools/internal/observer"
)

// State is the phase of the manual update flow.
type State int

const (
	StateIdle State = iota
	StateChecking
	StateAvailable
	StateDownloading
	StateReady
)

// Notice tells why a finished check left the flow idle.
type Notice int

const (
	NoticeNone Notice = iota
	NoticeUpToDate
)

// ErrorKind tells which step produced an error.
type ErrorKind int

const (
	ErrorNone ErrorKind = iota
	ErrorCheck
	ErrorInstall
)

// ErrUnavailable is returned when the running build cannot update itself.
var ErrUnavailable = errors.New("updates unavailable")

// Snapshot is the controller state shown by the UI.
type Snapshot struct {
	State            State
	Version          string
	Downloaded       int64
	Total            int64
	Notice           Notice
	Err              error
	ErrorKind        ErrorKind
	ErrorDetailsOpen bool
}

// Release is an update found by a check.
type Release interface {
	Version() string
	Install(ctx context.Context, progress func(downloaded, total int64)) error
}

// Backend checks for and installs updates.
type Backend interface {
	Check(ctx context.Context) (Release, error)
	Relaunch()
}

// Controller owns the update state shared by the about page and tray flyout.
type Controller struct {
	backend   Backend
	dispatch  func(func())
	interval  time.Duration
	afterFunc func(time.Duration, func()) func() bool

	mu               sync.Mutex
	state            State
	version          string
	downloaded       int64
	total            int64
	notice           Notice
	err              error
	errorKind        ErrorKind
	errorDetailsOpen bool
	release          Release
	manualCheck      bool
	progressPending  bool
	notifyPending    bool
	progressDown     int64
	progressTotal    int64
	watchers         observer.Set
	ctx              context.Context
	cancel           context.CancelFunc
	started          bool
	closed           bool
	timer            func() bool
	relaunching      bool
}

// New creates a controller. interval is the delay between background checks;
// dispatch sends state changes to the UI thread.
func New(backend Backend, dispatch func(func()), interval time.Duration) *Controller {
	if dispatch == nil {
		dispatch = func(fn func()) { fn() }
	}
	if interval <= 0 {
		interval = 24 * time.Hour
	}
	ctx, cancel := context.WithCancel(context.Background())
	c := &Controller{
		backend:  backend,
		dispatch: dispatch,
		interval: interval,
		ctx:      ctx,
		cancel:   cancel,
	}
	c.afterFunc = func(d time.Duration, fn func()) func() bool {
		t := time.AfterFunc(d, fn)
		return t.Stop
	}
	return c
}

// Start schedules background checks.
func (c *Controller) Start(ctx context.Context) {
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithCancel(ctx)
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		cancel()
		return
	}
	if c.cancel != nil {
		c.cancel()
	}
	c.ctx = ctx
	c.cancel = cancel
	c.started = true
	c.armLocked(c.interval)
	c.mu.Unlock()
}

// Close stops background checks and cancels an update in progress.
func (c *Controller) Close() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	c.stopTimerLocked()
	if c.cancel != nil {
		c.cancel()
	}
	c.mu.Unlock()
}

// Watch subscribes to state changes.
func (c *Controller) Watch(fn func()) (off func()) {
	return c.watchers.Add(fn)
}

// Snapshot returns the current state.
func (c *Controller) Snapshot() Snapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	return Snapshot{
		State:            c.state,
		Version:          c.version,
		Downloaded:       c.downloaded,
		Total:            c.total,
		Notice:           c.notice,
		Err:              c.err,
		ErrorKind:        c.errorKind,
		ErrorDetailsOpen: c.errorDetailsOpen,
	}
}
