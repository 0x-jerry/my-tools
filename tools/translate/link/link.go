package link

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

const (
	Action      = "translate"
	MaxURLBytes = 8 << 10
	urlPrefix   = "mytools://tool/translate?"
)

var (
	ErrAction  = errors.New("unsupported translate action")
	ErrEmpty   = errors.New("translate text is empty")
	ErrTooLong = errors.New("translation link is too long")
)

type Request struct {
	Text string
}

func Parse(query url.Values) (Request, bool) {
	if query.Get("action") != Action {
		return Request{}, false
	}
	text := query.Get("text")
	if _, err := URL(text); err != nil {
		return Request{}, false
	}
	return Request{Text: text}, true
}

func URL(text string) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", ErrEmpty
	}
	query := url.Values{}
	query.Set("action", Action)
	query.Set("text", text)
	raw := urlPrefix + query.Encode()
	if len(raw) > MaxURLBytes {
		return "", ErrTooLong
	}
	return raw, nil
}

func ParseData(data json.RawMessage) (Request, error) {
	var payload struct {
		Action string `json:"action"`
		Text   string `json:"text"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return Request{}, fmt.Errorf("invalid data: %w", err)
	}
	if payload.Action != Action {
		return Request{}, fmt.Errorf("%w: %q", ErrAction, payload.Action)
	}
	if strings.TrimSpace(payload.Text) == "" {
		return Request{}, ErrEmpty
	}
	if _, err := URL(payload.Text); err != nil {
		return Request{}, err
	}
	return Request{Text: payload.Text}, nil
}
