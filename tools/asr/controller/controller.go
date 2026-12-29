package controller

import (
	"context"
	"encoding/json"
	"log"
	"sync"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/tools/asr/assets"
)

// Phase is the user-visible state of the tool.
type Phase string

const (
	PhaseMissing      Phase = "missing"
	PhaseDownloading  Phase = "downloading"
	PhaseLoading      Phase = "loading"
	PhaseReady        Phase = "ready"
	PhaseRecording    Phase = "recording"
	PhaseTranscribing Phase = "transcribing"
	PhaseInjecting    Phase = "injecting"
	PhaseError        Phase = "error"
)

// State is an immutable snapshot for the UI.
type State struct {
	Phase            Phase
	Progress         assets.Progress
	LastText         string
	PartialText      string
	Notice           string
	Error            string
	DownloadEngine   bool
	DownloadLanguage string
	ActionError      string
}

// Controller owns settings, downloads and runtime status.
type Controller struct {
	ctx      context.Context
	settings *appsettings.Controller
	assets   *assets.Manager

	mu              sync.RWMutex
	applied         Settings
	state           State
	saveErr         error
	cancel          context.CancelFunc
	closed          bool
	observers       map[int]func()
	configWatch     map[int]func()
	nextObserver    int
	unwatchSettings func()
	unwatchAssets   func()
}

// New creates the tool controller without network or device access.
func New(ctx context.Context, settingsCtrl *appsettings.Controller, manager *assets.Manager) *Controller {
	if ctx == nil {
		ctx = context.Background()
	}
	c := &Controller{
		ctx:         ctx,
		settings:    settingsCtrl,
		assets:      manager,
		applied:     Defaults(),
		state:       State{Phase: PhaseMissing},
		observers:   map[int]func(){},
		configWatch: map[int]func(){},
	}
	if settingsCtrl != nil {
		if raw := settingsCtrl.ToolSettings(ToolID); len(raw) > 0 {
			if parsed, err := ParseSettings(raw); err == nil {
				c.applied = parsed
			} else {
				log.Printf("asr: saved settings invalid, using defaults: %v", err)
			}
		}
	}
	if settingsCtrl != nil {
		c.unwatchSettings = settingsCtrl.Watch(c.settingsChanged)
	}
	c.unwatchAssets = subscribeAssetChange(func() {
		c.notifyConfig()
		c.notify()
	})
	return c
}

// Close cancels a running download and stops notifications.
func (c *Controller) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	cancel := c.cancel
	c.cancel = nil
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if c.unwatchSettings != nil {
		c.unwatchSettings()
	}
	if c.unwatchAssets != nil {
		c.unwatchAssets()
	}
	return nil
}

// Settings returns the applied settings.
func (c *Controller) Settings() Settings {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.applied
}

// SaveError returns the last settings save error.
func (c *Controller) SaveError() error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.saveErr
}

// Snapshot returns a copy of the current state.
func (c *Controller) Snapshot() State {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.state
}

// Paths returns installed files for a language.
func (c *Controller) Paths(lang string) (assets.Paths, error) {
	if c.assets == nil {
		return assets.Paths{}, assets.ErrIncomplete
	}
	return c.assets.Paths(lang)
}

// EnginePaths returns the installed shared engine files.
func (c *Controller) EnginePaths() (assets.EnginePaths, error) {
	if c.assets == nil {
		return assets.EnginePaths{}, assets.ErrIncomplete
	}
	return c.assets.EnginePaths()
}

// EngineInstalled reports whether the module, language ID and VAD are installed.
func (c *Controller) EngineInstalled() bool {
	return c.assets != nil && c.assets.EngineInstalled()
}

// ModelInstalled reports whether one language model is installed.
func (c *Controller) ModelInstalled(lang string) bool {
	return c.assets != nil && c.assets.ModelInstalled(lang)
}

// InstalledModels returns installed language models in catalog order.
func (c *Controller) InstalledModels() []string {
	if c.assets == nil {
		return nil
	}
	return c.assets.InstalledModels()
}

// Installed reports whether the engine and a language model are ready.
func (c *Controller) Installed(lang string) bool {
	return c.assets != nil && c.assets.Installed(lang)
}

// Catalog returns the pinned assets.
func (c *Controller) Catalog() assets.Catalog {
	if c.assets == nil {
		return assets.DefaultCatalog()
	}
	return c.assets.Catalog()
}

func (c *Controller) save(next Settings) error {
	if c.settings == nil {
		c.mu.Lock()
		c.applied = next
		c.saveErr = nil
		c.mu.Unlock()
		c.notifyConfig()
		c.notify()
		return nil
	}
	raw, err := json.Marshal(next)
	if err != nil {
		return err
	}
	if err := c.settings.SetToolSettings(ToolID, raw, SettingsModel{}.Normalize); err != nil {
		c.mu.Lock()
		c.saveErr = err
		c.mu.Unlock()
		c.notify()
		return err
	}
	if raw := c.settings.ToolSettings(ToolID); len(raw) > 0 {
		if parsed, err := ParseSettings(raw); err == nil {
			next = parsed
		}
	}
	c.mu.Lock()
	c.applied = next
	c.saveErr = nil
	c.mu.Unlock()
	c.notifyConfig()
	c.notify()
	return nil
}

// SetLanguage persists auto or a language from the catalog.
func (c *Controller) SetLanguage(lang string) error {
	if lang != LanguageAuto {
		if _, ok := c.Catalog().Models[lang]; !ok {
			return ErrInvalidLanguage
		}
	}
	next := c.Settings()
	if next.Language == lang {
		return nil
	}
	next.Language = lang
	return c.save(next)
}

// SetHotkey validates and persists the accelerator.
func (c *Controller) SetHotkey(raw string) error {
	next := c.Settings()
	if err := validateHotkey(raw); err != nil {
		return err
	}
	normalized := normalizeHotkey(raw)
	if next.Hotkey == normalized {
		return nil
	}
	next.Hotkey = normalized
	return c.save(next)
}

// SetUnloadMinutes persists the idle unload delay in minutes.
func (c *Controller) SetUnloadMinutes(minutes int) error {
	if !validUnloadMinutes(minutes) {
		return ErrInvalidUnloadMinutes
	}
	next := c.Settings()
	if next.UnloadMinutes == minutes {
		return nil
	}
	next.UnloadMinutes = minutes
	return c.save(next)
}

// SetRuntimeState updates runtime-owned status fields.
func (c *Controller) SetRuntimeState(phase Phase, notice, errMsg string) {
	if phase != PhaseDownloading {
		c.mu.Lock()
		progress := c.state.Progress
		if phase == PhaseMissing || phase == PhaseLoading || phase == PhaseError {
			progress = assets.Progress{}
		}
		c.state.Phase = phase
		c.state.Progress = progress
		c.state.Notice = notice
		c.state.Error = errMsg
		c.mu.Unlock()
		c.notify()
		return
	}
	c.mu.Lock()
	c.state.Phase = phase
	c.state.Notice = ""
	c.state.Error = ""
	c.mu.Unlock()
	c.notify()
}

// SetPartialText stores the live streaming hypothesis for the current utterance.
func (c *Controller) SetPartialText(text string) {
	c.mu.Lock()
	if c.state.PartialText == text {
		c.mu.Unlock()
		return
	}
	c.state.PartialText = text
	c.mu.Unlock()
	c.notify()
}

// SetLastText stores the last recognized utterance.
func (c *Controller) SetLastText(text string) {
	c.mu.Lock()
	if c.state.LastText == text {
		c.mu.Unlock()
		return
	}
	c.state.LastText = text
	c.mu.Unlock()
	c.notify()
}

// RequestReload asks the runtime to retry loading the engine.
func (c *Controller) RequestReload() { c.notifyConfig() }

// Subscribe observes all UI state changes.
func (c *Controller) Subscribe(fn func()) func() {
	return c.addObserver(c.observers, fn)
}

// SubscribeConfig observes settings and asset availability changes.
func (c *Controller) SubscribeConfig(fn func()) func() {
	return c.addObserver(c.configWatch, fn)
}

func (c *Controller) addObserver(target map[int]func(), fn func()) func() {
	if fn == nil {
		return func() {}
	}
	c.mu.Lock()
	c.nextObserver++
	id := c.nextObserver
	target[id] = fn
	c.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			c.mu.Lock()
			delete(target, id)
			c.mu.Unlock()
		})
	}
}

func (c *Controller) notify() {
	c.mu.RLock()
	fns := make([]func(), 0, len(c.observers))
	for _, fn := range c.observers {
		fns = append(fns, fn)
	}
	c.mu.RUnlock()
	for _, fn := range fns {
		fn()
	}
}

func (c *Controller) notifyConfig() {
	c.mu.RLock()
	fns := make([]func(), 0, len(c.configWatch))
	for _, fn := range c.configWatch {
		fns = append(fns, fn)
	}
	c.mu.RUnlock()
	for _, fn := range fns {
		fn()
	}
}

// Dirty reports unsaved page edits; ASR settings save immediately.
func (c *Controller) Dirty() bool { return false }
