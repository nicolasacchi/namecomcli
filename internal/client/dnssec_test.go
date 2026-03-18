package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListDNSSEC(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com/dnssec" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(ListDNSSECResponse{
			DNSSECs: []*DNSSEC{{DomainName: "example.com", KeyTag: 12345, Algorithm: 13}},
		})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.ListDNSSEC(context.Background(), "example.com", PageParams{})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.DNSSECs) != 1 || resp.DNSSECs[0].KeyTag != 12345 {
		t.Errorf("dnssec = %+v", resp.DNSSECs)
	}
}

func TestGetDNSSEC(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com/dnssec/42" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(DNSSEC{KeyTag: 42, Algorithm: 8, DigestType: 2, Digest: "ABCDEF"})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.GetDNSSEC(context.Background(), "example.com", 42)
	if err != nil {
		t.Fatal(err)
	}
	if resp.KeyTag != 42 || resp.Digest != "ABCDEF" {
		t.Errorf("dnssec = %+v", resp)
	}
}

func TestCreateDNSSEC(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/core/v1/domains/example.com/dnssec" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var ds DNSSEC
		json.Unmarshal(body, &ds)
		if ds.KeyTag != 12345 || ds.Algorithm != 13 {
			t.Errorf("body = %+v", ds)
		}
		ds.DomainName = "example.com"
		json.NewEncoder(w).Encode(ds)
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.CreateDNSSEC(context.Background(), "example.com", &DNSSEC{
		KeyTag: 12345, Algorithm: 13, DigestType: 2, Digest: "AABBCC",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.DomainName != "example.com" {
		t.Errorf("DomainName = %q", resp.DomainName)
	}
}

func TestDeleteDNSSEC(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s, want DELETE", r.Method)
		}
		if r.URL.Path != "/core/v1/domains/example.com/dnssec/99" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	err := c.DeleteDNSSEC(context.Background(), "example.com", 99)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
