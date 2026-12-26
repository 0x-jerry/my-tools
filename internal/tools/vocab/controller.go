package vocab

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"my-tools/internal/dictionary"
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

	mu            sync.Mutex
	state         State
	baseline      *Entry
	adapterManual bool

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
	if def := registry.DefaultFor(""); def != nil {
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
		Adapters:      options,
		AdapterID:     defaultID,
		PreviewStatus: PreviewIdle,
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

func (c *Controller) defaultAdapterID() string {
	if def := c.registry.DefaultFor(""); def != nil {
		return def.ID()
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

func (c *Controller) reloadEntriesLocked() bool {
	entries, err := c.store.List(c.ctx, c.state.Query)
	if err != nil {
		c.state.Message = "加载失败：" + err.Error()
		return false
	}
	c.state.Entries = entries
	return true
}

// NewDraft clears the editor for a new entry.
func (c *Controller) NewDraft() {
	c.mu.Lock()
	c.cancelPendingLocked()
	c.state.SelectedID = 0
	c.state.Term = ""
	c.state.AdapterID = c.defaultAdapterID()
	c.adapterManual = false
	c.baseline = nil
	c.state.PreviewStatus = PreviewIdle
	c.state.Preview = dictionary.Result{}
	c.state.PreviewAdapterID = ""
	c.state.PreviewAdapterName = ""
	c.state.PreviewError = ""
	c.state.Message = ""
	c.refreshDerivedLocked()
	c.mu.Unlock()
	c.fire()
}

// SelectEntry loads an entry into the editor. Selecting the already loaded
// entry does not reset edits.
func (c *Controller) SelectEntry(id int64) error {
	c.mu.Lock()
	if c.baseline != nil && c.baseline.ID == id && c.state.SelectedID == id {
		c.mu.Unlock()
		return nil
	}
	var found *Entry
	for i := range c.state.Entries {
		if c.state.Entries[i].ID == id {
			e := cloneEntry(c.state.Entries[i])
			found = &e
			break
		}
	}
	if found == nil {
		c.mu.Unlock()
		return ErrNotFound
	}
	c.cancelPendingLocked()
	base := cloneEntry(*found)
	c.baseline = &base
	c.state.SelectedID = base.ID
	c.state.Term = base.Term
	c.state.AdapterID = base.AdapterID
	c.adapterManual = true
	c.state.PreviewStatus = PreviewSuccess
	c.state.Preview = resultFromEntry(base)
	c.state.PreviewAdapterID = base.AdapterID
	c.state.PreviewAdapterName = c.adapterNameLocked(base.AdapterID)
	c.state.PreviewError = ""
	c.state.Message = ""
	c.refreshDerivedLocked()
	c.mu.Unlock()
	c.fire()
	return nil
}

// SetTerm updates the term input and schedules an automatic lookup.
func (c *Controller) SetTerm(raw string) {
	c.mu.Lock()
	c.state.Term = raw
	c.state.Message = ""
	term := strings.TrimSpace(raw)
	if c.baseline == nil && !c.adapterManual && term != "" {
		if def := c.registry.DefaultFor(term); def != nil {
			c.state.AdapterID = def.ID()
		}
	}
	c.startForCurrentLocked(c.debounce)
	c.refreshDerivedLocked()
	c.mu.Unlock()
	c.fire()
}

// SetAdapter selects an adapter and immediately queries with it.
func (c *Controller) SetAdapter(id string) {
	c.mu.Lock()
	c.state.AdapterID = id
	c.adapterManual = true
	c.state.Message = ""
	c.startForCurrentLocked(0)
	c.refreshDerivedLocked()
	c.mu.Unlock()
	c.fire()
}

// Requery immediately queries the current term with the current adapter.
func (c *Controller) Requery() {
	c.mu.Lock()
	c.state.Message = ""
	c.startForCurrentLocked(0)
	c.refreshDerivedLocked()
	c.mu.Unlock()
	c.fire()
}

func (c *Controller) startForCurrentLocked(delay time.Duration) {
	term, err := normalizeTerm(c.state.Term)
	if err != nil {
		c.cancelPendingLocked()
		c.state.Preview = dictionary.Result{}
		c.state.PreviewAdapterID = c.state.AdapterID
		c.state.PreviewAdapterName = c.adapterNameLocked(c.state.AdapterID)
		if errors.Is(err, ErrEmptyTerm) {
			c.state.PreviewStatus = PreviewIdle
			c.state.PreviewError = ""
		} else {
			c.state.PreviewStatus = PreviewError
			c.state.PreviewError = err.Error()
		}
		return
	}
	c.cancelPendingLocked()
	seq := c.seq
	ctx, cancel := context.WithCancel(c.ctx)
	c.cancel = cancel
	adapterID := c.state.AdapterID
	name := c.adapterNameLocked(adapterID)
	c.state.Preview = dictionary.Result{}
	c.state.PreviewStatus = PreviewQuerying
	c.state.PreviewAdapterID = adapterID
	c.state.PreviewAdapterName = name
	c.state.PreviewError = ""
	if delay <= 0 {
		go c.lookup(seq, ctx, term, adapterID)
		return
	}
	c.timer = time.AfterFunc(delay, func() {
		c.mu.Lock()
		if c.seq != seq {
			c.mu.Unlock()
			return
		}
		c.timer = nil
		c.mu.Unlock()
		go c.lookup(seq, ctx, term, adapterID)
	})
}

func (c *Controller) lookup(seq uint64, ctx context.Context, term, adapterID string) {
	adapter, ok := c.registry.Lookup(adapterID)
	var (
		result dictionary.Result
		err    error
		name   = adapterID
	)
	if !ok {
		err = fmt.Errorf("未知的字典适配器 %q", adapterID)
	} else {
		name = adapter.Name()
		result, err = adapter.Lookup(ctx, term)
	}
	c.mu.Lock()
	if c.seq != seq {
		c.mu.Unlock()
		return
	}
	c.cancel = nil
	c.timer = nil
	c.state.PreviewAdapterID = adapterID
	c.state.PreviewAdapterName = name
	c.state.Preview = dictionary.Result{}
	c.state.PreviewError = ""
	switch {
	case err == nil:
		if len(result.Definitions) == 0 {
			c.state.PreviewStatus = PreviewError
			c.state.PreviewError = name + "：没有返回可用的释义"
		} else {
			c.state.PreviewStatus = PreviewSuccess
			c.state.Preview = cloneResult(result)
		}
	case errors.Is(err, dictionary.ErrNotFound):
		c.state.PreviewStatus = PreviewNotFound
	default:
		c.state.PreviewStatus = PreviewError
		if ctx.Err() != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
			c.state.PreviewError = name + "：" + err.Error()
		} else if ctx.Err() != nil {
			c.state.PreviewError = name + "：" + ctx.Err().Error()
		} else {
			c.state.PreviewError = name + "：" + err.Error()
		}
	}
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

// Save confirms the current preview and writes a snapshot. Unique conflicts
// leave the form untouched and show a message.
func (c *Controller) Save() (Entry, error) {
	c.mu.Lock()
	if !c.state.CanSave {
		var err error
		switch {
		case c.state.PreviewStatus != PreviewSuccess:
			err = ErrPreviewMissing
		default:
			err = ErrNoChanges
		}
		c.mu.Unlock()
		return Entry{}, err
	}
	term, err := normalizeTerm(c.state.Term)
	if err != nil {
		c.mu.Unlock()
		return Entry{}, err
	}
	entry := Entry{
		Term:        term,
		Phonetic:    c.state.Preview.Phonetic,
		AudioURL:    c.state.Preview.AudioURL,
		Definitions: append([]dictionary.Definition(nil), c.state.Preview.Definitions...),
		Examples:    append([]string(nil), c.state.Preview.Examples...),
		AdapterID:   c.state.PreviewAdapterID,
		LookedUpAt:  c.now(),
	}
	isUpdate := c.baseline != nil && c.baseline.ID != 0
	if isUpdate {
		entry.ID = c.baseline.ID
	}
	var saved Entry
	if isUpdate {
		saved, err = c.store.Update(c.ctx, entry)
	} else {
		saved, err = c.store.Create(c.ctx, entry)
	}
	if err != nil {
		switch {
		case errors.Is(err, ErrTermExists):
			c.state.Message = "该词已存在"
		case errors.Is(err, ErrNoDefinitions):
			c.state.Message = "保存失败：" + ErrNoDefinitions.Error()
		default:
			c.state.Message = "保存失败：" + err.Error()
		}
		c.refreshDerivedLocked()
		c.mu.Unlock()
		c.fire()
		return Entry{}, err
	}
	c.state.Message = ""
	base := cloneEntry(saved)
	c.baseline = &base
	c.state.SelectedID = saved.ID
	c.state.Term = saved.Term
	c.state.AdapterID = saved.AdapterID
	c.adapterManual = true
	c.state.PreviewStatus = PreviewSuccess
	c.state.Preview = resultFromEntry(saved)
	c.state.PreviewAdapterID = saved.AdapterID
	c.state.PreviewAdapterName = c.adapterNameLocked(saved.AdapterID)
	c.state.PreviewError = ""
	entries, listErr := c.store.List(c.ctx, c.state.Query)
	if listErr != nil {
		c.state.Message = "已保存，但刷新列表失败：" + listErr.Error()
	} else {
		found := false
		for _, e := range entries {
			if e.ID == saved.ID {
				found = true
				break
			}
		}
		if !found && strings.TrimSpace(c.state.Query) != "" {
			c.state.Query = ""
			entries, listErr = c.store.List(c.ctx, "")
			if listErr != nil {
				c.state.Message = "已保存，但刷新列表失败：" + listErr.Error()
			}
		}
		if listErr == nil {
			c.state.Entries = entries
		}
	}
	c.refreshDerivedLocked()
	c.mu.Unlock()
	c.fire()
	return saved, nil
}

// DeleteSelected removes the selected stored entry and clears the editor.
func (c *Controller) DeleteSelected() error {
	c.mu.Lock()
	if c.baseline == nil || c.baseline.ID == 0 || c.state.SelectedID == 0 {
		c.mu.Unlock()
		return ErrNotFound
	}
	id := c.baseline.ID
	c.cancelPendingLocked()
	err := c.store.Delete(c.ctx, id)
	if err != nil && !errors.Is(err, ErrNotFound) {
		c.state.Message = "删除失败：" + err.Error()
		c.refreshDerivedLocked()
		c.mu.Unlock()
		c.fire()
		return err
	}
	c.baseline = nil
	c.state.SelectedID = 0
	c.state.Term = ""
	c.state.AdapterID = c.defaultAdapterID()
	c.adapterManual = false
	c.state.PreviewStatus = PreviewIdle
	c.state.Preview = dictionary.Result{}
	c.state.PreviewAdapterID = ""
	c.state.PreviewAdapterName = ""
	c.state.PreviewError = ""
	c.state.Message = ""
	c.reloadEntriesLocked()
	c.refreshDerivedLocked()
	c.mu.Unlock()
	c.fire()
	return nil
}
