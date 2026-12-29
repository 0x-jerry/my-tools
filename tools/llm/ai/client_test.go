package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"my-tools/tools/llm/model"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestStreamParsesContentReasoningBlankAndDone(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer key" {
			t.Errorf("unexpected request %s auth=%q", r.URL.Path, r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, ": keepalive\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"reasoning_content\":\"think\"}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"hi\"}}]}\n\n")
		fmt.Fprint(w, "data: not-json\n\n")
		fmt.Fprint(w, "data: {\"error\":{\"message\":\"boom\"}}\n\n")
	}))
	defer server.Close()
	client := NewClient()
	defer client.CloseIdleConnections()
	var deltas []Delta
	err := client.Stream(context.Background(), Request{
		BaseURL: server.URL + "/v1/", APIKey: "key", Model: "m",
		Messages: []model.Message{{Role: "user", Content: "hello"}},
	}, func(d Delta) { deltas = append(deltas, d) })
	if err == nil || err.Error() != "boom" {
		t.Fatalf("err = %v", err)
	}
	if len(deltas) != 2 || deltas[0].Reasoning != "think" || deltas[1].Content != "hi" {
		t.Fatalf("deltas = %+v", deltas)
	}
}

func TestStreamRetriesWithoutEnableThinking(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		if n == 1 {
			if _, ok := payload["enable_thinking"]; !ok {
				t.Error("first request missing enable_thinking")
			}
			http.Error(w, `{"error":{"message":"enable_thinking unsupported"}}`, http.StatusBadRequest)
			return
		}
		if _, ok := payload["enable_thinking"]; ok {
			t.Error("retry kept enable_thinking")
		}
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ok\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer server.Close()
	client := NewClient()
	defer client.CloseIdleConnections()
	var text string
	err := client.Stream(context.Background(), Request{
		BaseURL: server.URL, Model: "m", ThinkingLevel: "high",
	}, func(d Delta) { text += d.Content })
	if err != nil || text != "ok" || calls.Load() != 2 {
		t.Fatalf("err=%v text=%q calls=%d", err, text, calls.Load())
	}
}

func TestStreamCancelAndHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/error/"):
			http.Error(w, "bad", http.StatusUnauthorized)
		case strings.HasPrefix(r.URL.Path, "/slow/"):
			w.Header().Set("Content-Type", "text/event-stream")
			flusher, _ := w.(http.Flusher)
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"a\"}}]}\n\n")
			flusher.Flush()
			<-r.Context().Done()
		}
	}))
	defer server.Close()
	client := NewClient()
	defer client.CloseIdleConnections()
	err := client.Stream(context.Background(), Request{BaseURL: server.URL + "/error", Model: "m"}, func(Delta) {})
	if err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("http err = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	err = client.Stream(ctx, Request{BaseURL: server.URL + "/slow", Model: "m"}, func(Delta) { cancel() })
	if err == nil {
		t.Fatal("canceled stream returned nil")
	}
}

func TestModelsListsAndSortsIDs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/models" {
			t.Errorf("path = %s", r.URL.Path)
		}
		fmt.Fprint(w, `{"data":[{"id":"b"},{"id":"a"},{"id":""}]}`)
	}))
	defer server.Close()
	client := NewClient()
	defer client.CloseIdleConnections()
	models, err := client.Models(context.Background(), server.URL, "")
	if err != nil || len(models) != 2 || models[0] != "a" || models[1] != "b" {
		t.Fatalf("models=%v err=%v", models, err)
	}
}
