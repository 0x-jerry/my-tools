package controller

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"my-tools/tools/llm/model"
)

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
