package dictionary

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	userAgent        = "MyTools/0.1 (desktop vocabulary notebook)"
	maxResponseBytes = 2 << 20
	requestTimeout   = 10 * time.Second
)

type fetchResult struct {
	body    []byte
	header  http.Header
	cookies []*http.Cookie
}

func Fetch(ctx context.Context, client *http.Client, target, accept string) ([]byte, error) {
	res, err := fetchRequest(ctx, client, target, accept)
	if err != nil {
		return nil, err
	}
	return res.body, nil
}

func fetchRequest(ctx context.Context, client *http.Client, target, accept string, cookies ...*http.Cookie) (fetchResult, error) {
	if client == nil {
		client = http.DefaultClient
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return fetchResult{}, fmt.Errorf("dictionary: build request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	for _, cookie := range cookies {
		if cookie != nil {
			req.AddCookie(cookie)
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		return fetchResult{}, fmt.Errorf("dictionary: request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return fetchResult{}, ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return fetchResult{}, fmt.Errorf("dictionary: unexpected HTTP status %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		return fetchResult{}, fmt.Errorf("dictionary: read response: %w", err)
	}
	if len(body) > maxResponseBytes {
		return fetchResult{}, errors.New("dictionary: response is too large")
	}
	return fetchResult{body: body, header: resp.Header, cookies: resp.Cookies()}, nil
}
