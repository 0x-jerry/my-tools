package vocab

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"my-tools/internal/tools/vocab/dictionary"
	"my-tools/locales"
)

const defaultDebounce = 300 * time.Millisecond

// Controller owns the vocabulary page state and all lookup/persistence
// decisions. It has no UI types.
type Controller struct {
	store    *Store
	registry *dictionary.Registry
	ctx      context.Context
	now      func() time.Time
	debounce time.Duration
	close    func()

	mu            sync.Mutex
	state         State
	baseline      *Entry
	adapterManual bool

	enabled        map[string]bool
	targetLanguage string

	seq    uint64
	timer  *time.Timer
	cancel context.CancelFunc

	watchers  map[int]func()
	nextWatch int
}

// NewController loads the first screen and returns a controller ready for use.
func NewController(ctx context.Context, store *Store, registry *dictionary.Registry) (*Controller, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if store == nil || store.db == nil {
		return nil, errors.New("vocab: nil store")
	}
	if registry == nil {
		return nil, errors.New("vocab: nil dictionary registry")
	}
	entries, err := store.List(ctx, "")
	if err != nil {
		return nil, err
	}
	options := make([]AdapterOption, 0, len(registry.All()))
	for _, a := range registry.All() {
		options = append(options, AdapterOption{ID: a.ID(), Name: a.Name()})
	}
	defaultID := ""
	if def := registry.DefaultFor("", ""); def != nil {
		defaultID = def.ID()
	}
	c := &Controller{
		store:    store,
		registry: registry,
		ctx:      ctx,
		now:      time.Now,
		debounce: defaultDebounce,
		watchers: make(map[int]func()),
	}
	c.state = State{
		Entries:       entries,
		AllEntries:    entries,
		Dates:         collectDates(entries),
		Adapters:      options,
		AdapterID:     defaultID,
		PreviewStatus: PreviewIdle,
	}
	if len(entries) > 0 {
		c.applyEntryLocked(entries[0])
	}
	c.refreshDerivedLocked()
	return c, nil
}

// SetDebounce changes the delay before automatic term lookups. The
// default is 300ms; tests use 0 to drive lookups without waiting on a timer.
func (c *Controller) SetDebounce(d time.Duration) {
	c.mu.Lock()
	c.debounce = d
	c.mu.Unlock()
}

// Close releases resources owned by the controller.
func (c *Controller) Close() error {
	c.mu.Lock()
	closeFn := c.close
	c.close = nil
	c.mu.Unlock()
	if closeFn != nil {
		closeFn()
	}
	return nil
}

// State returns a copy of the current snapshot.
func (c *Controller) State() State {
	c.mu.Lock()
	defer c.mu.Unlock()
	return cloneState(c.state)
}

// Watch registers a change callback and returns a function that unregisters
// only this callback. Callbacks may be invoked from any goroutine.
func (c *Controller) Watch(fn func()) func() {
	if fn == nil {
		return func() {}
	}
	c.mu.Lock()
	c.nextWatch++
	id := c.nextWatch
	c.watchers[id] = fn
	c.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			c.mu.Lock()
			delete(c.watchers, id)
			c.mu.Unlock()
		})
	}
}

func (c *Controller) fire() {
	c.mu.Lock()
	fns := make([]func(), 0, len(c.watchers))
	for _, fn := range c.watchers {
		fns = append(fns, fn)
	}
	c.mu.Unlock()
	for _, fn := range fns {
		fn()
	}
}

// Dirty reports whether the form has input, preview or adapter changes not
// represented by the stored baseline.
func (c *Controller) Dirty() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.dirtyLocked()
}

func (c *Controller) dirtyLocked() bool {
	term := strings.TrimSpace(c.state.Term)
	if c.baseline == nil {
		if term != "" || c.state.PreviewStatus != PreviewIdle || c.adapterManual {
			return true
		}
		return false
	}
	if term != strings.TrimSpace(c.baseline.Term) {
		return true
	}
	if c.state.AdapterID != c.baseline.AdapterID {
		return true
	}
	if c.state.PreviewStatus != PreviewSuccess {
		return true
	}
	return !resultMatchesEntry(c.state.Preview, c.state.PreviewAdapterID, *c.baseline, term)
}

func (c *Controller) refreshDerivedLocked() {
	c.state.CanDelete = c.baseline != nil && c.baseline.ID != 0 && c.state.SelectedID == c.baseline.ID
	_, termErr := normalizeTerm(c.state.Term)
	c.state.CanRequery = termErr == nil
	c.state.CanSave = c.canSaveLocked()
}

func (c *Controller) canSaveLocked() bool {
	if c.state.PreviewStatus != PreviewSuccess {
		return false
	}
	term, err := normalizeTerm(c.state.Term)
	if err != nil {
		return false
	}
	if c.state.PreviewAdapterID == "" || c.state.PreviewAdapterID != c.state.AdapterID {
		return false
	}
	if strings.TrimSpace(c.state.Preview.Term) != term || len(c.state.Preview.Definitions) == 0 {
		return false
	}
	if c.baseline == nil {
		return true
	}
	return c.dirtyLocked()
}

func (c *Controller) adapterNameLocked(id string) string {
	if a, ok := c.registry.Lookup(id); ok {
		return a.Name()
	}
	for _, opt := range c.state.Adapters {
		if opt.ID == id {
			return opt.Name
		}
	}
	return id
}

func (c *Controller) Configure(enabled []string, targetLanguage string) {
	c.mu.Lock()
	if enabled == nil {
		c.enabled = nil
	} else {
		c.enabled = make(map[string]bool, len(enabled))
		for _, id := range enabled {
			c.enabled[id] = true
		}
	}
	c.targetLanguage = targetLanguage
	c.state.Adapters = c.adapterOptionsLocked()
	if c.state.PreviewStatus == PreviewQuerying && !c.adapterEnabledLocked(c.state.PreviewAdapterID) {
		c.cancelPendingLocked()
		c.state.Preview = dictionary.Result{}
		c.state.PreviewStatus = PreviewIdle
		c.state.PreviewError = ""
	}
	term := strings.TrimSpace(c.state.Term)
	prevAdapter := c.state.AdapterID
	if c.baseline == nil && !c.adapterManual {
		c.state.AdapterID = c.defaultAdapterIDForLocked(term)
		if term != "" && c.state.AdapterID != prevAdapter {
			c.startForCurrentLocked(0)
		}
	} else if !c.adapterEnabledLocked(c.state.AdapterID) {
		c.state.AdapterID = c.defaultAdapterIDForLocked(term)
		if c.baseline == nil && term != "" {
			c.startForCurrentLocked(0)
		}
	}
	c.refreshDerivedLocked()
	c.mu.Unlock()
	c.fire()
}

func (c *Controller) adapterEnabledLocked(id string) bool {
	return c.enabled == nil || c.enabled[id]
}

func (c *Controller) adapterOptionsLocked() []AdapterOption {
	adapters := c.registry.All()
	options := make([]AdapterOption, 0, len(adapters))
	for _, a := range adapters {
		if c.adapterEnabledLocked(a.ID()) {
			options = append(options, AdapterOption{ID: a.ID(), Name: a.Name()})
		}
	}
	return options
}

func (c *Controller) defaultAdapterID() string {
	return c.defaultAdapterIDForLocked("")
}

func (c *Controller) preferredTargetLanguageLocked() string {
	if c.targetLanguage == "system" {
		return ""
	}
	return c.targetLanguage
}

func (c *Controller) defaultAdapterIDForLocked(term string) string {
	fromLang := dictionary.DetectLanguage(term)
	targetLang := c.preferredTargetLanguageLocked()
	adapters := c.registry.All()
	for _, a := range adapters {
		if c.adapterEnabledLocked(a.ID()) && a.Supports(fromLang, targetLang) {
			return a.ID()
		}
	}
	for _, a := range adapters {
		if c.adapterEnabledLocked(a.ID()) && fromLang != "" && a.Supports(fromLang, a.TargetLanguage()) {
			return a.ID()
		}
	}
	for _, a := range adapters {
		if c.adapterEnabledLocked(a.ID()) && (targetLang == "" || a.TargetLanguage() == targetLang) {
			return a.ID()
		}
	}
	for _, a := range adapters {
		if c.adapterEnabledLocked(a.ID()) {
			return a.ID()
		}
	}
	return ""
}

func (c *Controller) cancelPendingLocked() {
	if c.timer != nil {
		c.timer.Stop()
		c.timer = nil
	}
	if c.cancel != nil {
		c.cancel()
		c.cancel = nil
	}
	c.seq++
}

// SetQuery updates the search filter and reloads matching entries.
func (c *Controller) SetQuery(query string) {
	c.mu.Lock()
	c.state.Query = query
	c.reloadEntriesLocked()
	c.refreshDerivedLocked()
	c.mu.Unlock()
	c.fire()
}

// SetDate filters entries by their local creation date, or clears the filter
// when date is empty.
func (c *Controller) SetDate(date string) {
	if date != "" && !validDateKey(date) {
		return
	}
	c.mu.Lock()
	c.state.Date = date
	c.reloadEntriesLocked()
	c.refreshDerivedLocked()
	c.mu.Unlock()
	c.fire()
}

func (c *Controller) reloadEntriesLocked() bool {
	all, filtered, dates, err := c.loadEntriesLocked()
	if err != nil {
		c.state.Message = locales.VocabLoadFailed(err.Error())
		return false
	}
	c.state.AllEntries = all
	c.state.Entries = filtered
	c.state.Dates = dates
	return true
}

func (c *Controller) loadEntriesLocked() (all, filtered []Entry, dates []string, err error) {
	all, err = c.store.List(c.ctx, "")
	if err != nil {
		return nil, nil, nil, err
	}
	matched := all
	if q := strings.TrimSpace(c.state.Query); q != "" {
		matched, err = c.store.List(c.ctx, q)
		if err != nil {
			return nil, nil, nil, err
		}
	}
	filtered = filterEntries(matched, c.state.Date)
	dates = collectDates(all)
	return all, filtered, dates, nil
}

// NewDraft clears the editor for a new entry.
func (c *Controller) NewDraft() {
	c.BeginDraft("")
}

// BeginDraft starts a new entry with term and schedules its lookup. It does
// not write to the store.
func (c *Controller) BeginDraft(raw string) {
	c.mu.Lock()
	c.cancelPendingLocked()
	c.state.SelectedID = 0
	c.state.Term = raw
	c.state.AdapterID = c.defaultAdapterID()
	c.adapterManual = false
	c.baseline = nil
	c.state.PreviewStatus = PreviewIdle
	c.state.Preview = dictionary.Result{}
	c.state.PreviewAdapterID = ""
	c.state.PreviewAdapterName = ""
	c.state.PreviewError = ""
	c.state.Message = ""
	if term := strings.TrimSpace(raw); term != "" {
		if id := c.defaultAdapterIDForLocked(term); id != "" {
			c.state.AdapterID = id
		}
	}
	c.startForCurrentLocked(c.debounce)
	c.refreshDerivedLocked()
	c.mu.Unlock()
	c.fire()
}

// CancelEdit restores the baseline for an existing entry, or clears a new
// draft.
func (c *Controller) CancelEdit() {
	c.mu.Lock()
	c.cancelPendingLocked()
	if c.baseline != nil {
		base := cloneEntry(*c.baseline)
		c.state.SelectedID = base.ID
		c.state.Term = base.Term
		c.state.AdapterID = base.AdapterID
		c.adapterManual = true
		c.state.PreviewStatus = PreviewSuccess
		c.state.Preview = resultFromEntry(base)
		c.state.PreviewAdapterID = base.AdapterID
		c.state.PreviewAdapterName = c.adapterNameLocked(base.AdapterID)
	} else {
		c.state.SelectedID = 0
		c.state.Term = ""
		c.state.AdapterID = c.defaultAdapterID()
		c.adapterManual = false
		c.state.PreviewStatus = PreviewIdle
		c.state.Preview = dictionary.Result{}
		c.state.PreviewAdapterID = ""
		c.state.PreviewAdapterName = ""
	}
	c.state.PreviewError = ""
	c.state.Message = ""
	c.refreshDerivedLocked()
	c.mu.Unlock()
	c.fire()
}
