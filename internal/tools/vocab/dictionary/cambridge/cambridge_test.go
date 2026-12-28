package cambridge

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"my-tools/internal/tools/vocab/dictionary"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestCambridgeLookup(t *testing.T) {
	fixtureBody := fixture(t, "cambridge_hello.html")
	var sawUA, sawPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawUA = r.Header.Get("User-Agent")
		sawPath = r.URL.Path
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(fixtureBody)
	}))
	defer srv.Close()

	a := New(srv.Client())
	a.baseURL = srv.URL
	wantURL := srv.URL + entryPath + "hello"
	if got := a.SourceURL(" hello "); got != wantURL {
		t.Fatalf("SourceURL = %q", got)
	}
	if a.SourceURL("  ") != "" {
		t.Fatal("empty term should have no source URL")
	}
	res, err := a.Lookup(context.Background(), " hello ")
	if err != nil {
		t.Fatal(err)
	}
	if sawPath != "/zhs/词典/英语-汉语-简体/hello" {
		t.Fatalf("path = %q", sawPath)
	}
	if !strings.Contains(sawUA, "MyTools") {
		t.Fatalf("user agent = %q", sawUA)
	}
	if res.Term != "hello" || res.Phonetic != "heˈləʊ" {
		t.Fatalf("result = %#v", res)
	}
	if len(res.Definitions) != 5 {
		t.Fatalf("definitions = %#v", res.Definitions)
	}
	if res.Definitions[0].PartOfSpeech != "exclamation" || res.Definitions[0].Meaning != "喂，你好（用于问候或打招呼）" {
		t.Fatalf("first definition = %#v", res.Definitions[0])
	}
	if res.Definitions[1].Meaning != "（打电话时的招呼语）你好，喂" {
		t.Fatalf("second definition = %#v", res.Definitions[1])
	}
	if len(res.Examples) != 13 || res.Examples[0] != "Hello, Paul. I haven't seen you for ages." {
		t.Fatalf("examples = %#v", res.Examples)
	}
	if res.Examples[8] != "Cathy poked her head round the door to say hello." {
		t.Fatalf("extra example = %q", res.Examples[8])
	}
	if a.ID() != "cambridge-en-zh" || a.Name() == "" || a.SourceLanguage() != dictionary.LanguageEnglish || a.TargetLanguage() != dictionary.LanguageChinese {
		t.Fatalf("metadata: %q %q %q->%q", a.ID(), a.Name(), a.SourceLanguage(), a.TargetLanguage())
	}
	if !a.Supports(dictionary.LanguageEnglish, dictionary.LanguageChinese) || a.Supports(dictionary.LanguageEnglish, dictionary.LanguageEnglish) || a.Supports(dictionary.LanguageChinese, dictionary.LanguageChinese) {
		t.Fatal("Supports mismatch")
	}
}

func TestCambridgeMultiplePartsOfSpeechAndEnglishFallback(t *testing.T) {
	page := `<html><body><div class="entry-body">
<div class="pr entry-body__el">
  <div class="posgram"><span class="pos">verb</span></div>
  <span class="dpron-i"><span class="daud"><audio><source type="audio/mpeg" src="/a.mp3"/></audio></span><span class="pron"><span class="ipa">rɪˈkɔːd</span></span></span>
  <div class="def-block ddef_block">
    <div class="ddef_h"><div class="def ddef_d db">to store sound</div></div>
    <div class="def-body"><div class="examp"><span class="eg">They recorded the song.</span><span class="trans">他们录了这首歌。</span></div></div>
  </div>
</div>
<div class="pr entry-body__el">
  <div class="posgram"><span class="pos">noun</span></div>
  <div class="def-block ddef_block">
    <div class="ddef_h"><div class="def ddef_d db">a written account</div></div>
    <div class="def-body"><span class="trans">记录</span><div class="examp"><span class="eg">Keep a record.</span></div></div>
  </div>
</div>
</div></body></html>`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(page))
	}))
	defer srv.Close()
	a := New(srv.Client())
	a.baseURL = srv.URL
	res, err := a.Lookup(context.Background(), "record")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Definitions) != 2 {
		t.Fatalf("definitions = %#v", res.Definitions)
	}
	if res.Definitions[0].PartOfSpeech != "verb" || res.Definitions[0].Meaning != "to store sound" {
		t.Fatalf("verb definition = %#v", res.Definitions[0])
	}
	if res.Definitions[1].PartOfSpeech != "noun" || res.Definitions[1].Meaning != "记录" {
		t.Fatalf("noun definition = %#v", res.Definitions[1])
	}
	if len(res.Examples) != 2 || res.Examples[0] != "They recorded the song." || res.Examples[1] != "Keep a record." {
		t.Fatalf("examples = %#v", res.Examples)
	}
}

func TestCambridgeHTTPAndParseErrors(t *testing.T) {
	cases := []struct {
		name    string
		handler http.HandlerFunc
		wantErr error
	}{
		{
			name: "404 not found",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.NotFound(w, r)
			},
			wantErr: dictionary.ErrNotFound,
		},
		{
			name: "redirected search page without entry",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`<html><body><div class="search">no entry</div></body></html>`))
			},
			wantErr: dictionary.ErrNotFound,
		},
		{
			name: "entry without definitions",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(`<html><body><div class="entry-body"><div class="entry-body__el"></div></div></body></html>`))
			},
		},
		{
			name: "500",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "boom", http.StatusInternalServerError)
			},
		},
		{
			name: "too large",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte(strings.Repeat("x", 2<<20+10)))
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(tc.handler)
			defer srv.Close()
			a := New(srv.Client())
			a.baseURL = srv.URL
			_, err := a.Lookup(context.Background(), "hello")
			if err == nil {
				t.Fatal("expected error")
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}

	a := New(nil)
	if _, err := a.Lookup(context.Background(), "  "); !errors.Is(err, dictionary.ErrNotFound) {
		t.Fatalf("empty term err = %v", err)
	}
}

func TestCambridgeContextCancellation(t *testing.T) {
	started := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	}))
	defer srv.Close()
	a := New(srv.Client())
	a.baseURL = srv.URL
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		_, err := a.Lookup(ctx, "hello")
		errCh <- err
	}()
	<-started
	cancel()
	err := <-errCh
	if err == nil {
		t.Fatal("expected cancellation error")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}
