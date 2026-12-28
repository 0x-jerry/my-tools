package controller

import (
	"errors"
	"log"
	"strings"

	"my-tools/tools/vocab/dictionary"
	"my-tools/tools/vocab/locales"
)

func (c *Controller) applyEntryLocked(e Entry) {
	c.cancelPendingLocked()
	base := cloneEntry(e)
	c.baseline = &base
	c.state.SelectedID = base.ID
	c.state.Term = base.Term
	c.state.Adapters = c.adapterOptionsLocked(base.Term)
	c.state.AdapterID = base.AdapterID
	c.adapterManual = true
	c.state.PreviewStatus = PreviewSuccess
	c.state.Preview = resultFromEntry(base)
	c.state.PreviewAdapterID = base.AdapterID
	c.state.PreviewAdapterName = c.adapterNameLocked(base.AdapterID)
	c.state.PreviewError = ""
	c.state.Message = ""
}

// SelectEntry loads an entry into the editor. Selecting the already loaded
// entry does not reset edits.
func (c *Controller) SelectEntry(id int64) error {
	c.mu.Lock()
	if c.baseline != nil && c.baseline.ID == id && c.state.SelectedID == id {
		c.mu.Unlock()
		return nil
	}
	e, err := c.store.Get(c.ctx, id)
	if err != nil {
		c.mu.Unlock()
		return err
	}
	c.applyEntryLocked(e)
	c.refreshNeighborsLocked()
	c.refreshDerivedLocked()
	c.mu.Unlock()
	c.fire()
	return nil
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
		AudioURL:    FallbackSpeechURL(term),
		Definitions: append([]Definition(nil), c.state.Preview.Definitions...),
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
		if !errors.Is(err, ErrTermExists) {
			log.Printf("vocab: save failed: %v", err)
		}
		switch {
		case errors.Is(err, ErrTermExists):
			c.state.Message = locales.VocabErrTermExists()
		case errors.Is(err, ErrNoDefinitions):
			c.state.Message = locales.VocabSaveFailed(ErrNoDefinitions.Error())
		default:
			c.state.Message = locales.VocabSaveFailed(err.Error())
		}
		c.refreshDerivedLocked()
		c.mu.Unlock()
		c.fire()
		return Entry{}, err
	}
	log.Printf("vocab: saved entry id=%d update=%v", saved.ID, isUpdate)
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
	c.reloadAfterSaveLocked(saved.ID)
	c.refreshDerivedLocked()
	c.mu.Unlock()
	c.fire()
	return saved, nil
}

func (c *Controller) reloadAfterSaveLocked(savedID int64) {
	page, err := c.store.PageOf(c.ctx, c.state.Query, c.state.Date, savedID, c.pageSize)
	if err != nil {
		c.state.Message = locales.VocabSavedRefreshFailed(err.Error())
		return
	}
	if page > 0 {
		c.page = page
	} else if strings.TrimSpace(c.state.Query) != "" || c.state.Date != "" {
		c.state.Query = ""
		c.state.Date = ""
		c.page = 1
	}
	if err := c.loadListLocked(); err != nil {
		c.state.Message = locales.VocabSavedRefreshFailed(err.Error())
		return
	}
	c.refreshNeighborsLocked()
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
		log.Printf("vocab: delete entry id=%d: %v", id, err)
		c.state.Message = locales.VocabDeleteFailed(err.Error())
		c.refreshDerivedLocked()
		c.mu.Unlock()
		c.fire()
		return err
	}
	log.Printf("vocab: deleted entry id=%d", id)
	c.baseline = nil
	c.state.SelectedID = 0
	c.state.Term = ""
	c.state.Adapters = c.adapterOptionsLocked("")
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
