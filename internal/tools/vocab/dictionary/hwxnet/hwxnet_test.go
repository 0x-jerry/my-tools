package hwxnet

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

func TestHwxnetLookup(t *testing.T) {
	fixtureBody := fixture(t, "hwxnet_zh.html")
	var path, keyword, userAgent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		keyword = r.URL.Query().Get("keyword")
		userAgent = r.Header.Get("User-Agent")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(fixtureBody)
	}))
	defer srv.Close()
	a := New(srv.Client())
	a.baseURL = srv.URL
	if got := a.SourceURL(" 酆 "); got != srv.URL+"/search.do?keyword=%E9%85%86" {
		t.Fatalf("SourceURL = %q", got)
	}
	res, err := a.Lookup(context.Background(), " 酆 ")
	if err != nil {
		t.Fatal(err)
	}
	if path != "/search.do" || keyword != "酆" || !strings.Contains(userAgent, "MyTools") {
		t.Fatalf("request path=%q keyword=%q ua=%q", path, keyword, userAgent)
	}
	if res.Term != "酆" || res.Phonetic != "fēng" {
		t.Fatalf("result = %#v", res)
	}
	if len(res.Definitions) != 2 || res.Definitions[0].Meaning != "〔酆都（dū）城〕迷信传说指阴间。" || res.Definitions[1].Meaning != "姓。" {
		t.Fatalf("definitions = %#v", res.Definitions)
	}
	if len(res.Examples) != 0 {
		t.Fatalf("examples = %#v", res.Examples)
	}
	if a.ID() != "wiktionary-zh" || a.Name() != "新华词典" || a.SourceLanguage() != dictionary.LanguageChinese || a.TargetLanguage() != dictionary.LanguageChinese || !a.Supports(dictionary.LanguageChinese, dictionary.LanguageChinese) || a.Supports(dictionary.LanguageEnglish, dictionary.LanguageEnglish) {
		t.Fatalf("metadata/supports mismatch: %q %q %q->%q", a.ID(), a.Name(), a.SourceLanguage(), a.TargetLanguage())
	}
}

func TestHwxnetParseMultiplePronunciations(t *testing.T) {
	page := `<html><body>
<div class="introduce">
  <div class="label"><div>拼音：</div>
    <span class="pinyin">lè<img src="/sound.gif" />&nbsp;</span>
    <span class="pinyin">yuè<img src="/sound.gif" />&nbsp;</span>
  </div>
</div>
<div class="view_con con_basic clearfix">
  <p>● <strong>乐</strong><span class="pinyin">lè <img src="/sound.gif" /> ㄌㄜˋ</span></p>
  <p>◎ 欢喜，快活。</p>
  <p>● <strong>乐</strong><span class="pinyin">yuè <img src="/sound.gif" /> ㄩㄝˋ</span></p>
  <p>◎ 声音，和谐成调的。</p>
</div>
</body></html>`
	res, err := parseHTML(page)
	if err != nil {
		t.Fatal(err)
	}
	if res.Phonetic != "lè, yuè" {
		t.Fatalf("phonetic = %q", res.Phonetic)
	}
	if len(res.Definitions) != 2 || res.Definitions[0].Meaning != "欢喜，快活。" || res.Definitions[1].Meaning != "声音，和谐成调的。" {
		t.Fatalf("definitions = %#v", res.Definitions)
	}
}

func TestHwxnetErrors(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		status  int
		wantErr error
	}{
		{
			name:    "search results without entry",
			body:    `<html><body><div class="div_title_f14">查询关键字为“无”的搜索结果</div></body></html>`,
			wantErr: dictionary.ErrNotFound,
		},
		{
			name: "entry without definitions",
			body: `<html><body><div class="view_con con_basic clearfix"><p>● <strong>龘</strong></p></div></body></html>`,
		},
		{name: "server error", body: "boom", status: http.StatusInternalServerError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status := tc.status
			if status == 0 {
				status = http.StatusOK
			}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			a := New(srv.Client())
			a.baseURL = srv.URL
			_, err := a.Lookup(context.Background(), "龘")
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
