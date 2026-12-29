package model

type Provider struct {
	ID            int64
	Name          string
	BaseURL       string
	APIKey        string
	Model         string
	ThinkingLevel string
	CreatedAt     int64
	UpdatedAt     int64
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

type Chat struct {
	ID         int64
	Title      string
	PromptID   int64
	ProviderID int64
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
