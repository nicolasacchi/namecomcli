package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

const (
	ProductionServer = "https://api.name.com"
	SandboxServer    = "https://api.dev.name.com"
	defaultTimeout   = 30 * time.Second
	maxRetries       = 1
)

// Client is the name.com CORE v1 API client.
type Client struct {
	httpClient *http.Client
	server     string
	user       string
	token      string
	logger     *slog.Logger
	dryRun     bool
}

// DryRunRequest is returned instead of sending a change when the client is in
// dry-run mode. It is an error so that every caller stops at the request.
type DryRunRequest struct {
	Method string      `json:"method"`
	Path   string      `json:"path"`
	Body   interface{} `json:"body,omitempty"`
}

func (r *DryRunRequest) Error() string {
	return fmt.Sprintf("dry run: %s %s was not sent", r.Method, r.Path)
}

// readOnlyPosts are the POST endpoints that change nothing. Every other POST is
// a change: it is held back by a dry run and never repeated after a 5xx.
var readOnlyPosts = map[string]bool{
	"/core/v1/domains:checkAvailability": true,
	"/core/v1/domains:checkPremium":      true,
	"/core/v1/domains:search":            true,
}

func isRead(method, path string) bool {
	return method == http.MethodGet || (method == http.MethodPost && readOnlyPosts[path])
}

// Option configures the Client.
type Option func(*Client)

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.httpClient = hc }
}

// WithServer sets the API server URL.
func WithServer(server string) Option {
	return func(c *Client) { c.server = server }
}

// WithLogger sets a structured logger for request logging.
func WithLogger(l *slog.Logger) Option {
	return func(c *Client) { c.logger = l }
}

// WithDryRun makes the client return a *DryRunRequest instead of sending a
// change. Reads are still sent.
func WithDryRun(on bool) Option {
	return func(c *Client) { c.dryRun = on }
}

// New creates a Client for the production API.
func New(user, token string, opts ...Option) *Client {
	c := &Client{
		httpClient: &http.Client{Timeout: defaultTimeout},
		server:     ProductionServer,
		user:       user,
		token:      token,
		logger:     slog.Default(),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// NewSandbox creates a Client for the sandbox API.
func NewSandbox(user, token string, opts ...Option) *Client {
	c := New(user, token, opts...)
	c.server = SandboxServer
	return c
}

// Get performs a GET request.
func (c *Client) Get(ctx context.Context, path string, result interface{}) error {
	return c.do(ctx, http.MethodGet, path, nil, result)
}

// Post performs a POST request.
func (c *Client) Post(ctx context.Context, path string, body, result interface{}) error {
	return c.do(ctx, http.MethodPost, path, body, result)
}

// Put performs a PUT request.
func (c *Client) Put(ctx context.Context, path string, body, result interface{}) error {
	return c.do(ctx, http.MethodPut, path, body, result)
}

// Delete performs a DELETE request.
func (c *Client) Delete(ctx context.Context, path string, result interface{}) error {
	return c.do(ctx, http.MethodDelete, path, nil, result)
}

// do executes an HTTP request with retry logic.
// CRITICAL: Uses string concatenation for URL to preserve literal colons in
// CORE v1 paths like /core/v1/domains:checkAvailability.
func (c *Client) do(ctx context.Context, method, path string, body, result interface{}) error {
	read := isRead(method, path)
	if c.dryRun && !read {
		return &DryRunRequest{Method: method, Path: path, Body: body}
	}
	// A 5xx can hide a change that was applied, and a repeated POST would
	// apply it twice: a second record, a second purchase.
	repeatable := read || method != http.MethodPost

	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	fullURL := c.server + path

	for attempt := 0; attempt <= maxRetries; attempt++ {
		// Reset body reader for retries
		if body != nil && attempt > 0 {
			data, _ := json.Marshal(body)
			bodyReader = bytes.NewReader(data)
		}

		req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
		if err != nil {
			return fmt.Errorf("create request: %w", err)
		}

		req.SetBasicAuth(c.user, c.token)
		req.Header.Set("Accept", "application/json")
		// name.com requires Content-Type on POST/PUT/PATCH even with no body
		if method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch {
			req.Header.Set("Content-Type", "application/json")
		}

		c.logger.Debug("api request",
			slog.String("method", method),
			slog.String("url", fullURL),
			slog.Int("attempt", attempt+1),
		)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("http request: %w", err)
		}

		respBody, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return fmt.Errorf("read response: %w", err)
		}

		c.logger.Debug("api response",
			slog.Int("status", resp.StatusCode),
			slog.Int("bytes", len(respBody)),
		)

		// Handle rate limiting with retry
		if resp.StatusCode == http.StatusTooManyRequests && attempt < maxRetries {
			wait := parseRetryAfter(resp.Header.Get("Retry-After"))
			c.logger.Warn("rate limited, retrying",
				slog.Duration("wait", wait),
			)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(wait):
				continue
			}
		}

		if resp.StatusCode >= 500 && repeatable && attempt < maxRetries {
			wait := 500 * time.Millisecond
			c.logger.Warn("server error, retrying",
				slog.Int("status", resp.StatusCode),
				slog.Duration("wait", wait),
			)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(wait):
				continue
			}
		}

		// Handle error responses
		if resp.StatusCode >= 400 {
			apiErr := &APIError{
				StatusCode:   resp.StatusCode,
				URL:          fullURL,
				MaybeApplied: resp.StatusCode >= 500 && !repeatable,
			}
			// Try to parse error message from response body
			var errResp struct {
				Message string `json:"message"`
				Details string `json:"details"`
			}
			if json.Unmarshal(respBody, &errResp) == nil {
				apiErr.Message = errResp.Message
				apiErr.Details = errResp.Details
			}
			if apiErr.Message == "" {
				apiErr.Message = http.StatusText(resp.StatusCode)
			}
			return apiErr
		}

		// Parse successful response
		if result != nil && len(respBody) > 0 {
			if err := json.Unmarshal(respBody, result); err != nil {
				return fmt.Errorf("unmarshal response: %w", err)
			}
		}

		return nil
	}

	return fmt.Errorf("max retries exceeded for %s %s", method, path)
}

func parseRetryAfter(header string) time.Duration {
	if header == "" {
		return 2 * time.Second
	}
	if seconds, err := strconv.Atoi(header); err == nil {
		return time.Duration(seconds) * time.Second
	}
	return 2 * time.Second
}
