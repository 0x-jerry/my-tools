package audio

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPlaySpeechUsesRunner(t *testing.T) {
	var gotLang, gotText string
	p := &Player{runSpeech: func(_ context.Context, lang, text string) error {
		gotLang, gotText = lang, text
		return nil
	}}
	if err := p.Play(context.Background(), "speech://zh-CN/%E9%85%86"); err != nil {
		t.Fatal(err)
	}
	if gotLang != "zh-CN" || gotText != "酆" {
		t.Fatalf("runner got lang=%q text=%q", gotLang, gotText)
	}
}

func TestPlayRejectsInvalidURLs(t *testing.T) {
	p := &Player{runSpeech: func(context.Context, string, string) error {
		t.Fatal("runner should not be called")
		return nil
	}}
	for _, raw := range []string{
		"",
		"ftp://example.com/a.mp3",
		"https:///missing-host",
		"speech://zh-CN",
		"speech://zh-CN/",
		"speech:///only-text",
	} {
		if err := p.Play(context.Background(), raw); err == nil || err.Error() != "无效的发音地址" {
			t.Errorf("Play(%q) err = %v", raw, err)
		}
	}
}

func TestPlaySpeechPropagatesRunnerError(t *testing.T) {
	p := &Player{runSpeech: func(context.Context, string, string) error {
		return errors.New("未安装中文语音")
	}}
	err := p.Play(context.Background(), "speech://zh-CN/%E9%85%86")
	if err == nil || !strings.Contains(err.Error(), "未安装中文语音") {
		t.Fatalf("err = %v", err)
	}
}

func TestPlaySpeechCancelsPrevious(t *testing.T) {
	started := make(chan struct{})
	firstDone := make(chan error, 1)
	calls := 0
	p := &Player{runSpeech: func(ctx context.Context, _, _ string) error {
		calls++
		if calls == 1 {
			close(started)
			<-ctx.Done()
			return ctx.Err()
		}
		return nil
	}}
	go func() {
		firstDone <- p.Play(context.Background(), "speech://zh-CN/%E9%BE%98")
	}()
	<-started
	if err := p.Play(context.Background(), "speech://zh-CN/%E9%85%86"); err != nil {
		t.Fatal(err)
	}
	if err := <-firstDone; err != nil {
		t.Fatalf("cancelled play err = %v", err)
	}
}

func TestPlayHTTPStatusError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	p := NewPlayer()
	if err := p.Play(context.Background(), srv.URL+"/missing.mp3"); err == nil || !strings.Contains(err.Error(), "HTTP 404") {
		t.Fatalf("err = %v", err)
	}
}
