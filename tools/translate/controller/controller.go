package controller

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/tools/translate/adapter"
)

const MaxInputRunes = 10000

var (
	ErrEmpty    = errors.New("translate: empty input")
	ErrTooLong  = errors.New("translate: input is too long")
	ErrBusy     = adapter.ErrBusy
	ErrNoEngine = errors.New("translate: no engine available")
)

type State struct {
	Settings    Settings
	Specs       []adapter.Spec
	Languages   []adapter.Language
	Plan        adapter.Plan
	Installing  bool
	Progress    adapter.Progress
	Translating bool
	Result      string
	IssueKind   string
	Issue       string
}

type Controller struct {
	ctx      context.Context
	settings *appsettings.Controller
	registry *adapter.Registry
	dataDir  string
	post     func(func())

	mu              sync.Mutex
	applied         Settings
	adapter         adapter.Adapter
	engine          adapter.Engine
	engineFrom      string
	engineTo        string
	idle            *idleState
	state           State
	floating        FloatingState
	floatingSeq     uint64
	activeFloatSeq  uint64
	pendingFloat    *floatingRequest
	activeOwner     taskOwner
	installCancel   context.CancelFunc
	translateCancel context.CancelFunc
	job             uint64
	closed          bool
	observers       map[int]func()
	nextObserver    int
	unwatch         func()
	saving          atomic.Bool
}

func New(ctx context.Context, settings *appsettings.Controller, registry *adapter.Registry, dataDir string, post func(func())) (*Controller, error) {
	if registry == nil {
		return nil, ErrNoEngine
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if post == nil {
		post = func(fn func()) { fn() }
	}
	model := SettingsModel{Registry: registry}
	s, err := effectiveSettings(settings, model)
	if err != nil {
		return nil, err
	}
	factory, ok := registry.Get(s.Engine)
	if !ok {
		_, ok = registry.Default()
		if !ok {
			return nil, ErrNoEngine
		}
		factory, _ = registry.Default()
	}
	ad, err := factory.Open(dataDir)
	if err != nil {
		return nil, err
	}
	c := &Controller{
		ctx:       ctx,
		settings:  settings,
		registry:  registry,
		dataDir:   dataDir,
		post:      post,
		applied:   s,
		adapter:   ad,
		idle:      newIdleState(),
		observers: map[int]func(){},
	}
	c.state.Settings = s
	c.refreshLocked()
	if settings != nil {
		c.unwatch = settings.Watch(c.settingsChanged)
	}
	return c, nil
}

func effectiveSettings(settings *appsettings.Controller, model SettingsModel) (Settings, error) {
	if settings == nil {
		raw, _ := model.Defaults(), error(nil)
		return ParseSettings(raw)
	}
	raw := settings.ToolSettings(ToolID)
	if len(raw) == 0 {
		raw, _ = model.Defaults(), error(nil)
		return ParseSettings(raw)
	}
	normalized, err := model.Normalize(raw)
	if err != nil {
		raw, _ = model.Defaults(), error(nil)
		return ParseSettings(raw)
	}
	return ParseSettings(normalized)
}

func (c *Controller) Watch(fn func()) func() {
	if fn == nil {
		return func() {}
	}
	c.mu.Lock()
	id := c.nextObserver
	c.nextObserver++
	c.observers[id] = fn
	c.mu.Unlock()
	return func() {
		c.mu.Lock()
		delete(c.observers, id)
		c.mu.Unlock()
	}
}

func (c *Controller) Snapshot() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	st := c.state
	st.Specs = append([]adapter.Spec(nil), st.Specs...)
	st.Languages = append([]adapter.Language(nil), st.Languages...)
	st.Plan.Missing = append([]adapter.Asset(nil), st.Plan.Missing...)
	return st
}

func (c *Controller) notifyLocked() {
	if c.closed {
		return
	}
	callbacks := make([]func(), 0, len(c.observers))
	for _, fn := range c.observers {
		callbacks = append(callbacks, fn)
	}
	go func() {
		for _, fn := range callbacks {
			fn()
		}
	}()
}

func (c *Controller) refreshLocked() {
	if c.adapter == nil {
		c.state.Languages = nil
		c.state.Plan = adapter.Plan{}
		return
	}
	spec := c.adapter.Spec()
	c.state.Specs = c.registry.Specs()
	c.state.Languages = append([]adapter.Language(nil), spec.Languages...)
	c.state.Settings = c.applied
	plan, err := c.adapter.Plan(c.applied.From, c.applied.To)
	if err == nil {
		c.state.Plan = plan
	} else {
		c.state.Plan = adapter.Plan{}
	}
}

func (c *Controller) SetEngine(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.busyLocked() {
		return ErrBusy
	}
	if id == c.applied.Engine {
		return nil
	}
	factory, ok := c.registry.Get(id)
	if !ok {
		return adapter.ErrUnsupported
	}
	next := c.applied
	next.Engine = id
	if !factory.Supports(next.From, next.To) {
		next.From, next.To = defaultPair(factory)
	}
	return c.saveLocked(next)
}

func (c *Controller) SetFrom(code string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.busyLocked() {
		return ErrBusy
	}
	if code == c.applied.From {
		return nil
	}
	next := c.applied
	if code == c.applied.To {
		if !c.adapter.Supports(code, c.applied.From) {
			return adapter.ErrUnsupported
		}
		next.From, next.To = code, c.applied.From
	} else {
		if !c.adapter.Supports(code, c.applied.To) {
			return adapter.ErrUnsupported
		}
		next.From = code
	}
	return c.saveLocked(next)
}

func (c *Controller) SetTo(code string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.busyLocked() {
		return ErrBusy
	}
	if code == c.applied.To {
		return nil
	}
	next := c.applied
	if code == c.applied.From {
		if !c.adapter.Supports(c.applied.To, code) {
			return adapter.ErrUnsupported
		}
		next.From, next.To = c.applied.To, code
	} else {
		if !c.adapter.Supports(c.applied.From, code) {
			return adapter.ErrUnsupported
		}
		next.To = code
	}
	return c.saveLocked(next)
}

func (c *Controller) Swap() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.busyLocked() {
		return ErrBusy
	}
	if !c.adapter.Supports(c.applied.To, c.applied.From) {
		return adapter.ErrUnsupported
	}
	next := c.applied
	next.From, next.To = c.applied.To, c.applied.From
	return c.saveLocked(next)
}

func (c *Controller) SetPinFloating(pin bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	next := c.applied
	next.PinFloating = pin
	if next == c.applied {
		return nil
	}
	return c.saveLocked(next)
}
