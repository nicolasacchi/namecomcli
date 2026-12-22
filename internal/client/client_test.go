package client

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return New("testuser", "testtoken", WithServer(srv.URL))
}

func TestClient_BasicAuth(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok {
			t.Fatal("no basic auth provided")
		}
		if user != "testuser" || pass != "testtoken" {
			t.Errorf("auth = %s:%s, want testuser:testtoken", user, pass)
		}
		w.Write([]byte(`{}`))
	})
	c.Get(context.Background(), "/core/v1/hello", nil)
}

func TestClient_ColonInPath(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, ":checkAvailability") {
			t.Errorf("path = %q, want colon preserved", r.URL.Path)
		}
		w.Write([]byte(`{"results":[]}`))
	})
	var result CheckAvailabilityResponse
	c.Post(context.Background(), "/core/v1/domains:checkAvailability", &CheckAvailabilityRequest{DomainNames: []string{"test.com"}}, &result)
}

func TestClient_ContentType_POST(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		ct := r.Header.Get("Content-Type")
		if ct != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", ct)
		}
		w.Write([]byte(`{}`))
	})
	c.Post(context.Background(), "/core/v1/domains:lock", nil, nil)
}

func TestClient_ContentType_GET(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		ct := r.Header.Get("Content-Type")
		if ct != "" {
			t.Errorf("GET Content-Type = %q, want empty", ct)
		}
		w.Write([]byte(`{}`))
	})
	c.Get(context.Background(), "/core/v1/hello", nil)
}

func TestClient_JSONBodyMarshal(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req CheckAvailabilityRequest
		if err := json.Unmarshal(body, &req); err != nil {
			t.Fatalf("unmarshal body: %v", err)
		}
		if len(req.DomainNames) != 2 || req.DomainNames[0] != "a.com" {
			t.Errorf("body = %+v", req)
		}
		w.Write([]byte(`{"results":[]}`))
	})
	var result CheckAvailabilityResponse
	c.Post(context.Background(), "/core/v1/domains:checkAvailability",
		&CheckAvailabilityRequest{DomainNames: []string{"a.com", "b.com"}}, &result)
}

func TestClient_ResponseUnmarshal(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(HelloResponse{
			ServerName: "test",
			Username:   "testuser",
		})
	})
	var resp HelloResponse
	if err := c.Get(context.Background(), "/core/v1/hello", &resp); err != nil {
		t.Fatal(err)
	}
	if resp.ServerName != "test" {
		t.Errorf("ServerName = %q, want %q", resp.ServerName, "test")
	}
	if resp.Username != "testuser" {
		t.Errorf("Username = %q, want %q", resp.Username, "testuser")
	}
}

func TestClient_ErrorResponse(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Bad Request",
			"details": "missing field",
		})
	})
	err := c.Get(context.Background(), "/test", nil)
	if err == nil {
		t.Fatal("expected error")
	}
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.StatusCode != 400 {
		t.Errorf("StatusCode = %d, want 400", apiErr.StatusCode)
	}
	if apiErr.Message != "Bad Request" {
		t.Errorf("Message = %q, want %q", apiErr.Message, "Bad Request")
	}
	if apiErr.Details != "missing field" {
		t.Errorf("Details = %q, want %q", apiErr.Details, "missing field")
	}
}

func TestClient_NoRetryOn4xx(t *testing.T) {
	calls := 0
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(401)
		w.Write([]byte(`{"message":"Unauthorized"}`))
	})
	c.Get(context.Background(), "/test", nil)
	if calls != 1 {
		t.Errorf("calls = %d, want 1 (no retry on 401)", calls)
	}
}

func TestClient_RetryOn429(t *testing.T) {
	calls := 0
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(429)
			w.Write([]byte(`{"message":"rate limited"}`))
			return
		}
		w.Write([]byte(`{"serverName":"ok"}`))
	})
	var resp HelloResponse
	err := c.Get(context.Background(), "/core/v1/hello", &resp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 2 {
		t.Errorf("calls = %d, want 2 (retry on 429)", calls)
	}
	if resp.ServerName != "ok" {
		t.Errorf("ServerName = %q, want %q", resp.ServerName, "ok")
	}
}

func TestClient_RetryOn5xx(t *testing.T) {
	calls := 0
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.WriteHeader(500)
			w.Write([]byte(`{"message":"Internal Server Error"}`))
			return
		}
		w.Write([]byte(`{}`))
	})
	err := c.Get(context.Background(), "/test", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 2 {
		t.Errorf("calls = %d, want 2 (retry on 500)", calls)
	}
}

func TestClient_MaxRetriesExceeded(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		w.Write([]byte(`{"message":"down"}`))
	})
	err := c.Get(context.Background(), "/test", nil)
	if err == nil {
		t.Fatal("expected error after max retries")
	}
}

func TestClient_ContextCancellation(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.Write([]byte(`{}`))
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := c.Get(ctx, "/test", nil)
	if err == nil {
		t.Fatal("expected error from cancelled context")
	}
}

func TestParseRetryAfter(t *testing.T) {
	tests := []struct {
		header string
		want   time.Duration
	}{
		{"5", 5 * time.Second},
		{"", 2 * time.Second},
		{"garbage", 2 * time.Second},
		{"0", 0},
	}
	for _, tt := range tests {
		got := parseRetryAfter(tt.header)
		if got != tt.want {
			t.Errorf("parseRetryAfter(%q) = %v, want %v", tt.header, got, tt.want)
		}
	}
}

func TestNewSandbox(t *testing.T) {
	c := NewSandbox("u", "t")
	if c.server != SandboxServer {
		t.Errorf("server = %q, want %q", c.server, SandboxServer)
	}
}

func TestWithServer(t *testing.T) {
	c := New("u", "t", WithServer("https://custom.api.com"))
	if c.server != "https://custom.api.com" {
		t.Errorf("server = %q, want custom", c.server)
	}
}

func TestClient_ChangeIsNotRepeatedAfter5xx(t *testing.T) {
	tests := []struct {
		name  string
		send  func(c *Client) error
		calls int
	}{
		{"create", func(c *Client) error {
			return c.Post(context.Background(), "/core/v1/domains", nil, nil)
		}, 1},
		{"search is a read", func(c *Client) error {
			return c.Post(context.Background(), "/core/v1/domains:search", nil, nil)
		}, 2},
		{"delete can be repeated", func(c *Client) error {
			return c.Delete(context.Background(), "/core/v1/domains/example.com", nil)
		}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.WriteHeader(502)
			})
			err := tt.send(c)
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("err = %v, want *APIError", err)
			}
			if calls != tt.calls {
				t.Errorf("calls = %d, want %d", calls, tt.calls)
			}
			if want := tt.calls == 1; apiErr.MaybeApplied != want {
				t.Errorf("MaybeApplied = %v, want %v", apiErr.MaybeApplied, want)
			}
		})
	}
}
