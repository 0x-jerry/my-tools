package controller

import (
	"context"
	"errors"
	"strings"
	"time"

	"my-tools/tools/llm/ai"
	"my-tools/tools/llm/model"
)

func apiMessages(instruction string, messages []model.Message) []model.Message {
	out := make([]model.Message, 0, len(messages)+1)
	if strings.TrimSpace(instruction) != "" {
		out = append(out, model.Message{Role: "system", Content: instruction})
	}
	for i, m := range messages {
		if i == len(messages)-1 && m.Role == model.RoleAssistant {
			continue
		}
		out = append(out, m)
	}
	return out
}

func modelFor(chat model.Chat, prompt model.Prompt, provider model.Provider) string {
	if strings.TrimSpace(chat.Model) != "" {
		return chat.Model
	}
	if strings.TrimSpace(prompt.ModelOverride) != "" {
		return prompt.ModelOverride
	}
	return provider.Model
}

func thinkingFor(prompt model.Prompt, provider model.Provider) string {
	if prompt.ThinkingLevel != "" {
		return prompt.ThinkingLevel
	}
	return provider.ThinkingLevel
}

func (c *Controller) Send(text string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	c.mu.Lock()
	if c.closed || c.chat.ID == 0 {
		c.mu.Unlock()
		return ErrNoChat
	}
	if c.streaming {
		c.mu.Unlock()
		return ErrStreaming
	}
	c.refreshProviderLocked()
	if c.missing != "" {
		c.notice = Notice{Kind: c.missing}
		c.mu.Unlock()
		c.notify()
		return nil
	}
	msg := model.Message{ChatID: c.chat.ID, Role: model.RoleUser, Content: text}
	if err := c.store.CreateMessage(c.ctx, &msg); err != nil {
		c.lastErr = err.Error()
		c.mu.Unlock()
		c.notify()
		return err
	}
	c.messages = append(c.messages, msg)
	c.composer = ""
	c.lastErr = ""
	c.notice = Notice{}
	c.mu.Unlock()
	if err := c.startResponse(); err != nil {
		return err
	}
	c.notify()
	return nil
}

func (c *Controller) startResponse() error {
	c.mu.Lock()
	if c.closed || c.chat.ID == 0 {
		c.mu.Unlock()
		return ErrNoChat
	}
	if c.streaming {
		c.mu.Unlock()
		return ErrStreaming
	}
	c.refreshProviderLocked()
	if c.missing != "" {
		c.notice = Notice{Kind: c.missing}
		c.mu.Unlock()
		c.notify()
		return nil
	}
	assistant := model.Message{ChatID: c.chat.ID, Role: model.RoleAssistant}
	if err := c.store.CreateMessage(c.ctx, &assistant); err != nil {
		c.lastErr = err.Error()
		c.mu.Unlock()
		c.notify()
		return err
	}
	c.messages = append(c.messages, assistant)
	c.generation++
	gen := c.generation
	ctx, cancel := context.WithCancel(c.ctx)
	c.cancel = cancel
	c.streaming = true
	provider := c.provider
	request := ai.Request{
		BaseURL:       provider.BaseURL,
		APIKey:        provider.APIKey,
		Model:         modelFor(c.chat, c.prompt, provider),
		ThinkingLevel: thinkingFor(c.prompt, provider),
		Messages:      apiMessages(c.prompt.Instruction, c.messages),
	}
	chatID, assistantID := c.chat.ID, assistant.ID
	c.wg.Add(1)
	c.mu.Unlock()
	go c.stream(ctx, gen, chatID, assistantID, request)
	c.notify()
	return nil
}

func (c *Controller) stream(ctx context.Context, gen int, chatID, assistantID int64, req ai.Request) {
	defer c.wg.Done()
	var content, reasoning strings.Builder
	lastFlush := time.Now()
	flush := func() {
		if err := c.store.UpdateMessage(context.Background(), assistantID, content.String(), reasoning.String()); err != nil {
			c.mu.Lock()
			if !c.closed && gen == c.generation {
				c.lastErr = err.Error()
			}
			c.mu.Unlock()
		}
	}
	err := c.streamer.Stream(ctx, req, func(d ai.Delta) {
		content.WriteString(d.Content)
		reasoning.WriteString(d.Reasoning)
		if time.Since(lastFlush) > 250*time.Millisecond {
			lastFlush = time.Now()
			flush()
		}
		text, thought := content.String(), reasoning.String()
		c.mu.Lock()
		if !c.closed && gen == c.generation && len(c.messages) > 0 {
			last := &c.messages[len(c.messages)-1]
			last.Content = text
			last.Reasoning = thought
		}
		c.mu.Unlock()
		c.notify()
	})
	flush()
	c.mu.Lock()
	if !c.closed && gen == c.generation {
		c.streaming = false
		c.cancel = nil
		if err != nil && !errors.Is(err, context.Canceled) {
			c.lastErr = err.Error()
		}
	}
	c.mu.Unlock()
	_ = c.store.TouchChat(context.Background(), chatID)
	_ = c.reloadChats("")
	c.notify()
}

func (c *Controller) Stop() {
	c.mu.Lock()
	if c.streaming {
		if c.cancel != nil {
			c.cancel()
		}
		c.cancel = nil
		c.streaming = false
		c.generation++
	}
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) Regenerate(index int) error {
	c.mu.Lock()
	if c.chat.ID == 0 {
		c.mu.Unlock()
		return ErrNoChat
	}
	if c.streaming {
		c.mu.Unlock()
		return ErrStreaming
	}
	if index < 0 || index >= len(c.messages) {
		c.mu.Unlock()
		return nil
	}
	var base int64
	if index > 0 {
		base = c.messages[index-1].ID
	}
	if err := c.store.DeleteMessagesAfter(c.ctx, c.chat.ID, base); err != nil {
		c.lastErr = err.Error()
		c.mu.Unlock()
		c.notify()
		return err
	}
	c.messages = c.messages[:index]
	c.mu.Unlock()
	if err := c.startResponse(); err != nil {
		return err
	}
	c.notify()
	return nil
}

func (c *Controller) EditMessage(id int64, text string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	c.mu.Lock()
	if c.chat.ID == 0 {
		c.mu.Unlock()
		return ErrNoChat
	}
	if c.streaming {
		c.mu.Unlock()
		return ErrStreaming
	}
	at := -1
	for i := range c.messages {
		if c.messages[i].ID == id {
			at = i
			break
		}
	}
	if at < 0 {
		c.mu.Unlock()
		return nil
	}
	if err := c.store.UpdateMessage(c.ctx, id, text, c.messages[at].Reasoning); err != nil {
		c.lastErr = err.Error()
		c.mu.Unlock()
		c.notify()
		return err
	}
	if err := c.store.DeleteMessagesAfter(c.ctx, c.chat.ID, id); err != nil {
		c.lastErr = err.Error()
		c.mu.Unlock()
		c.notify()
		return err
	}
	c.messages = c.messages[:at+1]
	c.messages[at].Content = text
	c.mu.Unlock()
	if err := c.startResponse(); err != nil {
		return err
	}
	c.notify()
	return nil
}
