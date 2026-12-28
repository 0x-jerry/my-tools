package vocab

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

const toolID = "vocab"

// ParseVocabAdd parses the vocabulary query for a new draft.
func ParseVocabAdd(query url.Values) (string, bool) {
	if query.Get("action") != "add" {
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
	return "mytools://tool/" + toolID + "?" + query.Encode()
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
