package chat

import (
	"testing"

	"my-tools/tools/llm/controller"
	"my-tools/tools/llm/model"
)

func TestChatHeaderUsesPrompt(t *testing.T) {
	snap := controller.Snapshot{
		Prompt:   model.Prompt{ID: 1, Name: "Explain", Agent: "explain", Icon: "book"},
		Provider: model.Provider{ID: 1, Name: "OpenAI"},
	}
	meta, icon := chatHeader(snap)
	if meta != "Explain" || icon != "book" {
		t.Fatalf("header = %q %q", meta, icon)
	}
	snap.Prompt.Name = ""
	snap.Prompt.Icon = "missing"
	meta, icon = chatHeader(snap)
	if meta != "explain" || icon != "sparkles" {
		t.Fatalf("fallback header = %q %q", meta, icon)
	}
}

func TestChatHeaderFallsBackToProvider(t *testing.T) {
	snap := controller.Snapshot{Provider: model.Provider{ID: 1, Name: "OpenAI", Model: "gpt"}}
	meta, icon := chatHeader(snap)
	if meta != "OpenAI · gpt" || icon != "chat" {
		t.Fatalf("header = %q %q", meta, icon)
	}
}
