package controller

import (
	"strings"

	"my-tools/tools/llm/model"
)

func (c *Controller) stopLocked() {
	if c.cancel != nil {
		c.cancel()
		c.cancel = nil
	}
	c.streaming = false
	c.generation++
}

func (c *Controller) resetActiveLocked() {
	c.chat = model.Chat{}
	c.prompt = model.Prompt{}
	c.provider = model.Provider{}
	c.messages = nil
	c.composer = ""
	c.streaming = false
	c.missing = ""
	c.lastErr = ""
	c.notice = Notice{}
	c.cancel = nil
}

func (c *Controller) discardEmptyLocked(exceptID int64) {
	if c.chat.ID == 0 || c.streaming || len(c.messages) > 0 || strings.TrimSpace(c.composer) != "" {
		return
	}
	if c.chat.ID == exceptID || c.chat.ID == c.mainChatID {
		return
	}
	_ = c.store.DeleteChat(c.ctx, c.chat.ID)
	c.resetActiveLocked()
}

func (c *Controller) applyMissingLocked() {
	if c.provider.ID == 0 {
		c.missing = "provider"
		return
	}
	if strings.TrimSpace(c.provider.APIKey) == "" {
		c.missing = "key"
		return
	}
	c.missing = ""
}

func (c *Controller) refreshProviderLocked() {
	id := c.chat.ProviderID
	if id == 0 {
		id = c.prompt.ProviderID
	}
	for i := range c.providers {
		if c.providers[i].ID == id {
			c.provider = c.providers[i]
			c.applyMissingLocked()
			return
		}
	}
	c.provider = model.Provider{}
	c.applyMissingLocked()
}

func (c *Controller) NewChat(title string, promptID int64) (int64, error) {
	title = strings.TrimSpace(title)
	c.mu.Lock()
	c.stopLocked()
	c.discardEmptyLocked(0)
	var prompt model.Prompt
	if promptID != 0 {
		found := false
		for i := range c.prompts {
			if c.prompts[i].ID == promptID {
				prompt = c.prompts[i]
				found = true
				break
			}
		}
		if !found {
			c.mu.Unlock()
			return 0, ErrPromptNotFound
		}
	}
	providerID := prompt.ProviderID
	if providerID == 0 && len(c.providers) > 0 {
		providerID = c.providers[0].ID
	}
	chat := model.Chat{Title: title, PromptID: prompt.ID, ProviderID: providerID}
	if err := c.store.CreateChat(c.ctx, &chat); err != nil {
		c.mu.Unlock()
		return 0, err
	}
	c.generation++
	c.chat = chat
	c.prompt = prompt
	c.provider = model.Provider{}
	c.messages = nil
	c.composer = ""
	c.lastErr = ""
	c.notice = Notice{}
	c.missing = ""
	c.refreshProviderLocked()
	c.mu.Unlock()
	_ = c.reloadChats("")
	c.notify()
	return chat.ID, nil
}

func (c *Controller) OpenAgent(agent, text string) (int64, error) {
	prompt, ok := c.FindAgent(agent)
	if !ok {
		return 0, ErrAgentUnknown
	}
	c.mu.Lock()
	c.stopLocked()
	c.discardEmptyLocked(0)
	chat := model.Chat{Title: model.ChatTitle(prompt, text), PromptID: prompt.ID, ProviderID: prompt.ProviderID}
	if err := c.store.CreateChat(c.ctx, &chat); err != nil {
		c.mu.Unlock()
		return 0, err
	}
	c.generation++
	c.chat = chat
	c.prompt = prompt
	c.provider = model.Provider{}
	c.messages = nil
	c.composer = ""
	c.lastErr = ""
	c.notice = Notice{}
	c.missing = ""
	c.refreshProviderLocked()
	missing := c.missing
	if missing != "" && strings.TrimSpace(text) != "" {
		c.composer = text
		c.notice = Notice{Kind: missing}
	}
	c.mu.Unlock()
	_ = c.reloadChats("")
	if missing == "" && strings.TrimSpace(text) != "" {
		if err := c.Send(text); err != nil {
			c.mu.Lock()
			c.composer = text
			c.mu.Unlock()
		}
	}
	c.notify()
	return chat.ID, nil
}

func (c *Controller) OpenChat(id int64) bool {
	c.mu.Lock()
	if c.chat.ID == id && c.streaming {
		c.mu.Unlock()
		return true
	}
	c.stopLocked()
	c.discardEmptyLocked(id)
	chat, err := c.store.Chat(c.ctx, id)
	if err != nil {
		c.mu.Unlock()
		return false
	}
	messages, err := c.store.Messages(c.ctx, id)
	if err != nil {
		c.mu.Unlock()
		return false
	}
	c.generation++
	c.chat = chat
	c.messages = messages
	c.prompt = model.Prompt{}
	for _, p := range c.prompts {
		if p.ID == chat.PromptID {
			c.prompt = p
			break
		}
	}
	c.provider = model.Provider{}
	c.refreshProviderLocked()
	c.composer = ""
	c.lastErr = ""
	c.notice = Notice{}
	c.mu.Unlock()
	c.notify()
	return true
}

func (c *Controller) SearchChats(keyword string) error {
	if err := c.reloadChats(keyword); err != nil {
		return err
	}
	c.notify()
	return nil
}

func (c *Controller) LoadMoreChats() error {
	c.mu.Lock()
	if c.closed || !c.chatsHasMore {
		c.mu.Unlock()
		return nil
	}
	keyword := c.chatsKeyword
	c.chatsLimit += chatPageSize
	c.mu.Unlock()
	if err := c.reloadChats(keyword); err != nil {
		c.mu.Lock()
		c.chatsLimit -= chatPageSize
		c.mu.Unlock()
		return err
	}
	c.notify()
	return nil
}

func (c *Controller) RenameChat(id int64, title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil
	}
	if err := c.store.RenameChat(c.ctx, id, title); err != nil {
		return err
	}
	c.mu.Lock()
	if c.chat.ID == id {
		c.chat.Title = title
	}
	c.mu.Unlock()
	_ = c.reloadChats("")
	c.notify()
	return nil
}

func (c *Controller) DeleteChat(id int64) error {
	c.mu.Lock()
	if c.chat.ID == id {
		c.stopLocked()
	}
	c.mu.Unlock()
	if err := c.store.DeleteChat(c.ctx, id); err != nil {
		return err
	}
	c.mu.Lock()
	if c.chat.ID == id {
		c.resetActiveLocked()
		c.generation++
	}
	c.mu.Unlock()
	_ = c.reloadChats("")
	c.notify()
	return nil
}

func (c *Controller) SetComposer(text string) {
	c.mu.Lock()
	c.composer = text
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) SetChatProviderModel(providerID int64, modelName string) error {
	modelName = strings.TrimSpace(modelName)
	c.mu.Lock()
	if c.closed || c.chat.ID == 0 {
		c.mu.Unlock()
		return ErrNoChat
	}
	if c.chat.ProviderID == providerID && c.chat.Model == modelName {
		c.mu.Unlock()
		return nil
	}
	id := c.chat.ID
	c.mu.Unlock()
	if err := c.store.SetChatProviderModel(c.ctx, id, providerID, modelName); err != nil {
		c.mu.Lock()
		c.lastErr = err.Error()
		c.mu.Unlock()
		c.notify()
		return err
	}
	c.mu.Lock()
	if c.chat.ID == id {
		c.chat.ProviderID = providerID
		c.chat.Model = modelName
		c.refreshProviderLocked()
		if c.notice.Kind == "provider" || c.notice.Kind == "key" {
			c.notice = Notice{}
		}
	}
	c.mu.Unlock()
	c.notify()
	return nil
}

func (c *Controller) SetMainChat(id int64) {
	c.mu.Lock()
	c.mainChatID = id
	c.mu.Unlock()
}

func (c *Controller) ClearMainChat(id int64) {
	c.mu.Lock()
	if c.mainChatID == id {
		c.mainChatID = 0
	}
	c.mu.Unlock()
}

func (c *Controller) DismissFloating(chatID int64) {
	c.mu.Lock()
	if c.chat.ID != chatID || c.mainChatID == chatID {
		c.mu.Unlock()
		return
	}
	c.mu.Unlock()
	c.Stop()
	c.mu.Lock()
	if c.chat.ID == chatID && len(c.messages) == 0 && strings.TrimSpace(c.composer) == "" {
		_ = c.store.DeleteChat(c.ctx, c.chat.ID)
		c.resetActiveLocked()
		c.generation++
	}
	c.mu.Unlock()
	_ = c.reloadChats("")
	c.notify()
}
