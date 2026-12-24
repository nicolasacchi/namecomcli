package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListWebhooks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/webhooks" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(ListWebhooksResponse{
			Webhooks: []*Webhook{{ID: 1, URL: "https://hook.example.com"}},
		})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.ListWebhooks(context.Background(), PageParams{})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Webhooks) != 1 || resp.Webhooks[0].ID != 1 {
		t.Errorf("webhooks = %+v", resp.Webhooks)
	}
}

func TestGetWebhook(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/webhooks/42" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(Webhook{ID: 42, URL: "https://hook.example.com"})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.GetWebhook(context.Background(), 42)
	if err != nil {
		t.Fatal(err)
	}
	if resp.ID != 42 {
		t.Errorf("ID = %d, want 42", resp.ID)
	}
}

func TestCreateWebhook(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/core/v1/webhooks" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var wh Webhook
		json.Unmarshal(body, &wh)
		if wh.URL != "https://hook.example.com" {
			t.Errorf("body = %+v", wh)
		}
		wh.ID = 10
		json.NewEncoder(w).Encode(wh)
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.CreateWebhook(context.Background(), &Webhook{
		URL:       "https://hook.example.com",
		EventType: []string{"domain.lock"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.ID != 10 {
		t.Errorf("ID = %d, want 10", resp.ID)
	}
}

func TestUpdateWebhook(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("method = %s, want PUT", r.Method)
		}
		if r.URL.Path != "/core/v1/webhooks/10" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(Webhook{ID: 10, URL: "https://new.example.com"})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.UpdateWebhook(context.Background(), 10, &WebhookUpdate{URL: "https://new.example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.URL != "https://new.example.com" {
		t.Errorf("URL = %q", resp.URL)
	}
}

func TestDeleteWebhook(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s, want DELETE", r.Method)
		}
		if r.URL.Path != "/core/v1/webhooks/10" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	err := c.DeleteWebhook(context.Background(), 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
