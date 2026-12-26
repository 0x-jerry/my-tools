package dictionary

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestQianpLookupAndChallenge(t *testing.T) {
	fixture, err := os.ReadFile("testdata/qianp_zh.html")
	if err != nil {
		t.Fatal(err)
	}
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if got := r.URL.EscapedPath(); got != "/zi/%E9%85%86" {
			t.Errorf("path = %q", got)
		}
		if r.Header.Get("Accept-Language") == "" {
			t.Error("missing Accept-Language")
		}
		if requests == 1 {
			w.Header().Set("Bot", "retry")
			http.SetCookie(w, &http.Cookie{Name: "token", Value: "abc123"})
			http.SetCookie(w, &http.Cookie{Name: "secret", Value: "4321"})
			_, _ = w.Write([]byte(`<script>eval(function(p,a,c,k,e,d){})</script>`))
			return
		}
		if cookie, err := r.Cookie("t"); err != nil || cookie.Value != "abc123" {
			t.Errorf("t cookie = %v, err = %v", cookie, err)
		}
		if cookie, err := r.Cookie("r"); err != nil || cookie.Value != "4221" {
			t.Errorf("r cookie = %v, err = %v", cookie, err)
		}
		_, _ = w.Write(fixture)
	}))
	defer srv.Close()

	adapter := NewQianpZH(srv.Client())
	adapter.baseURL = srv.URL
	if adapter.ID() != "qianp-zh" || adapter.Name() != "千篇国学字典" {
		t.Fatalf("adapter = %s / %s", adapter.ID(), adapter.Name())
	}
	if !adapter.Supports("酆") || adapter.Supports("apple") {
		t.Fatal("unexpected Supports result")
	}
	got, err := adapter.Lookup(context.Background(), "酆")
	if err != nil {
		t.Fatal(err)
	}
	if requests != 2 {
		t.Fatalf("requests = %d, want 2", requests)
	}
	if got.Term != "酆" || got.Phonetic != "fēng" || got.AudioURL != "speech://zh-CN/%E9%85%86" {
		t.Fatalf("result head = %+v", got)
	}
	if len(got.Definitions) != 2 {
		t.Fatalf("definitions = %+v", got.Definitions)
	}
	if want := "〔酆都（dū）城〕迷信传说指阴间。"; got.Definitions[0].Meaning != want {
		t.Fatalf("definition[0] = %q, want %q", got.Definitions[0].Meaning, want)
	}
	if want := "姓。"; got.Definitions[1].Meaning != want {
		t.Fatalf("definition[1] = %q, want %q", got.Definitions[1].Meaning, want)
	}
}

func TestQianpMultipleReadings(t *testing.T) {
	page := `<div class="mcon noi">
		<div class="l250 f16">
			<span class="attr_name">拼音</span><span class="mr">háng xíng </span>
		</div>
		<h2>基本解释</h2>
		<h3>基本字义</h3>
		<p><strong>行</strong><span class="pinyin ml">háng（ㄏㄤˊ）</span></p>
		<p class="indent">⒈ &nbsp;行列。</p>
		<h3>其他字义</h3>
		<p><strong>行</strong><span class="pinyin ml">xíng（ㄒ一ㄥˊ）</span></p>
		<p class="indent">⒉ &nbsp;行走。</p>
	</div>`
	got, err := parseQianpHTML(page)
	if err != nil {
		t.Fatal(err)
	}
	if got.Phonetic != "háng, xíng" {
		t.Fatalf("phonetic = %q", got.Phonetic)
	}
	if len(got.Definitions) != 2 || got.Definitions[0].Meaning != "行列。" || got.Definitions[1].Meaning != "行走。" {
		t.Fatalf("definitions = %+v", got.Definitions)
	}
}

func TestQianpErrors(t *testing.T) {
	var handler http.HandlerFunc
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler(w, r)
	}))
	defer srv.Close()
	adapter := NewQianpZH(srv.Client())
	adapter.baseURL = srv.URL

	if _, err := adapter.Lookup(context.Background(), "   "); !errors.Is(err, ErrNotFound) {
		t.Fatalf("empty term err = %v", err)
	}
	handler = func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}
	if _, err := adapter.Lookup(context.Background(), "中国"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("404 err = %v", err)
	}
	handler = func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Bot", "retry")
		_, _ = w.Write([]byte(`<script>eval(function(p,a,c,k,e,d){})</script>`))
	}
	if _, err := adapter.Lookup(context.Background(), "酆"); err == nil || !strings.Contains(err.Error(), "invalid bot challenge") {
		t.Fatalf("bad challenge err = %v", err)
	}
	requests := 0
	handler = func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Bot", "retry")
		http.SetCookie(w, &http.Cookie{Name: "token", Value: "x"})
		http.SetCookie(w, &http.Cookie{Name: "secret", Value: "200"})
		_, _ = w.Write([]byte(`<script>eval(function(p,a,c,k,e,d){})</script>`))
	}
	if _, err := adapter.Lookup(context.Background(), "酆"); err == nil || !strings.Contains(err.Error(), "not accepted") {
		t.Fatalf("stuck challenge err = %v", err)
	}
	if requests != 3 {
		t.Fatalf("requests = %d, want 3", requests)
	}
}
