package update

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"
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

type watcher struct {
	id uint64
	fn func()
}

// Controller owns the update state shared by the about page and tray flyout.
type Controller struct {
	backend    Backend
	dispatch   func(func())
	interval   time.Duration
	firstDelay time.Duration
	afterFunc  func(time.Duration, func()) func() bool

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
	watchers         []watcher
	nextWatcherID    uint64
	ctx              context.Context
	cancel           context.CancelFunc
	started          bool
	closed           bool
	timer            func() bool
	relaunching      bool
	backgroundActive bool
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
		backend:    backend,
		dispatch:   dispatch,
		interval:   interval,
		firstDelay: 10 * time.Second,
		ctx:        ctx,
		cancel:     cancel,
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
	c.armLocked(c.firstDelay)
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
	if fn == nil {
		return func() {}
	}
	c.mu.Lock()
	c.nextWatcherID++
	id := c.nextWatcherID
	c.watchers = append(c.watchers, watcher{id: id, fn: fn})
	c.mu.Unlock()
	return func() {
		c.mu.Lock()
		c.watchers = slices.DeleteFunc(c.watchers, func(w watcher) bool { return w.id == id })
		c.mu.Unlock()
	}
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

// StartCheck checks for updates as the user asked.
func (c *Controller) StartCheck() {
	c.startCheck(true)
}

func (c *Controller) startCheck(manual bool) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	if c.state == StateChecking {
		if manual && !c.manualCheck {
			c.manualCheck = true
		}
		if !manual {
			c.backgroundActive = true
		}
		c.mu.Unlock()
		return
	}
	if c.state != StateIdle {
		c.mu.Unlock()
		return
	}
	c.state = StateChecking
	c.manualCheck = manual
	c.backgroundActive = !manual
	c.notice = NoticeNone
	c.err = nil
	c.errorKind = ErrorNone
	c.errorDetailsOpen = false
	c.version = ""
	c.downloaded = 0
	c.total = 0
	c.release = nil
	ctx := c.ctx
	notify := c.scheduleNotifyLocked()
	c.mu.Unlock()
	if notify {
		c.dispatch(c.flushWatchers)
	}
	go func() {
		rel, err := c.backend.Check(ctx)
		c.dispatch(func() { c.finishCheck(rel, err) })
	}()
}

func (c *Controller) finishCheck(rel Release, err error) {
	c.mu.Lock()
	if c.closed || c.state != StateChecking {
		c.mu.Unlock()
		return
	}
	manual := c.manualCheck
	c.manualCheck = false
	c.backgroundActive = false
	switch {
	case err != nil:
		c.state = StateIdle
		c.err = err
		c.errorKind = ErrorCheck
		c.notice = NoticeNone
	case rel == nil:
		c.state = StateIdle
		c.notice = NoticeNone
		if manual {
			c.notice = NoticeUpToDate
		}
	default:
		c.state = StateAvailable
		c.version = rel.Version()
		c.release = rel
		c.notice = NoticeNone
	}
	notify := c.scheduleNotifyLocked()
	c.mu.Unlock()
	if notify {
		c.dispatch(c.flushWatchers)
	}
}

// StartDownload downloads and installs the available update.
func (c *Controller) StartDownload() {
	c.mu.Lock()
	if c.closed || c.state != StateAvailable || c.release == nil {
		c.mu.Unlock()
		return
	}
	c.state = StateDownloading
	c.downloaded = 0
	c.total = 0
	c.progressDown = 0
	c.progressTotal = 0
	c.progressPending = false
	c.notice = NoticeNone
	c.err = nil
	c.errorKind = ErrorNone
	c.errorDetailsOpen = false
	rel := c.release
	ctx := c.ctx
	notify := c.scheduleNotifyLocked()
	c.mu.Unlock()
	if notify {
		c.dispatch(c.flushWatchers)
	}
	go func() {
		err := rel.Install(ctx, func(downloaded, total int64) {
			c.reportProgress(downloaded, total)
		})
		c.dispatch(func() { c.finishDownload(err) })
	}()
}

func (c *Controller) reportProgress(downloaded, total int64) {
	if downloaded < 0 {
		downloaded = 0
	}
	if total < 0 {
		total = 0
	}
	c.mu.Lock()
	if c.closed || c.state != StateDownloading {
		c.mu.Unlock()
		return
	}
	c.progressDown = downloaded
	c.progressTotal = total
	if c.progressPending {
		c.mu.Unlock()
		return
	}
	c.progressPending = true
	c.mu.Unlock()
	c.dispatch(c.applyProgress)
}

func (c *Controller) applyProgress() {
	c.mu.Lock()
	c.progressPending = false
	if c.closed || c.state != StateDownloading {
		c.mu.Unlock()
		return
	}
	if c.progressDown == c.downloaded && c.progressTotal == c.total {
		c.mu.Unlock()
		return
	}
	c.downloaded = c.progressDown
	c.total = c.progressTotal
	notify := c.scheduleNotifyLocked()
	c.mu.Unlock()
	if notify {
		c.dispatch(c.flushWatchers)
	}
}

func (c *Controller) finishDownload(err error) {
	c.mu.Lock()
	if c.closed || c.state != StateDownloading {
		c.mu.Unlock()
		return
	}
	c.progressPending = false
	c.downloaded = 0
	c.total = 0
	if err != nil {
		c.state = StateAvailable
		c.err = err
		c.errorKind = ErrorInstall
	} else {
		c.state = StateReady
		c.err = nil
		c.errorKind = ErrorNone
		c.notice = NoticeNone
	}
	notify := c.scheduleNotifyLocked()
	c.mu.Unlock()
	if notify {
		c.dispatch(c.flushWatchers)
	}
}

// ShowErrorDetails opens the update error details dialog.
func (c *Controller) ShowErrorDetails() {
	c.setErrorDetailsOpen(true)
}

// CloseErrorDetails closes the update error details dialog.
func (c *Controller) CloseErrorDetails() {
	c.setErrorDetailsOpen(false)
}

// ErrorDetailsOpen reports whether the error details dialog is open.
func (c *Controller) ErrorDetailsOpen() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.errorDetailsOpen
}

func (c *Controller) setErrorDetailsOpen(open bool) {
	c.mu.Lock()
	if c.closed || c.errorDetailsOpen == open || (open && c.err == nil) {
		c.mu.Unlock()
		return
	}
	c.errorDetailsOpen = open
	notify := c.scheduleNotifyLocked()
	c.mu.Unlock()
	if notify {
		c.dispatch(c.flushWatchers)
	}
}

// Relaunch restarts the app into the installed update.
func (c *Controller) Relaunch() {
	c.mu.Lock()
	if c.closed || c.state != StateReady || c.relaunching {
		c.mu.Unlock()
		return
	}
	c.relaunching = true
	c.mu.Unlock()
	c.backend.Relaunch()
}

func (c *Controller) onTimer() {
	c.mu.Lock()
	c.timer = nil
	if c.closed || !c.started {
		c.mu.Unlock()
		return
	}
	c.armLocked(c.interval)
	run := c.state == StateIdle
	c.mu.Unlock()
	if run {
		c.startCheck(false)
	}
}

func (c *Controller) armLocked(delay time.Duration) {
	if c.closed || !c.started {
		return
	}
	c.stopTimerLocked()
	c.timer = c.afterFunc(delay, c.onTimer)
}

func (c *Controller) stopTimerLocked() {
	if c.timer != nil {
		c.timer()
		c.timer = nil
	}
}

func (c *Controller) watchersLocked() []func() {
	list := make([]func(), 0, len(c.watchers))
	for _, w := range c.watchers {
		list = append(list, w.fn)
	}
	return list
}

func (c *Controller) scheduleNotifyLocked() bool {
	if c.notifyPending {
		return false
	}
	c.notifyPending = true
	return true
}

func (c *Controller) flushWatchers() {
	c.mu.Lock()
	c.notifyPending = false
	list := c.watchersLocked()
	c.mu.Unlock()
	for _, fn := range list {
		fn()
	}
}
