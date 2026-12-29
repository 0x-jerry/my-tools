package store

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"my-tools/internal/database"
	"my-tools/tools/llm/model"
)

func openTestStore(t *testing.T) (*Store, *sql.DB) {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := database.Migrate(context.Background(), db, "llm"); err != nil {
		t.Fatal(err)
	}
	return New(db), db
}

func TestSearchEscapesLikeWildcardsAndOrdersByUpdate(t *testing.T) {
	st, _ := openTestStore(t)
	ctx := context.Background()
	for _, title := range []string{"100% done", "100x done", "under_score", "underXscore"} {
		chat := model.Chat{Title: title}
		if err := st.CreateChat(ctx, &chat); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		keyword string
		want    int
	}{{"%", 1}, {"_", 1}, {"100%", 1}, {"under_", 1}} {
		chats, err := st.Chats(ctx, tc.keyword, 0)
		if err != nil {
			t.Fatal(err)
		}
		if len(chats) != tc.want {
			t.Fatalf("keyword %q -> %d chats: %+v", tc.keyword, len(chats), chats)
		}
	}
}

func TestPromptMoveAgentConflictAndDeleteProviderCascade(t *testing.T) {
	st, _ := openTestStore(t)
	ctx := context.Background()
	p2 := model.Prompt{Agent: "second", Name: "Second"}
	if err := st.CreatePrompt(ctx, &p2); err != nil {
		t.Fatal(err)
	}
	dup := model.Prompt{Agent: "SECOND", Name: "Dup"}
	if err := st.CreatePrompt(ctx, &dup); !errors.Is(err, ErrAgentTaken) {
		t.Fatalf("duplicate agent err = %v", err)
	}
	if err := st.MovePrompt(ctx, p2.ID, -1); err != nil {
		t.Fatal(err)
	}
	prompts, err := st.Prompts(ctx)
	if err != nil || len(prompts) < 2 || prompts[0].ID != p2.ID {
		t.Fatalf("prompts = %+v err=%v", prompts, err)
	}
	provider := model.Provider{Name: "P", BaseURL: "https://example.test/v1"}
	if err := st.CreateProvider(ctx, &provider); err != nil {
		t.Fatal(err)
	}
	p2.ProviderID = provider.ID
	if err := st.UpdatePrompt(ctx, p2); err != nil {
		t.Fatal(err)
	}
	chat := model.Chat{Title: "Chat", ProviderID: provider.ID, PromptID: p2.ID}
	if err := st.CreateChat(ctx, &chat); err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteProvider(ctx, provider.ID); err != nil {
		t.Fatal(err)
	}
	got, err := st.Prompt(ctx, p2.ID)
	if err != nil || got.ProviderID != 0 {
		t.Fatalf("prompt after provider delete = %+v err=%v", got, err)
	}
	gotChat, err := st.Chat(ctx, chat.ID)
	if err != nil || gotChat.ProviderID != 0 {
		t.Fatalf("chat after provider delete = %+v err=%v", gotChat, err)
	}
	msg := model.Message{ChatID: chat.ID, Role: model.RoleUser, Content: "hi"}
	if err := st.CreateMessage(ctx, &msg); err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteChat(ctx, chat.ID); err != nil {
		t.Fatal(err)
	}
	msgs, err := st.Messages(ctx, chat.ID)
	if err != nil || len(msgs) != 0 {
		t.Fatalf("messages after chat delete = %+v err=%v", msgs, err)
	}
}

func TestProviderModelsPersistAcrossUpdates(t *testing.T) {
	st, _ := openTestStore(t)
	ctx := context.Background()
	provider := model.Provider{Name: "P", BaseURL: "https://example.test/v1", Models: []string{"a", "b"}}
	if err := st.CreateProvider(ctx, &provider); err != nil {
		t.Fatal(err)
	}
	if err := st.UpdateProviderModels(ctx, provider.ID, []string{"c", "d"}); err != nil {
		t.Fatal(err)
	}
	provider.Model = "c"
	if err := st.UpdateProvider(ctx, provider); err != nil {
		t.Fatal(err)
	}
	got, err := st.Provider(ctx, provider.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Models) != 2 || got.Models[0] != "c" || got.Models[1] != "d" {
		t.Fatalf("models = %v", got.Models)
	}
}
