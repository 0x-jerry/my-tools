package dictionary

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFallbackSpeechURL(t *testing.T) {
	cases := map[string]string{
		"record":     "speech://en-US/record",
		"ice cream":  "speech://en-US/ice%20cream",
		"酆":          "speech://zh-CN/%E9%85%86",
		"  record  ": "speech://en-US/record",
		"":           "",
	}
	for term, want := range cases {
		if got := FallbackSpeechURL(term); got != want {
			t.Errorf("FallbackSpeechURL(%q) = %q, want %q", term, got, want)
		}
	}
}

func TestFreeDictionaryFallsBackToSystemSpeech(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{
			"word": "quiet",
			"phonetic": "/ˈkwaɪət/",
			"meanings": [{
				"partOfSpeech": "adjective",
				"definitions": [{"definition": "making little or no noise"}]
			}]
		}]`))
	}))
	defer srv.Close()
	a := NewFreeDictionary(srv.Client())
	a.baseURL = srv.URL
	res, err := a.Lookup(context.Background(), "quiet")
	if err != nil {
		t.Fatal(err)
	}
	if res.AudioURL != "speech://en-US/quiet" {
		t.Fatalf("AudioURL = %q", res.AudioURL)
	}
}
