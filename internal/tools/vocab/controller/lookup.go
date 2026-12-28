package controller

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"my-tools/internal/tools/vocab/dictionary"
	"my-tools/internal/tools/vocab/locales"
)

// PreviewSourceURL returns the source page for the current preview.
func (c *Controller) PreviewSourceURL() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	term := strings.TrimSpace(c.state.Preview.Term)
	if c.state.PreviewStatus != PreviewSuccess || c.state.PreviewAdapterID == "" || term == "" {
		return ""
	}
	adapter, ok := c.registry.Lookup(c.state.PreviewAdapterID)
	if !ok {
		return ""
	}
	return adapter.SourceURL(term)
}

// SetTerm updates the term input and schedules an automatic lookup.
func (c *Controller) SetTerm(raw string) {
	c.mu.Lock()
	c.state.Term = raw
	c.state.Message = ""
	term := strings.TrimSpace(raw)
	c.state.Adapters = c.adapterOptionsLocked(term)
	if term != "" && c.baseline == nil && !c.adapterManual {
		c.state.AdapterID = c.defaultAdapterIDForLocked(term)
	} else if term != "" && !c.adapterAvailableLocked(c.state.AdapterID, term) {
		c.state.AdapterID = c.defaultAdapterIDForLocked(term)
		c.adapterManual = false
	}
	c.startForCurrentLocked(c.debounce)
	c.refreshDerivedLocked()
	c.mu.Unlock()
	c.fire()
}

// SetAdapter selects an adapter and immediately queries with it.
func (c *Controller) SetAdapter(id string) {
	c.mu.Lock()
	if !c.adapterAvailableLocked(id, c.state.Term) {
		c.mu.Unlock()
		return
	}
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
	adapterID := c.state.AdapterID
	if adapterID == "" || !c.adapterAvailableLocked(adapterID, c.state.Term) {
		adapterID = c.defaultAdapterIDForLocked(c.state.Term)
		c.state.AdapterID = adapterID
	}
	if err != nil {
		c.cancelPendingLocked()
		c.state.Preview = dictionary.Result{}
		c.state.PreviewAdapterID = adapterID
		c.state.PreviewAdapterName = c.adapterNameLocked(adapterID)
		if errors.Is(err, ErrEmptyTerm) {
			c.state.PreviewStatus = PreviewIdle
			c.state.PreviewError = ""
		} else {
			c.state.PreviewStatus = PreviewError
			c.state.PreviewError = err.Error()
		}
		return
	}
	if adapterID == "" {
		c.cancelPendingLocked()
		c.state.Preview = dictionary.Result{}
		c.state.PreviewStatus = PreviewError
		c.state.PreviewAdapterID = ""
		c.state.PreviewAdapterName = ""
		c.state.PreviewError = locales.VocabLookupNoAdapter()
		return
	}
	c.cancelPendingLocked()
	seq := c.seq
	ctx, cancel := context.WithCancel(c.ctx)
	c.cancel = cancel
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
		err = errors.New(locales.VocabLookupUnknownAdapter(adapterID))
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
			log.Printf("vocab: lookup adapter=%s: empty result", adapterID)
			c.state.PreviewStatus = PreviewError
			c.state.PreviewError = locales.VocabLookupEmpty(name)
		} else {
			log.Printf("vocab: lookup adapter=%s: definitions=%d", adapterID, len(result.Definitions))
			c.state.PreviewStatus = PreviewSuccess
			c.state.Preview = cloneResult(result)
		}
	case errors.Is(err, dictionary.ErrNotFound):
		log.Printf("vocab: lookup adapter=%s: not found", adapterID)
		c.state.PreviewStatus = PreviewNotFound
	default:
		log.Printf("vocab: lookup adapter=%s: %v", adapterID, err)
		c.state.PreviewStatus = PreviewError
		if ctx.Err() != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
			c.state.PreviewError = locales.VocabLookupError(name, err.Error())
		} else if ctx.Err() != nil {
			c.state.PreviewError = locales.VocabLookupError(name, ctx.Err().Error())
		} else {
			c.state.PreviewError = locales.VocabLookupError(name, err.Error())
		}
	}
	c.refreshDerivedLocked()
	c.mu.Unlock()
	c.fire()
}
