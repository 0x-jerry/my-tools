package controller

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"sync"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/tools/asr/adapter"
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
	Phase         Phase
	Progress      adapter.Progress
	LastText      string
	PartialText   string
	Notice        string
	Error         string
	DownloadAsset string
	ActionError   string
}

// Controller owns settings, downloads and runtime status.
type Controller struct {
	ctx      context.Context
	settings *appsettings.Controller
	registry *adapter.Registry
	dataDir  string
	specs    []adapter.Spec
	backend  adapter.Adapter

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
func New(ctx context.Context, settingsCtrl *appsettings.Controller, backend adapter.Adapter) *Controller {
	var specs []adapter.Spec
	if backend != nil {
		specs = []adapter.Spec{backend.Spec()}
	}
	return newController(ctx, settingsCtrl, backend, nil, "", specs, loadApplied(settingsCtrl, specs, backend))
}

func NewWithRegistry(ctx context.Context, settingsCtrl *appsettings.Controller, registry *adapter.Registry, dataDir string) (*Controller, error) {
	if registry == nil {
		return nil, errors.New("asr: adapter registry is unavailable")
	}
	engineID := ""
	if settingsCtrl != nil {
		if raw := settingsCtrl.ToolSettings(ToolID); len(raw) > 0 {
			if parsed, err := ParseSettings(raw); err == nil {
				engineID = parsed.Engine
			}
		}
	}
	factory, ok := registry.Get(engineID)
	if !ok {
		factory, ok = registry.Default()
	}
	if !ok {
		return nil, errors.New("asr: no engine available")
	}
	backend, err := factory.Open(dataDir)
	if err != nil {
		return nil, err
	}
	specs := []adapter.Spec{factory.Spec()}
	return newController(ctx, settingsCtrl, backend, registry, dataDir, registry.Specs(), loadApplied(settingsCtrl, specs, backend)), nil
}

func NewWithSpecs(ctx context.Context, settingsCtrl *appsettings.Controller, specs []adapter.Spec) *Controller {
	return newController(ctx, settingsCtrl, nil, nil, "", specs, loadApplied(settingsCtrl, specs, nil))
}

func loadApplied(settingsCtrl *appsettings.Controller, specs []adapter.Spec, backend adapter.Adapter) Settings {
	fallback := Defaults()
	if backend != nil {
		fallback.Engine = backend.Spec().ID
	} else if len(specs) > 0 {
		fallback.Engine = specs[0].ID
	}
	if settingsCtrl == nil {
		return fallback
	}
	raw := settingsCtrl.ToolSettings(ToolID)
	if len(raw) == 0 {
		return fallback
	}
	parsed, err := ParseSettings(raw)
	if err != nil {
		log.Printf("asr: saved settings invalid, using defaults: %v", err)
		return fallback
	}
	if backend != nil {
		parsed.Engine = backend.Spec().ID
		if parsed.Language != LanguageAuto {
			if _, ok := backend.Spec().Language(parsed.Language); !ok {
				log.Printf("asr: saved language %q is unsupported by %s, using defaults", parsed.Language, parsed.Engine)
				return fallback
			}
		}
		return parsed
	}
	if len(specs) > 0 {
		if parsed.Engine == "" {
			parsed.Engine = specs[0].ID
		}
		spec, ok := findSpec(specs, parsed.Engine)
		if !ok {
			log.Printf("asr: saved engine %q is unavailable, using defaults", parsed.Engine)
			return fallback
		}
		if parsed.Language != LanguageAuto {
			if _, ok := spec.Language(parsed.Language); !ok {
				log.Printf("asr: saved language %q is unsupported by %s, using defaults", parsed.Language, parsed.Engine)
				return fallback
			}
		}
	}
	return parsed
}

func newController(ctx context.Context, settingsCtrl *appsettings.Controller, backend adapter.Adapter, registry *adapter.Registry, dataDir string, specs []adapter.Spec, applied Settings) *Controller {
	if ctx == nil {
		ctx = context.Background()
	}
	c := &Controller{
		ctx:         ctx,
		settings:    settingsCtrl,
		registry:    registry,
		dataDir:     dataDir,
		specs:       specs,
		backend:     backend,
		applied:     applied,
		state:       State{Phase: PhaseMissing},
		observers:   map[int]func(){},
		configWatch: map[int]func(){},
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

// Spec returns the active recognition backend metadata.
func (c *Controller) Spec() adapter.Spec {
	if c.backend == nil {
		return adapter.Spec{}
	}
	return c.backend.Spec()
}

func (c *Controller) Engines() []adapter.Spec {
	if c.registry != nil {
		return c.registry.Specs()
	}
	if len(c.specs) > 0 {
		return append([]adapter.Spec(nil), c.specs...)
	}
	if c.backend != nil {
		return []adapter.Spec{c.backend.Spec()}
	}
	return nil
}

func (c *Controller) UI() adapter.UI {
	if c.backend == nil {
		return nil
	}
	return c.backend.UI()
}

func (c *Controller) AssetInstalled(id string) bool {
	return c.backend != nil && c.backend.AssetInstalled(id)
}

func (c *Controller) EngineInstalled() bool {
	if c.backend == nil {
		return false
	}
	for _, asset := range c.Spec().Assets {
		if asset.Kind == adapter.AssetEngine && !c.backend.AssetInstalled(asset.ID) {
			return false
		}
	}
	return true
}

func (c *Controller) ModelInstalled(lang string) bool {
	if c.backend == nil {
		return false
	}
	for _, asset := range c.Spec().Assets {
		if asset.Kind == adapter.AssetModel && asset.Language == lang {
			return c.backend.AssetInstalled(asset.ID)
		}
	}
	return false
}

func (c *Controller) InstalledModels() []string {
	if c.backend == nil {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, asset := range c.Spec().Assets {
		if asset.Kind != adapter.AssetModel || seen[asset.Language] {
			continue
		}
		seen[asset.Language] = true
		if c.backend.AssetInstalled(asset.ID) {
			out = append(out, asset.Language)
		}
	}
	return out
}

func (c *Controller) Installed(lang string) bool {
	return c.EngineInstalled() && c.ModelInstalled(lang)
}

func (c *Controller) NewEngine() adapter.Engine {
	if c.backend == nil {
		return nil
	}
	return c.backend.NewEngine()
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
	if err := c.settings.SetToolSettings(ToolID, raw, SettingsModel{Adapters: c.Engines()}.Normalize); err != nil {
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

func (c *Controller) SetEngine(id string) error {
	if id == c.Spec().ID {
		return nil
	}
	if c.registry == nil || c.dataDir == "" {
		return ErrInvalidEngine
	}
	if _, ok := findSpec(c.Engines(), id); !ok {
		return ErrInvalidEngine
	}
	factory, ok := c.registry.Get(id)
	if !ok {
		return ErrInvalidEngine
	}
	c.mu.RLock()
	busy := c.cancel != nil
	c.mu.RUnlock()
	if busy {
		return adapter.ErrBusy
	}
	next, err := factory.Open(c.dataDir)
	if err != nil {
		return err
	}
	nextSettings := c.Settings()
	nextSettings.Engine = id
	if nextSettings.Language != LanguageAuto {
		if _, ok := factory.Spec().Language(nextSettings.Language); !ok {
			nextSettings.Language = LanguageAuto
		}
	}
	c.mu.Lock()
	oldBackend := c.backend
	oldApplied := c.applied
	c.backend = next
	c.applied = nextSettings
	c.mu.Unlock()
	if err := c.save(nextSettings); err != nil {
		c.mu.Lock()
		c.backend = oldBackend
		c.applied = oldApplied
		c.mu.Unlock()
		c.notify()
		return err
	}
	return nil
}

// SetLanguage persists auto or a language from the catalog.
func (c *Controller) SetLanguage(lang string) error {
	if lang != LanguageAuto && len(c.Spec().LanguageCodes()) > 0 {
		if _, ok := c.Spec().Language(lang); !ok {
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
			progress = adapter.Progress{}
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
