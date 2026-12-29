package model

import (
	"slices"
	"strings"
)

type Provider struct {
	ID            int64
	Name          string
	BaseURL       string
	APIKey        string
	Model         string
	Models        []string
	ThinkingLevel string
	CreatedAt     int64
	UpdatedAt     int64
}

func (p Provider) Equal(q Provider) bool {
	return p.ID == q.ID && p.Name == q.Name && p.BaseURL == q.BaseURL && p.APIKey == q.APIKey &&
		p.Model == q.Model && slices.Equal(p.Models, q.Models) && p.ThinkingLevel == q.ThinkingLevel &&
		p.CreatedAt == q.CreatedAt && p.UpdatedAt == q.UpdatedAt
}

type Prompt struct {
	ID            int64
	Agent         string
	Name          string
	Icon          string
	Instruction   string
	ProviderID    int64
	ModelOverride string
	ThinkingLevel string
	SortOrder     int
	CreatedAt     int64
	UpdatedAt     int64
}

func (p Prompt) DisplayName() string {
	if name := strings.TrimSpace(p.Name); name != "" {
		return name
	}
	return p.Agent
}

type Chat struct {
	ID         int64
	Title      string
	PromptID   int64
	ProviderID int64
	Model      string
	CreatedAt  int64
	UpdatedAt  int64
}

const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
)

type Message struct {
	ID        int64
	ChatID    int64
	Role      string
	Content   string
	Reasoning string
	CreatedAt int64
}
