package controller

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/tools/llm/ai"
	"my-tools/tools/llm/model"
	"my-tools/tools/llm/store"
)

var (
	ErrAgentUnknown   = errors.New("llm: agent not found")
	ErrPromptNotFound = errors.New("llm: prompt not found")
	ErrDirty          = errors.New("llm: unsaved changes")
	ErrNoChat         = errors.New("llm: no active chat")
	ErrStreaming      = errors.New("llm: stream in progress")
)

type Streamer interface {
	Stream(ctx context.Context, req ai.Request, onDelta func(ai.Delta)) error
	Models(ctx context.Context, baseURL, apiKey string) ([]string, error)
	CloseIdleConnections()
}

type Page string

const (
	PageChats     Page = "chats"
	PagePrompts   Page = "prompts"
	PageProviders Page = "providers"
)

type Notice struct {
	Kind   string
	Detail string
}

type Navigation struct {
	Revision int
	Page     Page
	ChatID   int64
	Notice   Notice
}

type Snapshot struct {
	Providers         []model.Provider
	Prompts           []model.Prompt
	Chats             []model.Chat
	ChatsHasMore      bool
	Chat              model.Chat
	Prompt            model.Prompt
	Provider          model.Provider
	Messages          []model.Message
	Composer          string
	Streaming         bool
	Missing           string
	Error             string
	Notice            Notice
	Nav               Navigation
	Models            []string
	ModelsError       string
	ModelsBusy        bool
	PromptDraft       *PromptDraft
	ProviderDraft     *ProviderDraft
	PromptError       string
	ProviderError     string
	PromptModels      []string
	PromptModelsError string
	PromptModelsBusy  bool
}

type Controller struct {
	ctx      context.Context
	store    *store.Store
	settings *appsettings.Controller
	streamer Streamer

	mu           sync.Mutex
	providers    []model.Provider
	prompts      []model.Prompt
	chats        []model.Chat
	chatsKeyword string
	chatsLimit   int
	chatsHasMore bool
	chat         model.Chat
	prompt       model.Prompt
	provider     model.Provider
	messages     []model.Message
	composer     string
	streaming    bool
	missing      string
	lastErr      string
	notice       Notice
	nav          Navigation
	generation   int
	cancel       context.CancelFunc
	wg           sync.WaitGroup
	closed       bool
	watchers     map[int]func()
	nextWatch    int
	unwatchSet   func()
	mainChatID   int64
	models       []string
	modelsErr    string
	modelsBusy   bool
	modelsSeq    int

	promptModelsErr  string
	promptModelsBusy bool
	promptModelsSeq  int

	promptDraft      *PromptDraft
	promptOriginal   *model.Prompt
	promptErr        string
	providerDraft    *ProviderDraft
	providerOriginal *model.Provider
	providerErr      string
}

func New(ctx context.Context, st *store.Store, settings *appsettings.Controller, streamer Streamer) (*Controller, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if streamer == nil {
		streamer = ai.NewClient()
	}
	c := &Controller{
		ctx:      ctx,
		store:    st,
		settings: settings,
		streamer: streamer,
		watchers: map[int]func(){},
	}
	if err := c.reloadLibrary(); err != nil {
		return nil, err
	}
	if err := c.reloadChats(""); err != nil {
		return nil, err
	}
	if settings != nil {
		c.unwatchSet = settings.Watch(c.notify)
	}
	return c, nil
}

func (c *Controller) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	cancel := c.cancel
	c.cancel = nil
	c.streaming = false
	c.generation++
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	c.wg.Wait()
	if c.unwatchSet != nil {
		c.unwatchSet()
		c.unwatchSet = nil
	}
	c.streamer.CloseIdleConnections()
	return nil
}

func (c *Controller) notify() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	fns := make([]func(), 0, len(c.watchers))
	for _, fn := range c.watchers {
		fns = append(fns, fn)
	}
	c.mu.Unlock()
	for _, fn := range fns {
		fn()
	}
}

func (c *Controller) Subscribe(fn func()) func() {
	if fn == nil {
		return func() {}
	}
	c.mu.Lock()
	c.nextWatch++
	id := c.nextWatch
	c.watchers[id] = fn
	c.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			c.mu.Lock()
			delete(c.watchers, id)
			c.mu.Unlock()
		})
	}
}

func (c *Controller) Dirty() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.promptDirtyLocked() || c.providerDirtyLocked()
}

func (c *Controller) Settings() Settings {
	if c.settings == nil {
		return DefaultSettings()
	}
	settings, err := ParseSettings(c.settings.ToolSettings(ToolID))
	if err != nil {
		return DefaultSettings()
	}
	return settings
}

func (c *Controller) Snapshot() Snapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := Snapshot{
		Providers:         append([]model.Provider(nil), c.providers...),
		Prompts:           append([]model.Prompt(nil), c.prompts...),
		Chats:             append([]model.Chat(nil), c.chats...),
		ChatsHasMore:      c.chatsHasMore,
		Chat:              c.chat,
		Prompt:            c.prompt,
		Provider:          c.provider,
		Messages:          append([]model.Message(nil), c.messages...),
		Composer:          c.composer,
		Streaming:         c.streaming,
		Missing:           c.missing,
		Error:             c.lastErr,
		Notice:            c.notice,
		Nav:               c.nav,
		Models:            append([]string(nil), c.models...),
		ModelsError:       c.modelsErr,
		ModelsBusy:        c.modelsBusy,
		PromptError:       c.promptErr,
		ProviderError:     c.providerErr,
		PromptModelsError: c.promptModelsErr,
		PromptModelsBusy:  c.promptModelsBusy,
	}
	if c.promptDraft != nil {
		for _, p := range c.providers {
			if p.ID == c.promptProviderIDLocked() {
				out.PromptModels = append([]string(nil), p.Models...)
				break
			}
		}
	}
	if c.promptDraft != nil {
		d := *c.promptDraft
		out.PromptDraft = &d
	}
	if c.providerDraft != nil {
		d := *c.providerDraft
		out.ProviderDraft = &d
	}
	return out
}

func (c *Controller) reloadLibrary() error {
	providers, err := c.store.Providers(c.ctx)
	if err != nil {
		return err
	}
	prompts, err := c.store.Prompts(c.ctx)
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.providers = providers
	c.prompts = prompts
	if c.chat.ID != 0 {
		c.prompt = model.Prompt{}
		for _, p := range c.prompts {
			if p.ID == c.chat.PromptID {
				c.prompt = p
				break
			}
		}
		c.refreshProviderLocked()
	}
	c.mu.Unlock()
	return nil
}

const chatPageSize = 30

func (c *Controller) reloadChats(keyword string) error {
	keyword = strings.TrimSpace(keyword)
	c.mu.Lock()
	if keyword != c.chatsKeyword || c.chatsLimit <= 0 {
		c.chatsKeyword = keyword
		c.chatsLimit = chatPageSize
	}
	limit := c.chatsLimit
	c.mu.Unlock()
	chats, err := c.store.Chats(c.ctx, keyword, limit+1)
	if err != nil {
		return err
	}
	hasMore := len(chats) > limit
	if hasMore {
		chats = chats[:limit]
	}
	c.mu.Lock()
	if keyword == c.chatsKeyword && limit == c.chatsLimit {
		c.chats = chats
		c.chatsHasMore = hasMore
	}
	c.mu.Unlock()
	return nil
}

func (c *Controller) Prompts() []model.Prompt {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]model.Prompt(nil), c.prompts...)
}

func (c *Controller) FindAgent(agent string) (model.Prompt, bool) {
	agent = model.NormalizeAgent(agent)
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, p := range c.prompts {
		if strings.EqualFold(p.Agent, agent) {
			return p, true
		}
	}
	return model.Prompt{}, false
}

func (c *Controller) FindProvider(id int64) (model.Provider, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, p := range c.providers {
		if p.ID == id {
			return p, true
		}
	}
	return model.Provider{}, false
}

func (c *Controller) RequestChats(chatID int64) {
	c.mu.Lock()
	c.notice = Notice{}
	c.nav = Navigation{Revision: c.nav.Revision + 1, Page: PageChats, ChatID: chatID}
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) RequestPrompts(notice Notice) {
	c.mu.Lock()
	c.notice = notice
	c.nav = Navigation{Revision: c.nav.Revision + 1, Page: PagePrompts, Notice: notice}
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) ClearNotice() {
	c.mu.Lock()
	c.notice = Notice{}
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) RequestProviders() {
	c.mu.Lock()
	c.notice = Notice{}
	c.nav = Navigation{Revision: c.nav.Revision + 1, Page: PageProviders}
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) SetPinChat(pin bool) error {
	if c.settings == nil {
		return nil
	}
	settings := c.Settings()
	settings.PinChat = pin
	raw, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	return c.settings.SetToolSettings(ToolID, raw, SettingsModel{}.Normalize)
}
