package link

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"
)

func TestURLRoundTripPreservesText(t *testing.T) {
	for _, text := range []string{"hello world", "  前后空白\n", "中文 & 100% \"quoted\"", "a+b=c"} {
		raw, err := URL(text)
		if err != nil {
			t.Fatalf("URL(%q): %v", text, err)
		}
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		got, ok := Parse(u.Query())
		if !ok || got.Text != text {
			t.Fatalf("round trip %q = %q, %v", text, got.Text, ok)
		}
	}
}

func TestParseRejectsInvalidLinks(t *testing.T) {
	if _, ok := Parse(url.Values{"action": {"other"}, "text": {"x"}}); ok {
		t.Fatal("accepted wrong action")
	}
	if _, ok := Parse(url.Values{"action": {"translate"}, "text": {" \n\t"}}); ok {
		t.Fatal("accepted blank text")
	}
	raw, err := URL(strings.Repeat("a", MaxURLBytes))
	if !errors.Is(err, ErrTooLong) || raw != "" {
		t.Fatalf("oversize url = %q, %v", raw, err)
	}
	if _, ok := Parse(url.Values{"action": {"translate"}, "text": {strings.Repeat("a", MaxURLBytes)}}); ok {
		t.Fatal("accepted oversize text")
	}
}

func TestParseDataValidatesActionAndText(t *testing.T) {
	req, err := ParseData(json.RawMessage(`{"action":"translate","text":" hello "}`))
	if err != nil || req.Text != " hello " {
		t.Fatalf("valid data = %+v, %v", req, err)
	}
	for _, raw := range []string{
		`not json`,
		`{"action":"other","text":"x"}`,
		`{"action":"translate","text":"  "}`,
		`{"action":"translate","text":12}`,
	} {
		if _, err := ParseData(json.RawMessage(raw)); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
}
