package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListEmailForwarding(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com/email/forwarding" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(ListEmailForwardingResponse{
			EmailForwarding: []*EmailForwarding{
				{EmailBox: "info", EmailTo: "user@gmail.com"},
			},
		})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.ListEmailForwarding(context.Background(), "example.com", PageParams{})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.EmailForwarding) != 1 || resp.EmailForwarding[0].EmailBox != "info" {
		t.Errorf("email fwd = %+v", resp.EmailForwarding)
	}
}

func TestGetEmailForwarding(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com/email/forwarding/info" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(EmailForwarding{EmailBox: "info", EmailTo: "user@gmail.com"})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.GetEmailForwarding(context.Background(), "example.com", "info")
	if err != nil {
		t.Fatal(err)
	}
	if resp.EmailTo != "user@gmail.com" {
		t.Errorf("EmailTo = %q", resp.EmailTo)
	}
}

func TestCreateEmailForwarding(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/core/v1/domains/example.com/email/forwarding" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var fwd EmailForwarding
		json.Unmarshal(body, &fwd)
		if fwd.EmailBox != "support" || fwd.EmailTo != "help@gmail.com" {
			t.Errorf("body = %+v", fwd)
		}
		json.NewEncoder(w).Encode(fwd)
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.CreateEmailForwarding(context.Background(), "example.com", &EmailForwarding{
		EmailBox: "support",
		EmailTo:  "help@gmail.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.EmailBox != "support" {
		t.Errorf("EmailBox = %q", resp.EmailBox)
	}
}

func TestUpdateEmailForwarding(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("method = %s, want PUT", r.Method)
		}
		if r.URL.Path != "/core/v1/domains/example.com/email/forwarding/info" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(EmailForwarding{EmailBox: "info", EmailTo: "new@gmail.com"})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.UpdateEmailForwarding(context.Background(), "example.com", "info", &EmailForwarding{
		EmailBox: "info",
		EmailTo:  "new@gmail.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.EmailTo != "new@gmail.com" {
		t.Errorf("EmailTo = %q", resp.EmailTo)
	}
}

func TestDeleteEmailForwarding(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s, want DELETE", r.Method)
		}
		if r.URL.Path != "/core/v1/domains/example.com/email/forwarding/info" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	err := c.DeleteEmailForwarding(context.Background(), "example.com", "info")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
