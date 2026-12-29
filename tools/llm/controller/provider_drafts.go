package controller

import (
	"context"
	"net/url"
	"strings"
	"time"

	"my-tools/tools/llm/model"
)

func (c *Controller) NewProviderDraft() {
	c.mu.Lock()
	c.providerDraft = &ProviderDraft{}
	c.providerOriginal = nil
	c.providerErr = ""
	c.models = nil
	c.modelsErr = ""
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) EditProviderDraft(id int64) bool {
	c.mu.Lock()
	for i := range c.providers {
		if c.providers[i].ID == id {
			d := providerToDraft(c.providers[i])
			o := c.providers[i]
			c.providerDraft = &d
			c.providerOriginal = &o
			c.providerErr = ""
			c.models = nil
			c.modelsErr = ""
			c.mu.Unlock()
			c.notify()
			return true
		}
	}
	c.mu.Unlock()
	return false
}

func (c *Controller) SetProviderDraft(d ProviderDraft) {
	c.mu.Lock()
	c.providerDraft = &d
	c.providerErr = ""
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) CancelProviderDraft() {
	c.mu.Lock()
	c.providerDraft = nil
	c.providerOriginal = nil
	c.providerErr = ""
	c.mu.Unlock()
	c.notify()
}

func validBaseURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}

func (c *Controller) SaveProviderDraft() error {
	c.mu.Lock()
	if c.providerDraft == nil {
		c.mu.Unlock()
		return nil
	}
	p := draftToProvider(*c.providerDraft)
	var err error
	if p.Name == "" || !validBaseURL(p.BaseURL) {
		err = ErrInvalidProvider
	}
	if err != nil {
		c.providerErr = err.Error()
		c.mu.Unlock()
		c.notify()
		return err
	}
	c.mu.Unlock()

	if p.ID == 0 {
		err = c.store.CreateProvider(c.ctx, &p)
	} else {
		err = c.store.UpdateProvider(c.ctx, p)
	}
	if err != nil {
		c.mu.Lock()
		c.providerErr = err.Error()
		c.mu.Unlock()
		c.notify()
		return err
	}
	if err := c.reloadLibrary(); err != nil {
		return err
	}
	c.mu.Lock()
	d := providerToDraft(p)
	o := p
	c.providerDraft = &d
	c.providerOriginal = &o
	c.providerErr = ""
	c.mu.Unlock()
	c.notify()
	return nil
}

func (c *Controller) DeleteProvider(id int64) error {
	if err := c.store.DeleteProvider(c.ctx, id); err != nil {
		return err
	}
	if err := c.reloadLibrary(); err != nil {
		return err
	}
	if err := c.reloadChats(""); err != nil {
		return err
	}
	c.mu.Lock()
	if c.providerDraft != nil && c.providerDraft.ID == id {
		c.providerDraft = nil
		c.providerOriginal = nil
	}
	if c.provider.ID == id {
		c.provider = model.Provider{}
		c.missing = "provider"
	}
	if c.chat.ProviderID == id {
		c.chat.ProviderID = 0
	}
	c.mu.Unlock()
	c.notify()
	return nil
}

func (c *Controller) RefreshModels() {
	c.mu.Lock()
	if c.providerDraft == nil {
		c.mu.Unlock()
		return
	}
	base, key := strings.TrimSpace(c.providerDraft.BaseURL), strings.TrimSpace(c.providerDraft.APIKey)
	if base == "" {
		c.modelsErr = ErrInvalidProvider.Error()
		c.modelsBusy = false
		c.mu.Unlock()
		c.notify()
		return
	}
	c.modelsSeq++
	seq := c.modelsSeq
	c.modelsBusy = true
	c.modelsErr = ""
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.wg.Add(1)
	c.mu.Unlock()
	c.notify()

	go func() {
		defer c.wg.Done()
		ctx, cancel := context.WithTimeout(c.ctx, 15*time.Second)
		defer cancel()
		models, err := c.streamer.Models(ctx, base, key)
		c.mu.Lock()
		if !c.closed && seq == c.modelsSeq {
			c.modelsBusy = false
			if err != nil {
				c.modelsErr = err.Error()
			} else {
				c.models = models
				c.modelsErr = ""
			}
		}
		c.mu.Unlock()
		c.notify()
	}()
}
