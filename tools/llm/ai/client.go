package ai

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	http *http.Client
}

func NewClient() *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = 60 * time.Second
	return &Client{http: &http.Client{Transport: transport}}
}

func (c *Client) CloseIdleConnections() {
	if c != nil && c.http != nil {
		c.http.CloseIdleConnections()
	}
}

type HTTPError struct {
	Status int
	Body   string
}

func (e *HTTPError) Error() string {
	body := strings.TrimSpace(e.Body)
	if len(body) > 400 {
		body = body[:400]
	}
	return fmt.Sprintf("provider returned %d: %s", e.Status, body)
}

func (c *Client) Stream(ctx context.Context, req Request, onDelta func(Delta)) error {
	emitted := false
	wrap := func(d Delta) {
		emitted = true
		onDelta(d)
	}
	err := c.stream(ctx, req, true, wrap)
	if err != nil && !emitted && needsRetryWithoutThinkingField(err) {
		return c.stream(ctx, req, false, wrap)
	}
	return err
}

func needsRetryWithoutThinkingField(err error) bool {
	var httpErr *HTTPError
	if !errors.As(err, &httpErr) || (httpErr.Status != http.StatusBadRequest && httpErr.Status != http.StatusUnprocessableEntity) {
		return false
	}
	return strings.Contains(httpErr.Body, "enable_thinking")
}
