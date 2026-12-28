package vocab

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// ParseVocabAdd parses the vocabulary deep link for a new draft.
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

// VocabAddURL builds the vocabulary deep link for a new draft.
func VocabAddURL(word string) string {
	query := url.Values{}
	query.Set("action", "add")
	query.Set("word", word)
	return "mytools://tool/vocab?" + query.Encode()
}

// ParseVocabAddData validates the vocab native-message payload.
func ParseVocabAddData(data []byte) (string, error) {
	var payload struct {
		Action string `json:"action"`
		Word   string `json:"word"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return "", fmt.Errorf("invalid data: %w", err)
	}
	if payload.Action != "add" {
		return "", fmt.Errorf("unsupported action %q", payload.Action)
	}
	word := strings.TrimSpace(payload.Word)
	if word == "" {
		return "", errors.New("word is empty")
	}
	return word, nil
}
