package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

type Provider struct {
	client     *Client
	baseURL    string
	maxRetries int
	retryDelay time.Duration
}

type HTTPError struct {
	StatusCode int
	Body       string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf(
		"status=%d body=%s",
		e.StatusCode,
		e.Body,
	)
}

func NewProvider(client *Client, baseURL string) *Provider {
	return &Provider{
		client:     client,
		baseURL:    baseURL,
		maxRetries: 3,
		retryDelay: 500 * time.Millisecond,
	}
}

func (p *Provider) Get(
	ctx context.Context,
	path string,
	headers map[string]string,
	response any,
) error {
	return p.do(ctx, http.MethodGet, path, headers, nil, response)
}

func (p *Provider) Post(
	ctx context.Context,
	path string,
	headers map[string]string,
	request any,
	response any,
) error {
	return p.retry(ctx, func() error {
		return p.do(ctx, http.MethodPost, path, headers, request, response)
	})
}

func (p *Provider) retry(
	ctx context.Context,
	fn func() error,
) error {
	var err error
	for attempt := 0; attempt <= p.maxRetries; attempt++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		err = fn()
		if err == nil {
			return nil
		}
		if !isRetryable(err) {
			return err
		}
		if attempt == p.maxRetries {
			break
		}
		delay := p.retryDelay * time.Duration(1<<attempt)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}

	return err
}
func isRetryable(err error) bool {
	var httpErr *HTTPError
	if errors.As(err, &httpErr) {
		switch {
		case httpErr.StatusCode == http.StatusTooManyRequests:
			return true
		case httpErr.StatusCode >= 500:
			return true
		default:
			return false
		}
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	return errors.Is(err, context.DeadlineExceeded)
}

func (p *Provider) do(
	ctx context.Context,
	method string,
	path string,
	headers map[string]string,
	request any,
	response any,
) error {
	var body io.Reader

	if request != nil {
		payload, err := json.Marshal(request)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		body = bytes.NewBuffer(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, p.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	if request != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := p.client.HTTPClient().Do(req)
	if err != nil {
		return fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("http status=%d body=%s", resp.StatusCode, string(respBody))
	}

	if response == nil || len(respBody) == 0 {
		return nil
	}

	if err := json.Unmarshal(respBody, response); err != nil {
		return fmt.Errorf("unmarshal response: %w", err)
	}

	return nil
}
