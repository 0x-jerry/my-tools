package controller

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"

	"my-tools/internal/observer"
	"my-tools/internal/tool"
	"my-tools/tools_kit/downloader"
)

const MaxInputRunes = 2000

var (
	ErrEmpty      = errors.New("tts: empty input")
	ErrTooLong    = errors.New("tts: input is too long")
	ErrBusy       = errors.New("tts: operation already running")
	ErrIncomplete = errors.New("tts: assets are not installed")
	ErrClosed     = errors.New("tts: controller is closed")
	ErrNoManager  = errors.New("tts: asset manager is unavailable")
	ErrNoEngine   = errors.New("tts: engine factory is unavailable")
)

type Phase string

const (
	PhaseIdle         Phase = "idle"
	PhaseInstalling   Phase = "installing"
	PhaseSynthesizing Phase = "synthesizing"
	PhasePlaying      Phase = "playing"
	PhaseFailed       Phase = "failed"
)

type Progress struct {
	Downloaded int64
	Total      int64
}

type State struct {
	Settings   Settings
	Installed  bool
	Installing bool
	Progress   Progress
	Phase      Phase
	ErrorKind  string
	Error      string
	Voices     []VoiceOption
	TotalBytes int64
}

type Manager interface {
	Installed(voice string) bool
	TotalBytes() int64
	InstallAsset(ctx context.Context, id string, progress func(downloaded, total int64)) error
	DeleteAsset(id string) error
	CancelAsset(id string) bool
	States() []downloader.State
	Subscribe(fn func()) func()
}

type Engine interface {
	Synthesize(ctx context.Context, text, voice string, speed float64) ([]float32, int, error)
	Close() error
}

type Player interface {
	Play(wav []byte, onDone func()) error
	Stop()
	Close() error
}

type Options struct {
	Settings  tool.Settings
	Manager   Manager
	NewEngine func() (Engine, error)
	Player    Player
	Voices    []VoiceOption
	Post      func(func())
}

type Controller struct {
	ctx       context.Context
	settings  tool.Settings
	manager   Manager
	newEngine func() (Engine, error)
	player    Player
	post      func(func())
	model     SettingsModel

	mu              sync.Mutex
	applied         Settings
	state           State
	engine          Engine
	idle            *idleState
	unwatchDownload func()
	lastInstalled   map[string]bool
	synthCancel     context.CancelFunc
	job             uint64
	installing      bool
	synthesizing    bool
	playing         bool
	playSeq         uint64
	closed          bool
	observers       observer.Set
	unwatch         func()
	saving          atomic.Bool
}

func New(ctx context.Context, opts Options) (*Controller, error) {
	if opts.Manager == nil {
		return nil, ErrNoManager
	}
	if opts.NewEngine == nil {
		return nil, ErrNoEngine
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if opts.Post == nil {
		opts.Post = func(fn func()) { fn() }
	}
	voices := append([]VoiceOption(nil), opts.Voices...)
	model := SettingsModel{Voices: voices}
	if len(voices) > 0 {
		model.DefaultVoice = voices[0].ID
	}
	s := SettingsCodec(model).Load(opts.Settings)
	c := &Controller{
		ctx:       ctx,
		settings:  opts.Settings,
		manager:   opts.Manager,
		newEngine: opts.NewEngine,
		player:    opts.Player,
		post:      opts.Post,
		model:     model,
		applied:   s,
		idle:      newIdleState(),
	}
	c.state = State{
		Settings:   s,
		Installed:  opts.Manager.Installed(s.Voice),
		Phase:      PhaseIdle,
		Voices:     append([]VoiceOption(nil), voices...),
		TotalBytes: opts.Manager.TotalBytes(),
	}
	c.watchDownloads()
	if opts.Settings != nil {
		c.unwatch = opts.Settings.Watch(c.settingsChanged)
	}
	return c, nil
}

func (c *Controller) Watch(fn func()) func() {
	return c.observers.Add(fn)
}

func (c *Controller) Snapshot() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	st := c.state
	st.Voices = append([]VoiceOption(nil), st.Voices...)
	return st
}

func (c *Controller) Settings() Settings {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.applied
}

func (c *Controller) notifyLocked() {
	if c.closed {
		return
	}
	c.observers.NotifyAsync()
}

func (c *Controller) busyLocked() bool {
	return c.installing || c.synthesizing
}

func (c *Controller) saveLocked(next Settings) error {
	if !c.model.hasVoice(next.Voice) {
		return ErrInvalidVoice
	}
	if next.Speed < MinSpeed || next.Speed > MaxSpeed {
		return ErrInvalidSpeed
	}
	if !tool.ValidUnloadMinutes(next.UnloadMinutes) {
		return ErrInvalidUnloadMinutes
	}
	if c.settings != nil {
		c.saving.Store(true)
		defer c.saving.Store(false)
		raw, err := marshalSettings(next)
		if err != nil {
			return err
		}
		if err := c.settings.SetToolSettings(ToolID, raw, c.model.Normalize); err != nil {
			return err
		}
	}
	return c.applyLocked(next)
}

func (c *Controller) applyLocked(next Settings) error {
	if !c.model.hasVoice(next.Voice) {
		return ErrInvalidVoice
	}
	voiceChanged := next.Voice != c.applied.Voice
	speedChanged := next.Speed != c.applied.Speed
	delayChanged := next.UnloadMinutes != c.applied.UnloadMinutes
	if (voiceChanged || speedChanged) && c.playing {
		c.playSeq++
		c.playing = false
		if c.state.Phase == PhasePlaying {
			c.state.Phase = PhaseIdle
		}
		if c.player != nil {
			c.player.Stop()
		}
		c.state.ErrorKind = ""
		c.state.Error = ""
	}
	c.applied = next
	c.state.Settings = next
	if voiceChanged {
		c.state.Installed = c.manager.Installed(next.Voice)
	}
	if delayChanged && c.engine != nil && !c.busyLocked() && !c.closed {
		c.scheduleIdleLocked()
	}
	return nil
}

func (c *Controller) SetVoice(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return ErrClosed
	}
	if c.busyLocked() {
		return ErrBusy
	}
	if id == c.applied.Voice {
		return nil
	}
	next := c.applied
	next.Voice = id
	if err := c.saveLocked(next); err != nil {
		return err
	}
	c.notifyLocked()
	return nil
}

func (c *Controller) SetSpeed(speed float64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return ErrClosed
	}
	if c.busyLocked() {
		return ErrBusy
	}
	if speed == c.applied.Speed {
		return nil
	}
	next := c.applied
	next.Speed = speed
	if err := c.saveLocked(next); err != nil {
		return err
	}
	c.notifyLocked()
	return nil
}

func (c *Controller) SetUnloadMinutes(minutes int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return ErrClosed
	}
	if minutes == c.applied.UnloadMinutes {
		return nil
	}
	next := c.applied
	next.UnloadMinutes = minutes
	if err := c.saveLocked(next); err != nil {
		return err
	}
	c.notifyLocked()
	return nil
}

func (c *Controller) settingsChanged() {
	if c.saving.Load() {
		return
	}
	c.post(func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.closed || c.settings == nil {
			return
		}
		raw := c.settings.ToolSettings(ToolID)
		normalized, err := c.model.Normalize(raw)
		if err != nil {
			return
		}
		next, err := ParseSettings(normalized)
		if err != nil || next == c.applied {
			return
		}
		changedVoiceSpeed := next.Voice != c.applied.Voice || next.Speed != c.applied.Speed
		if changedVoiceSpeed && c.busyLocked() {
			return
		}
		if err := c.applyLocked(next); err != nil {
			return
		}
		c.notifyLocked()
	})
}
