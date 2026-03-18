package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListURLForwarding(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com/url/forwarding" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(ListURLForwardingResponse{
			URLForwarding: []*URLForwarding{
				{Host: "www", ForwardsTo: "https://other.com", Type: "redirect"},
			},
		})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.ListURLForwarding(context.Background(), "example.com", PageParams{})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.URLForwarding) != 1 || resp.URLForwarding[0].Host != "www" {
		t.Errorf("url fwd = %+v", resp.URLForwarding)
	}
}

func TestGetURLForwarding(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com/url/forwarding/www" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(URLForwarding{Host: "www", ForwardsTo: "https://other.com"})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.GetURLForwarding(context.Background(), "example.com", "www")
	if err != nil {
		t.Fatal(err)
	}
	if resp.ForwardsTo != "https://other.com" {
		t.Errorf("ForwardsTo = %q", resp.ForwardsTo)
	}
}

func TestCreateURLForwarding(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/core/v1/domains/example.com/url/forwarding" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var fwd URLForwarding
		json.Unmarshal(body, &fwd)
		if fwd.Host != "blog" || fwd.ForwardsTo != "https://blog.example.com" {
			t.Errorf("body = %+v", fwd)
		}
		json.NewEncoder(w).Encode(fwd)
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.CreateURLForwarding(context.Background(), "example.com", &URLForwarding{
		Host:       "blog",
		ForwardsTo: "https://blog.example.com",
		Type:       "redirect",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Host != "blog" {
		t.Errorf("Host = %q", resp.Host)
	}
}

func TestUpdateURLForwarding(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("method = %s, want PUT", r.Method)
		}
		if r.URL.Path != "/core/v1/domains/example.com/url/forwarding/www" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(URLForwarding{Host: "www", ForwardsTo: "https://new.com"})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.UpdateURLForwarding(context.Background(), "example.com", "www", &URLForwarding{
		Host:       "www",
		ForwardsTo: "https://new.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.ForwardsTo != "https://new.com" {
		t.Errorf("ForwardsTo = %q", resp.ForwardsTo)
	}
}

func TestDeleteURLForwarding(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s, want DELETE", r.Method)
		}
		if r.URL.Path != "/core/v1/domains/example.com/url/forwarding/www" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	err := c.DeleteURLForwarding(context.Background(), "example.com", "www")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
