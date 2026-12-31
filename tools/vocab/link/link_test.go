package link

import (
	"net/url"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name  string
		query url.Values
		word  string
		ok    bool
	}{
		{name: "word", query: url.Values{"action": {"add"}, "word": {"apple"}}, word: "apple", ok: true},
		{name: "trimmed", query: url.Values{"action": {"add"}, "word": {" banana "}}, word: "banana", ok: true},
		{name: "chinese", query: url.Values{"action": {"add"}, "word": {"苹果"}}, word: "苹果", ok: true},
		{name: "encoded plus", query: url.Values{"action": {"add"}, "word": {"C++"}}, word: "C++", ok: true},
		{name: "extra param", query: url.Values{"action": {"add"}, "word": {"apple"}, "source": {"test"}}, word: "apple", ok: true},
		{name: "empty word", query: url.Values{"action": {"add"}, "word": {" "}}},
		{name: "missing word", query: url.Values{"action": {"add"}}},
		{name: "missing action", query: url.Values{"word": {"apple"}}},
		{name: "wrong action", query: url.Values{"action": {"save"}, "word": {"apple"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			word, ok := Parse(tt.query)
			if ok != tt.ok || word != tt.word {
				t.Fatalf("Parse(%v) = %q, %v; want %q, %v", tt.query, word, ok, tt.word, tt.ok)
			}
		})
	}
}

func TestAddURLRoundTrip(t *testing.T) {
	for _, word := range []string{"apple", "苹果", "C++", "two words"} {
		u, err := url.Parse(AddURL(word))
		if err != nil {
			t.Fatal(err)
		}
		if u.Scheme != "mytools" || u.Host != "tool" || u.Path != "/vocab" {
			t.Fatalf("url = %q", u.String())
		}
		got, ok := Parse(u.Query())
		if !ok || got != word {
			t.Fatalf("round trip %q = %q, %v", word, got, ok)
		}
	}
}

func TestParseData(t *testing.T) {
	word, err := ParseData([]byte(`{"action":"add","word":" apple "}`))
	if err != nil || word != "apple" {
		t.Fatalf("word=%q err=%v", word, err)
	}
	for _, raw := range []string{
		`{"action":"add","word":""}`,
		`{"action":"save","word":"apple"}`,
		`not json`,
	} {
		if _, err := ParseData([]byte(raw)); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
}
