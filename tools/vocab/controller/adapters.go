package controller

import (
	"strings"

	"my-tools/tools/vocab/dictionary"
)

func adapterMatchesTerm(a dictionary.Adapter, term string) bool {
	lang := dictionary.DetectLanguage(strings.TrimSpace(term))
	return lang == "" || a.SourceLanguage() == lang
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

func (c *Controller) Configure(enabled []string, targetLanguage string, pageSize int) {
	c.mu.Lock()
	if !validPageSize(pageSize) {
		pageSize = defaultPageSize
	}
	if c.pageSize != pageSize {
		c.pageSize = pageSize
		c.page = 1
		c.reloadEntriesLocked()
	}
	if enabled == nil {
		c.enabled = nil
	} else {
		c.enabled = make(map[string]bool, len(enabled))
		for _, id := range enabled {
			c.enabled[id] = true
		}
	}
	c.targetLanguage = targetLanguage
	term := strings.TrimSpace(c.state.Term)
	c.state.Adapters = c.adapterOptionsLocked(term)
	if c.state.PreviewStatus == PreviewQuerying && !c.adapterAvailableLocked(c.state.PreviewAdapterID, term) {
		c.cancelPendingLocked()
		c.state.Preview = dictionary.Result{}
		c.state.PreviewStatus = PreviewIdle
		c.state.PreviewError = ""
	}
	prevAdapter := c.state.AdapterID
	if c.baseline == nil && !c.adapterManual {
		c.state.AdapterID = c.defaultAdapterIDForLocked(term)
		if term != "" && c.state.AdapterID != prevAdapter {
			c.startForCurrentLocked(0)
		}
	} else if !c.adapterAvailableLocked(c.state.AdapterID, term) {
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

func (c *Controller) adapterAvailableLocked(id, term string) bool {
	if !c.adapterEnabledLocked(id) {
		return false
	}
	a, ok := c.registry.Lookup(id)
	return ok && adapterMatchesTerm(a, term)
}

func (c *Controller) adapterOptionsLocked(term string) []AdapterOption {
	adapters := c.registry.All()
	options := make([]AdapterOption, 0, len(adapters))
	for _, a := range adapters {
		if c.adapterEnabledLocked(a.ID()) && adapterMatchesTerm(a, term) {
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
	fromLang := dictionary.DetectLanguage(strings.TrimSpace(term))
	targetLang := c.preferredTargetLanguageLocked()
	adapters := c.registry.All()
	for _, a := range adapters {
		if !c.adapterEnabledLocked(a.ID()) || !adapterMatchesTerm(a, term) {
			continue
		}
		if a.Supports(fromLang, targetLang) {
			return a.ID()
		}
	}
	for _, a := range adapters {
		if !c.adapterEnabledLocked(a.ID()) || !adapterMatchesTerm(a, term) {
			continue
		}
		if fromLang != "" && a.Supports(fromLang, a.TargetLanguage()) {
			return a.ID()
		}
	}
	for _, a := range adapters {
		if !c.adapterEnabledLocked(a.ID()) || !adapterMatchesTerm(a, term) {
			continue
		}
		if targetLang == "" || a.TargetLanguage() == targetLang {
			return a.ID()
		}
	}
	for _, a := range adapters {
		if c.adapterEnabledLocked(a.ID()) && adapterMatchesTerm(a, term) {
			return a.ID()
		}
	}
	return ""
}
