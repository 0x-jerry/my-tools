package deeplink

import (
	"net/url"
	"strings"
)

func ParseVocabAdd(raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || !strings.EqualFold(u.Scheme, "mytools") || u.Opaque != "" {
		return "", false
	}
	if u.User != nil || u.Port() != "" || !strings.EqualFold(u.Hostname(), "tool") {
		return "", false
	}
	if u.Path != "/vocab" {
		return "", false
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil || query.Get("action") != "add" {
		return "", false
	}
	word := strings.TrimSpace(query.Get("word"))
	if word == "" {
		return "", false
	}
	return word, true
}

func VocabAddURL(word string) string {
	query := url.Values{}
	query.Set("action", "add")
	query.Set("word", word)
	return "mytools://tool/vocab?" + query.Encode()
}
