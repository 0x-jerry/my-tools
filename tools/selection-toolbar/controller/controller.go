package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"sync"

	"my-tools/internal/tool"
	"my-tools/tools/selection-toolbar/locales"
)

// Controller owns the saved configuration and the unsaved edit draft.
type Controller struct {
	mu              sync.RWMutex
	ctx             context.Context
	store           Store
	applied         Settings
	draft           Settings
	dirty           bool
	saveErr         error
	shortcut        *shortcutStatus
	observers       map[int]func()
	nextObserver    int
	unwatch         func()
	unwatchShortcut func()
	closed          bool
}

// NewController loads the saved configuration and subscribes to updates.
func NewController(ctx context.Context, store Store) (*Controller, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	c := &Controller{
		ctx:       ctx,
		store:     store,
		shortcut:  shortcutStatusFor(store),
		observers: map[int]func(){},
	}
	applied, err := c.loadSettings()
	if err != nil {
		return nil, err
	}
	c.applied = applied
	c.draft = copySettings(applied)
	c.unwatchShortcut = c.shortcut.subscribe(c.notify)
	if store != nil {
		c.unwatch = store.Watch(c.handleExternal)
	}
	return c, nil
}

// Close stops reacting to external settings changes.
func (c *Controller) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	unwatch := c.unwatch
	c.unwatch = nil
	unwatchShortcut := c.unwatchShortcut
	c.unwatchShortcut = nil
	c.mu.Unlock()
	if unwatch != nil {
		unwatch()
	}
	if unwatchShortcut != nil {
		unwatchShortcut()
	}
	return nil
}

func (c *Controller) loadSettings() (Settings, error) {
	if c.store == nil {
		return Defaults(), nil
	}
	settings, err := c.store.Load(c.ctx)
	if err != nil {
		return Settings{}, err
	}
	return normalize(settings)
}

// Settings returns the currently applied configuration.
func (c *Controller) Settings() Settings {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return copySettings(c.applied)
}

// Draft returns a copy of the edit draft.
func (c *Controller) Draft() Settings {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return copySettings(c.draft)
}

// Dirty reports whether the draft has unsaved edits.
func (c *Controller) Dirty() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.dirty
}

// SaveError returns the last save failure.
func (c *Controller) SaveError() error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.saveErr
}

// ShortcutError returns the runtime shortcut registration failure.
func (c *Controller) ShortcutError() string {
	return c.shortcut.get()
}

// SetShortcutError records a runtime shortcut registration failure.
func (c *Controller) SetShortcutError(message string) {
	c.shortcut.set(message)
}

// EnabledItems returns the enabled items of the applied configuration.
func (c *Controller) EnabledItems() []Item {
	c.mu.RLock()
	defer c.mu.RUnlock()
	items := make([]Item, 0, len(c.applied.Items))
	for _, item := range c.applied.Items {
		if item.Enabled {
			items = append(items, item)
		}
	}
	return items
}

func copySettings(s Settings) Settings {
	out := s
	out.Items = make([]Item, len(s.Items))
	for i, item := range s.Items {
		out.Items[i] = item
		out.Items[i].Config = append(json.RawMessage(nil), item.Config...)
	}
	return out
}

func (c *Controller) updateDraft(fn func(*Settings)) {
	c.mu.Lock()
	fn(&c.draft)
	c.dirty = true
	c.saveErr = nil
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) SetAutoTrigger(v bool) { c.updateDraft(func(s *Settings) { s.AutoTrigger = v }) }
func (c *Controller) SetListenClipboard(v bool) {
	c.updateDraft(func(s *Settings) { s.ListenClipboard = v })
}
func (c *Controller) SetShortcutEnabled(v bool) {
	c.updateDraft(func(s *Settings) { s.ShortcutEnabled = v })
}
func (c *Controller) SetShortcut(v string) { c.updateDraft(func(s *Settings) { s.Shortcut = v }) }
func (c *Controller) SetShowToolbarLabel(v bool) {
	c.updateDraft(func(s *Settings) { s.ShowToolbarLabel = v })
}

// UpdateItem edits one item in the draft.
func (c *Controller) UpdateItem(index int, item Item) {
	c.updateDraft(func(s *Settings) {
		if index >= 0 && index < len(s.Items) {
			s.Items[index] = item
		}
	})
}

// AddItem appends an item to the draft.
func (c *Controller) AddItem(item Item) {
	c.updateDraft(func(s *Settings) {
		s.Items = append(s.Items, item)
	})
}

// RemoveItem deletes one item from the draft.
func (c *Controller) RemoveItem(index int) {
	c.updateDraft(func(s *Settings) {
		if index >= 0 && index < len(s.Items) {
			s.Items = append(s.Items[:index], s.Items[index+1:]...)
		}
	})
}

// MoveItem swaps an item with its neighbor in the draft.
func (c *Controller) MoveItem(index, delta int) {
	c.updateDraft(func(s *Settings) {
		next := index + delta
		if index < 0 || index >= len(s.Items) || next < 0 || next >= len(s.Items) {
			return
		}
		s.Items[index], s.Items[next] = s.Items[next], s.Items[index]
	})
}

// Save validates and persists the draft, merging edits from other views.
func (c *Controller) Save() error {
	c.mu.RLock()
	draft := copySettings(c.draft)
	applied := copySettings(c.applied)
	c.mu.RUnlock()

	normalized, err := normalize(draft)
	if err != nil {
		c.setSaveError(err)
		return err
	}
	if c.store == nil {
		c.commit(normalized)
		return nil
	}
	latest, err := c.loadSettings()
	if err != nil {
		c.setSaveError(err)
		return err
	}
	merged := latest
	if !sameItemList(draft.Items, applied.Items) {
		merged.Items = append([]Item(nil), normalized.Items...)
	}
	if triggersChanged(draft, applied) {
		merged.AutoTrigger = normalized.AutoTrigger
		merged.ListenClipboard = normalized.ListenClipboard
		merged.ShortcutEnabled = normalized.ShortcutEnabled
		merged.Shortcut = normalized.Shortcut
	}
	if draft.ShowToolbarLabel != applied.ShowToolbarLabel {
		merged.ShowToolbarLabel = normalized.ShowToolbarLabel
	}
	merged, err = normalize(merged)
	if err != nil {
		c.setSaveError(err)
		return err
	}
	if err := c.store.Save(c.ctx, merged); err != nil {
		c.setSaveError(err)
		return err
	}
	saved, err := c.loadSettings()
	if err != nil {
		c.setSaveError(err)
		return err
	}
	c.commit(saved)
	return nil
}

func (c *Controller) commit(saved Settings) {
	c.mu.Lock()
	c.applied = copySettings(saved)
	c.draft = copySettings(saved)
	c.dirty = false
	c.saveErr = nil
	c.mu.Unlock()
	c.notify()
}

func sameItemList(a, b []Item) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Action != b[i].Action || a[i].Label != b[i].Label || a[i].Icon != b[i].Icon || a[i].Enabled != b[i].Enabled || !bytes.Equal(a[i].Config, b[i].Config) {
			return false
		}
	}
	return true
}

func triggersChanged(a, b Settings) bool {
	return a.AutoTrigger != b.AutoTrigger ||
		a.ListenClipboard != b.ListenClipboard ||
		a.ShortcutEnabled != b.ShortcutEnabled ||
		a.Shortcut != b.Shortcut
}

func (c *Controller) setSaveError(err error) {
	c.mu.Lock()
	c.saveErr = err
	c.mu.Unlock()
	c.notify()
}

// Discard reverts the draft to the applied configuration.
func (c *Controller) Discard() {
	c.mu.Lock()
	c.draft = copySettings(c.applied)
	c.dirty = false
	c.saveErr = nil
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) handleExternal() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	applied, err := c.loadSettings()
	if err != nil {
		c.mu.Unlock()
		log.Printf("selection-toolbar: reload settings: %v", err)
		return
	}
	c.applied = applied
	if !c.dirty {
		c.draft = copySettings(applied)
	}
	c.mu.Unlock()
	c.notify()
}

// Subscribe observes applied and draft changes.
func (c *Controller) Subscribe(fn func()) func() {
	if fn == nil {
		return func() {}
	}
	c.mu.Lock()
	c.nextObserver++
	id := c.nextObserver
	c.observers[id] = fn
	c.mu.Unlock()
	once := sync.Once{}
	return func() {
		once.Do(func() {
			c.mu.Lock()
			delete(c.observers, id)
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

// LeaveConfirm supplies the tool-specific unsaved-changes prompt.
func (c *Controller) LeaveConfirm() tool.ConfirmRequest {
	return tool.ConfirmRequest{
		Title:   locales.SelectionToolbarLeaveTitle(),
		Message: locales.SelectionToolbarLeaveMessage(),
	}
}
