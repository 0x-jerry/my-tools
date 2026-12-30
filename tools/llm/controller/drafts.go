package controller

import (
	"errors"
	"strconv"
	"strings"

	"my-tools/internal/tool"
	"my-tools/tools/llm/locales"
	"my-tools/tools/llm/model"
	"my-tools/tools/llm/store"
)

var (
	ErrInvalidAgent    = errors.New("llm: invalid agent")
	ErrInvalidPrompt   = errors.New("llm: prompt name is required")
	ErrInvalidProvider = errors.New("llm: provider name and base URL are required")
)

type PromptDraft struct {
	ID            int64
	Agent         string
	Name          string
	Icon          string
	Instruction   string
	ProviderID    int64
	ModelOverride string
	ThinkingLevel string
}

type ProviderDraft struct {
	ID            int64
	Name          string
	BaseURL       string
	APIKey        string
	Model         string
	ThinkingLevel string
}

func promptToDraft(p model.Prompt) PromptDraft {
	return PromptDraft{
		ID: p.ID, Agent: p.Agent, Name: p.Name, Icon: p.Icon, Instruction: p.Instruction,
		ProviderID: p.ProviderID, ModelOverride: p.ModelOverride, ThinkingLevel: p.ThinkingLevel,
	}
}

func draftToPrompt(d PromptDraft) model.Prompt {
	return model.Prompt{
		ID: d.ID, Agent: model.NormalizeAgent(d.Agent), Name: strings.TrimSpace(d.Name), Icon: d.Icon,
		Instruction: d.Instruction, ProviderID: d.ProviderID, ModelOverride: strings.TrimSpace(d.ModelOverride),
		ThinkingLevel: d.ThinkingLevel,
	}
}

func providerToDraft(p model.Provider) ProviderDraft {
	return ProviderDraft{
		ID: p.ID, Name: p.Name, BaseURL: p.BaseURL, APIKey: p.APIKey, Model: p.Model, ThinkingLevel: p.ThinkingLevel,
	}
}

func draftToProvider(d ProviderDraft) model.Provider {
	return model.Provider{
		ID: d.ID, Name: strings.TrimSpace(d.Name), BaseURL: strings.TrimSpace(d.BaseURL),
		APIKey: strings.TrimSpace(d.APIKey), Model: strings.TrimSpace(d.Model), ThinkingLevel: d.ThinkingLevel,
	}
}

func (c *Controller) promptProviderIDLocked() int64 {
	if c.promptDraft == nil {
		return 0
	}
	if id := c.promptDraft.ProviderID; id != 0 {
		return id
	}
	if len(c.providers) > 0 {
		return c.providers[0].ID
	}
	return 0
}

func (c *Controller) promptDirtyLocked() bool {
	if c.promptDraft == nil {
		return false
	}
	d := draftToPrompt(*c.promptDraft)
	if c.promptOriginal == nil {
		return d.Agent != "" || d.Name != "" || d.Icon != "" || d.Instruction != "" || d.ProviderID != 0 || d.ModelOverride != "" || d.ThinkingLevel != ""
	}
	o := *c.promptOriginal
	return d.Agent != o.Agent || d.Name != o.Name || d.Icon != o.Icon || d.Instruction != o.Instruction ||
		d.ProviderID != o.ProviderID || d.ModelOverride != o.ModelOverride || d.ThinkingLevel != o.ThinkingLevel
}

func (c *Controller) providerDirtyLocked() bool {
	if c.providerDraft == nil {
		return false
	}
	d := draftToProvider(*c.providerDraft)
	if c.providerOriginal == nil {
		return d.Name != "" || d.BaseURL != "" || d.APIKey != "" || d.Model != "" || d.ThinkingLevel != ""
	}
	o := *c.providerOriginal
	return d.Name != o.Name || d.BaseURL != o.BaseURL || d.APIKey != o.APIKey || d.Model != o.Model || d.ThinkingLevel != o.ThinkingLevel
}

func (c *Controller) NewPromptDraft() {
	c.mu.Lock()
	c.promptDraft = &PromptDraft{}
	c.promptOriginal = nil
	c.promptErr = ""
	c.promptModelsSeq++
	c.promptModelsErr = ""
	c.promptModelsBusy = false
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) EditPromptDraft(id int64) bool {
	c.mu.Lock()
	for i := range c.prompts {
		if c.prompts[i].ID == id {
			d := promptToDraft(c.prompts[i])
			o := c.prompts[i]
			c.promptDraft = &d
			c.promptOriginal = &o
			c.promptErr = ""
			c.promptModelsSeq++
			c.promptModelsErr = ""
			c.promptModelsBusy = false
			c.mu.Unlock()
			c.notify()
			return true
		}
	}
	c.mu.Unlock()
	return false
}

func (c *Controller) SetPromptDraft(d PromptDraft) {
	c.mu.Lock()
	providerChanged := c.promptDraft != nil && c.promptDraft.ProviderID != d.ProviderID
	c.promptDraft = &d
	c.promptErr = ""
	if providerChanged {
		c.promptModelsSeq++
		c.promptModelsErr = ""
		c.promptModelsBusy = false
	}
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) CancelPromptDraft() {
	c.mu.Lock()
	c.promptDraft = nil
	c.promptOriginal = nil
	c.promptErr = ""
	c.promptModelsSeq++
	c.promptModelsErr = ""
	c.promptModelsBusy = false
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) SavePromptDraft() error {
	c.mu.Lock()
	if c.promptDraft == nil {
		c.mu.Unlock()
		return nil
	}
	p := draftToPrompt(*c.promptDraft)
	if p.Agent == "" {
		p.Agent = c.promptAgentForSaveLocked(p)
	}
	if p.ProviderID == 0 && len(c.providers) > 0 {
		p.ProviderID = c.providers[0].ID
	}
	var err error
	switch {
	case !model.ValidAgent(p.Agent):
		err = ErrInvalidAgent
	case p.Name == "":
		err = ErrInvalidPrompt
	}
	if err != nil {
		c.promptErr = err.Error()
		c.mu.Unlock()
		c.notify()
		return err
	}
	c.mu.Unlock()

	if p.ID == 0 {
		err = c.store.CreatePrompt(c.ctx, &p)
	} else {
		err = c.store.UpdatePrompt(c.ctx, p)
	}
	if err != nil {
		c.mu.Lock()
		c.promptErr = err.Error()
		c.mu.Unlock()
		c.notify()
		return err
	}
	if err := c.reloadLibrary(); err != nil {
		return err
	}
	c.mu.Lock()
	d := promptToDraft(p)
	o := p
	c.promptDraft = &d
	c.promptOriginal = &o
	c.promptErr = ""
	c.mu.Unlock()
	c.notify()
	return nil
}

func (c *Controller) promptAgentForSaveLocked(p model.Prompt) string {
	used := make(map[string]bool, len(c.prompts))
	for _, existing := range c.prompts {
		if existing.ID == p.ID {
			if existing.Agent != "" {
				return existing.Agent
			}
			continue
		}
		used[model.NormalizeAgent(existing.Agent)] = true
	}
	base := promptAgentSlug(p.Name)
	candidate := base
	for i := 2; used[candidate]; i++ {
		suffix := "-" + strconv.Itoa(i)
		trimmed := base
		if len(trimmed) > 64-len(suffix) {
			trimmed = strings.TrimRight(trimmed[:64-len(suffix)], "-")
		}
		candidate = trimmed + suffix
	}
	return candidate
}

func promptAgentSlug(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		case b.Len() > 0 && !dash:
			b.WriteByte('-')
			dash = true
		}
	}
	slug := strings.Trim(b.String(), "-")
	if len(slug) > 64 {
		slug = strings.TrimRight(slug[:64], "-")
	}
	if slug == "" {
		return "prompt"
	}
	return slug
}

func (c *Controller) DeletePrompt(id int64) error {
	if err := c.store.DeletePrompt(c.ctx, id); err != nil {
		return err
	}
	if err := c.reloadLibrary(); err != nil {
		return err
	}
	c.mu.Lock()
	if c.promptDraft != nil && c.promptDraft.ID == id {
		c.promptDraft = nil
		c.promptOriginal = nil
	}
	if c.chat.PromptID == id {
		c.chat.PromptID = 0
		c.prompt = model.Prompt{}
	}
	c.mu.Unlock()
	c.notify()
	return nil
}

func (c *Controller) MovePrompt(id int64, delta int) error {
	if err := c.store.MovePrompt(c.ctx, id, delta); err != nil {
		return err
	}
	if err := c.reloadLibrary(); err != nil {
		return err
	}
	c.notify()
	return nil
}

func (c *Controller) LeaveConfirm() tool.ConfirmRequest {
	return tool.ConfirmRequest{
		Title:        locales.LlmLeaveTitle(),
		Message:      locales.LlmLeaveMessage(),
		ConfirmLabel: locales.LlmLeaveConfirm(),
		Danger:       true,
	}
}

func (c *Controller) PromptError() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.promptErr
}

func (c *Controller) ProviderError() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.providerErr
}

func (c *Controller) agentTaken(err error) bool {
	return errors.Is(err, store.ErrAgentTaken)
}
