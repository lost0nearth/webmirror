// Package httpc provides an http.Client wrapper with phase-based timeouts,
// exponential-backoff retries, and helpers for both in-memory GETs and
// streamed atomic downloads.
package httpc

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"
)

// Client wraps http.Client with a configurable User-Agent and retry policy
// using exponential backoff with jitter for transient failures.
//
// We deliberately do NOT set http.Client.Timeout — that timeout covers the
// entire request including the response body read, which causes spurious
// failures for large or slow assets. Instead we apply phase-based timeouts on
// the transport (dial, TLS handshake, response headers) and rely on the
// caller's context.Context for overall cancellation.
type Client struct {
	client     *http.Client
	userAgent  string
	cookie     string
	maxRetries int
}

// Options bundles the constructor arguments. All fields are optional except
// PhaseTimeout — zero means "no transport-level phase timeout".
type Options struct {
	PhaseTimeout time.Duration
	MaxRetries   int
	UserAgent    string
	Cookie       string
}

// New constructs a Client with the given options.
func New(opts Options) *Client {
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   opts.PhaseTimeout,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		TLSHandshakeTimeout:   opts.PhaseTimeout,
		ResponseHeaderTimeout: opts.PhaseTimeout,
		ExpectContinueTimeout: 1 * time.Second,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   16,
		IdleConnTimeout:       90 * time.Second,
	}
	return &Client{
		client:     &http.Client{Transport: transport},
		userAgent:  opts.UserAgent,
		cookie:     opts.Cookie,
		maxRetries: opts.MaxRetries,
	}
}

// do issues a single GET request with our standard headers attached.
func (c *Client) do(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "*/*")
	if c.cookie != "" {
		req.Header.Set("Cookie", c.cookie)
	}
	return c.client.Do(req)
}
