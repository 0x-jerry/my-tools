package controller

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"my-tools/internal/database"
	"my-tools/tools/llm/ai"
	"my-tools/tools/llm/model"
	"my-tools/tools/llm/store"
)

type fakeStreamer struct {
	mu       sync.Mutex
	requests []ai.Request
	stream   func(context.Context, ai.Request, func(ai.Delta)) error
	models   []string
}

func (f *fakeStreamer) Stream(ctx context.Context, req ai.Request, onDelta func(ai.Delta)) error {
	f.mu.Lock()
	f.requests = append(f.requests, req)
	fn := f.stream
	f.mu.Unlock()
	if fn != nil {
		return fn(ctx, req, onDelta)
	}
	onDelta(ai.Delta{Content: "answer"})
	return nil
}

func (f *fakeStreamer) Models(context.Context, string, string) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.models...), nil
}

func (f *fakeStreamer) CloseIdleConnections() {}

func (f *fakeStreamer) Requests() []ai.Request {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]ai.Request(nil), f.requests...)
}

func newTestController(t *testing.T, streamer Streamer) (*Controller, *store.Store) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := database.Migrate(ctx, db, ToolID); err != nil {
		t.Fatal(err)
	}
	st := store.New(db)
	ctrl, err := New(ctx, st, nil, streamer)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ctrl.Close() })
	return ctrl, st
}

func waitFor(t *testing.T, c *Controller, cond func(Snapshot) bool) Snapshot {
	t.Helper()
	ch := make(chan struct{}, 1)
	unwatch := c.Subscribe(func() {
		select {
		case ch <- struct{}{}:
		default:
		}
	})
	defer unwatch()
	deadline := time.After(3 * time.Second)
	for {
		snap := c.Snapshot()
		if cond(snap) {
			return snap
		}
		select {
		case <-ch:
		case <-deadline:
			t.Fatalf("condition not met; snapshot=%+v", snap)
		}
	}
}

func TestSettingsDefaultsAndInvalidJSON(t *testing.T) {
	settings, err := ParseSettings(nil)
	if err != nil || settings.PinChat || settings.SendMode != SendModeEnter {
		t.Fatalf("default = %+v err=%v", settings, err)
	}
	if _, err := ParseSettings([]byte(`{"pinChat":"yes"}`)); err == nil {
		t.Fatal("invalid settings accepted")
	}
	raw, err := (SettingsModel{}).Normalize([]byte(`{"pinChat":true,"sendMode":"alt+enter","extra":1}`))
	if err != nil || !strings.Contains(string(raw), `"pinChat":true`) || !strings.Contains(string(raw), `"sendMode":"alt+enter"`) || strings.Contains(string(raw), "extra") {
		t.Fatalf("normalized = %s err=%v", raw, err)
	}
	raw, err = (SettingsModel{}).Normalize([]byte(`{"sendMode":"bogus"}`))
	if err != nil || !strings.Contains(string(raw), `"sendMode":"enter"`) {
		t.Fatalf("invalid send mode = %s err=%v", raw, err)
	}
}

func TestPromptDraftsDirtyValidationAndAgentConflict(t *testing.T) {
	ctrl, _ := newTestController(t, &fakeStreamer{})
	if ctrl.Dirty() {
		t.Fatal("clean controller dirty")
	}
	ctrl.NewPromptDraft()
	if ctrl.Dirty() {
		t.Fatal("empty new draft should be clean")
	}
	ctrl.SetPromptDraft(PromptDraft{Agent: "Bad Agent", Name: "Bad"})
	if err := ctrl.SavePromptDraft(); !errors.Is(err, ErrInvalidAgent) {
		t.Fatalf("invalid agent save = %v", err)
	}
	ctrl.SetPromptDraft(PromptDraft{Agent: "explain", Name: "Duplicate"})
	if err := ctrl.SavePromptDraft(); !errors.Is(err, store.ErrAgentTaken) {
		t.Fatalf("duplicate agent save = %v", err)
	}
	ctrl.SetPromptDraft(PromptDraft{Agent: "summarize", Name: "Summarize", Instruction: "Summarize"})
	if err := ctrl.SavePromptDraft(); err != nil {
		t.Fatal(err)
	}
	if ctrl.Dirty() {
		t.Fatal("saved draft still dirty")
	}
	if _, ok := ctrl.FindAgent("SUMMARIZE"); !ok {
		t.Fatal("case-insensitive agent lookup failed")
	}
	ctrl.CancelPromptDraft()
	if ctrl.Snapshot().PromptDraft != nil {
		t.Fatal("draft not cleared")
	}
	ctrl.NewPromptDraft()
	ctrl.SetPromptDraft(PromptDraft{Name: "Code Review"})
	if err := ctrl.SavePromptDraft(); err != nil {
		t.Fatal(err)
	}
	if _, ok := ctrl.FindAgent("code-review"); !ok {
		t.Fatal("generated agent missing")
	}
}

func TestOpenAgentUnknownAndMissingKeyPrefillsComposer(t *testing.T) {
	ctrl, _ := newTestController(t, &fakeStreamer{})
	if _, err := ctrl.OpenAgent("missing", "text"); !errors.Is(err, ErrAgentUnknown) {
		t.Fatalf("unknown agent = %v", err)
	}
	id, err := ctrl.OpenAgent("explain", "hello")
	if err != nil || id == 0 {
		t.Fatalf("open = %d err=%v", id, err)
	}
	snap := ctrl.Snapshot()
	if snap.Composer != "hello" || snap.Notice.Kind != "key" || snap.Missing != "key" || snap.Streaming {
		t.Fatalf("snapshot = %+v", snap)
	}
}

func TestSendStreamsAndPersistsMessagesWithHistory(t *testing.T) {
	fs := &fakeStreamer{stream: func(_ context.Context, _ ai.Request, onDelta func(ai.Delta)) error {
		onDelta(ai.Delta{Reasoning: "think"})
		onDelta(ai.Delta{Content: "hel"})
		onDelta(ai.Delta{Content: "lo"})
		return nil
	}}
	ctrl, _ := newTestController(t, fs)
	ctrl.EditProviderDraft(1)
	ctrl.SetProviderDraft(ProviderDraft{ID: 1, Name: "OpenAI", BaseURL: "https://api.openai.com/v1", APIKey: "k", Model: "m"})
	if err := ctrl.SaveProviderDraft(); err != nil {
		t.Fatal(err)
	}
	if _, err := ctrl.OpenAgent("explain", "first"); err != nil {
		t.Fatal(err)
	}
	snap := waitFor(t, ctrl, func(s Snapshot) bool {
		return !s.Streaming && len(s.Messages) == 2 && s.Messages[1].Content == "hello"
	})
	if snap.Messages[1].Reasoning != "think" {
		t.Fatalf("reasoning = %q", snap.Messages[1].Reasoning)
	}
	reqs := fs.Requests()
	if len(reqs) != 1 || len(reqs[0].Messages) != 2 || reqs[0].Messages[0].Role != "system" || reqs[0].Messages[1].Content != "first" {
		t.Fatalf("requests = %+v", reqs)
	}
	if err := ctrl.Send("second"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, ctrl, func(s Snapshot) bool { return !s.Streaming && len(s.Messages) == 4 })
	reqs = fs.Requests()
	if len(reqs) != 2 || len(reqs[1].Messages) != 4 || reqs[1].Messages[3].Content != "second" {
		t.Fatalf("second request = %+v", reqs)
	}
}

func TestEditRegenerateStopAndDismissEmptyChat(t *testing.T) {
	block := make(chan struct{})
	started := make(chan struct{}, 1)
	fs := &fakeStreamer{stream: func(ctx context.Context, req ai.Request, onDelta func(ai.Delta)) error {
		if strings.HasSuffix(req.Messages[len(req.Messages)-1].Content, "block") {
			started <- struct{}{}
			<-block
			return context.Canceled
		}
		onDelta(ai.Delta{Content: "ok"})
		return nil
	}}
	ctrl, _ := newTestController(t, fs)
	ctrl.EditProviderDraft(1)
	ctrl.SetProviderDraft(ProviderDraft{ID: 1, Name: "OpenAI", BaseURL: "https://api.openai.com/v1", APIKey: "k", Model: "m"})
	if err := ctrl.SaveProviderDraft(); err != nil {
		t.Fatal(err)
	}
	chatID, err := ctrl.OpenAgent("explain", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := ctrl.Send("block"); err != nil {
		t.Fatal(err)
	}
	<-started
	ctrl.Stop()
	close(block)
	waitFor(t, ctrl, func(s Snapshot) bool { return !s.Streaming })
	if err := ctrl.EditMessage(ctrl.Snapshot().Messages[0].ID, "edited"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, ctrl, func(s Snapshot) bool {
		return !s.Streaming && len(s.Messages) == 2 && s.Messages[0].Content == "edited" && s.Messages[1].Content == "ok"
	})
	if err := ctrl.Regenerate(1); err != nil {
		t.Fatal(err)
	}
	waitFor(t, ctrl, func(s Snapshot) bool {
		return !s.Streaming && len(s.Messages) == 2 && s.Messages[1].Content == "ok"
	})
	emptyID, _ := ctrl.OpenAgent("explain", "")
	ctrl.DismissFloating(emptyID)
	_ = chatID
	chats := ctrl.Snapshot().Chats
	for _, c := range chats {
		if c.ID == emptyID {
			t.Fatal("empty dismissed chat was not deleted")
		}
	}
}

func TestSetChatProviderModelOverridesProviderAndModel(t *testing.T) {
	fs := &fakeStreamer{}
	ctrl, st := newTestController(t, fs)
	ctrl.EditProviderDraft(1)
	ctrl.SetProviderDraft(ProviderDraft{ID: 1, Name: "OpenAI", BaseURL: "https://one.test/v1", APIKey: "k1", Model: "m"})
	if err := ctrl.SaveProviderDraft(); err != nil {
		t.Fatal(err)
	}
	ctrl.CancelProviderDraft()
	ctrl.NewProviderDraft()
	ctrl.SetProviderDraft(ProviderDraft{Name: "Other", BaseURL: "https://two.test/v1", APIKey: "k2", Model: "m2"})
	if err := ctrl.SaveProviderDraft(); err != nil {
		t.Fatal(err)
	}
	ctrl.CancelProviderDraft()
	var otherID int64
	for _, p := range ctrl.Snapshot().Providers {
		if p.Name == "Other" {
			otherID = p.ID
		}
	}
	chatID, err := ctrl.OpenAgent("explain", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := ctrl.SetChatProviderModel(otherID, "m2-alt"); err != nil {
		t.Fatal(err)
	}
	snap := ctrl.Snapshot()
	if snap.Chat.ProviderID != otherID || snap.Chat.Model != "m2-alt" || snap.Provider.ID != otherID {
		t.Fatalf("chat = %+v provider = %+v", snap.Chat, snap.Provider)
	}
	if err := ctrl.Send("hello"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, ctrl, func(s Snapshot) bool { return !s.Streaming && len(s.Messages) == 2 })
	reqs := fs.Requests()
	if len(reqs) != 1 || reqs[0].BaseURL != "https://two.test/v1" || reqs[0].APIKey != "k2" || reqs[0].Model != "m2-alt" {
		t.Fatalf("requests = %+v", reqs)
	}
	stored, err := st.Chat(context.Background(), chatID)
	if err != nil || stored.ProviderID != otherID || stored.Model != "m2-alt" {
		t.Fatalf("stored chat = %+v err=%v", stored, err)
	}
	if _, err := ctrl.OpenAgent("explain", ""); err != nil {
		t.Fatal(err)
	}
	if !ctrl.OpenChat(chatID) || ctrl.Snapshot().Chat.ProviderID != otherID || ctrl.Snapshot().Chat.Model != "m2-alt" {
		t.Fatalf("reopened chat = %+v", ctrl.Snapshot().Chat)
	}
}

func TestRefreshModelsPersistsAndReloadsProviderModels(t *testing.T) {
	streamer := &fakeStreamer{models: []string{"gpt-a", "gpt-b"}}
	ctrl, st := newTestController(t, streamer)
	ctrl.EditProviderDraft(1)
	snap := waitFor(t, ctrl, func(s Snapshot) bool { return s.ProviderDraft != nil && s.ProviderDraft.ID == 1 })
	_ = snap
	ctrl.RefreshModels()
	snap = waitFor(t, ctrl, func(s Snapshot) bool { return !s.ModelsBusy && len(s.Models) == 2 })
	if snap.Models[0] != "gpt-a" || snap.Models[1] != "gpt-b" {
		t.Fatalf("models = %v", snap.Models)
	}
	stored, err := st.Provider(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(stored.Models) != 2 || stored.Models[1] != "gpt-b" {
		t.Fatalf("stored models = %v", stored.Models)
	}
	ctrl.CancelProviderDraft()
	ctrl.EditProviderDraft(1)
	snap = waitFor(t, ctrl, func(s Snapshot) bool { return s.ProviderDraft != nil && len(s.Models) == 2 })
	if snap.Models[0] != "gpt-a" {
		t.Fatalf("reloaded models = %v", snap.Models)
	}
}

func TestRefreshPromptModelsPersistsForSelectedProvider(t *testing.T) {
	streamer := &fakeStreamer{models: []string{"model-x"}}
	ctrl, st := newTestController(t, streamer)
	ctrl.NewPromptDraft()
	ctrl.SetPromptDraft(PromptDraft{Agent: "a", Name: "A", ProviderID: 1})
	ctrl.RefreshPromptModels()
	snap := waitFor(t, ctrl, func(s Snapshot) bool { return !s.PromptModelsBusy && len(s.PromptModels) == 1 })
	if snap.PromptModels[0] != "model-x" {
		t.Fatalf("prompt models = %v", snap.PromptModels)
	}
	stored, err := st.Provider(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(stored.Models) != 1 || stored.Models[0] != "model-x" {
		t.Fatalf("stored models = %v", stored.Models)
	}
}

func TestChatsLoadInPages(t *testing.T) {
	ctrl, st := newTestController(t, &fakeStreamer{})
	ctx := context.Background()
	for i := 1; i <= 70; i++ {
		chat := model.Chat{Title: fmt.Sprintf("Chat %02d", i)}
		if err := st.CreateChat(ctx, &chat); err != nil {
			t.Fatal(err)
		}
	}
	if err := ctrl.SearchChats(""); err != nil {
		t.Fatal(err)
	}
	snap := ctrl.Snapshot()
	if len(snap.Chats) != chatPageSize || !snap.ChatsHasMore {
		t.Fatalf("first page = %d hasMore=%v", len(snap.Chats), snap.ChatsHasMore)
	}
	if err := ctrl.LoadMoreChats(); err != nil {
		t.Fatal(err)
	}
	snap = ctrl.Snapshot()
	if len(snap.Chats) != chatPageSize*2 || !snap.ChatsHasMore {
		t.Fatalf("second page = %d hasMore=%v", len(snap.Chats), snap.ChatsHasMore)
	}
	if err := ctrl.LoadMoreChats(); err != nil {
		t.Fatal(err)
	}
	snap = ctrl.Snapshot()
	if len(snap.Chats) != 70 || snap.ChatsHasMore {
		t.Fatalf("last page = %d hasMore=%v", len(snap.Chats), snap.ChatsHasMore)
	}
	if err := ctrl.LoadMoreChats(); err != nil {
		t.Fatal(err)
	}
	if len(ctrl.Snapshot().Chats) != 70 {
		t.Fatal("load more past end changed chats")
	}
	if err := ctrl.SearchChats("Chat 0"); err != nil {
		t.Fatal(err)
	}
	snap = ctrl.Snapshot()
	if len(snap.Chats) != 9 || snap.ChatsHasMore {
		t.Fatalf("filtered = %d hasMore=%v", len(snap.Chats), snap.ChatsHasMore)
	}
}

func TestNewChatCreatesEmptyActiveChatWithDefaultProvider(t *testing.T) {
	fs := &fakeStreamer{}
	ctrl, _ := newTestController(t, fs)
	ctrl.EditProviderDraft(1)
	ctrl.SetProviderDraft(ProviderDraft{ID: 1, Name: "OpenAI", BaseURL: "https://api.openai.com/v1", APIKey: "k", Model: "m"})
	if err := ctrl.SaveProviderDraft(); err != nil {
		t.Fatal(err)
	}
	if _, err := ctrl.OpenAgent("explain", ""); err != nil {
		t.Fatal(err)
	}
	id, err := ctrl.NewChat("New chat", 0)
	if err != nil || id == 0 {
		t.Fatalf("new chat = %d err=%v", id, err)
	}
	snap := ctrl.Snapshot()
	if snap.Chat.ID != id || snap.Chat.Title != "New chat" || snap.Chat.PromptID != 0 || snap.Chat.ProviderID != 1 || snap.Provider.ID != 1 {
		t.Fatalf("chat = %+v provider = %+v", snap.Chat, snap.Provider)
	}
	if len(snap.Messages) != 0 || snap.Composer != "" || snap.Streaming || snap.Missing != "" {
		t.Fatalf("snapshot = %+v", snap)
	}
	if len(snap.Chats) != 1 || snap.Chats[0].ID != id {
		t.Fatalf("chats = %+v", snap.Chats)
	}
	if err := ctrl.Send("hello"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, ctrl, func(s Snapshot) bool { return !s.Streaming && len(s.Messages) == 2 })
	reqs := fs.Requests()
	if len(reqs) != 1 || len(reqs[0].Messages) != 1 || reqs[0].Messages[0].Content != "hello" || reqs[0].Model != "m" {
		t.Fatalf("requests = %+v", reqs)
	}
}

func TestNewChatWithPromptUsesPromptInstructionAndProvider(t *testing.T) {
	fs := &fakeStreamer{}
	ctrl, _ := newTestController(t, fs)
	ctrl.EditProviderDraft(1)
	ctrl.SetProviderDraft(ProviderDraft{ID: 1, Name: "OpenAI", BaseURL: "https://api.openai.com/v1", APIKey: "k", Model: "m"})
	if err := ctrl.SaveProviderDraft(); err != nil {
		t.Fatal(err)
	}
	if _, err := ctrl.NewChat("Bad prompt", 999); !errors.Is(err, ErrPromptNotFound) {
		t.Fatalf("missing prompt err = %v", err)
	}
	prompt := ctrl.Prompts()[0]
	id, err := ctrl.NewChat("Prompt chat", prompt.ID)
	if err != nil || id == 0 {
		t.Fatalf("new chat = %d err=%v", id, err)
	}
	snap := ctrl.Snapshot()
	if snap.Chat.ID != id || snap.Chat.PromptID != prompt.ID || snap.Prompt.ID != prompt.ID || snap.Provider.ID != prompt.ProviderID {
		t.Fatalf("chat = %+v prompt = %+v provider = %+v", snap.Chat, snap.Prompt, snap.Provider)
	}
	if err := ctrl.Send("hello"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, ctrl, func(s Snapshot) bool { return !s.Streaming && len(s.Messages) == 2 })
	reqs := fs.Requests()
	if len(reqs) != 1 || len(reqs[0].Messages) != 2 || reqs[0].Messages[0].Role != "system" || reqs[0].Messages[0].Content != prompt.Instruction || reqs[0].Messages[1].Content != "hello" {
		t.Fatalf("requests = %+v", reqs)
	}
}
