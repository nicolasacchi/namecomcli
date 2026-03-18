package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListVanityNameservers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com/vanity_nameservers" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(ListVanityNameserversResponse{
			VanityNameservers: []*VanityNameserver{
				{Hostname: "ns1.example.com", IPs: []string{"1.2.3.4"}},
			},
		})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.ListVanityNameservers(context.Background(), "example.com", PageParams{})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.VanityNameservers) != 1 || resp.VanityNameservers[0].Hostname != "ns1.example.com" {
		t.Errorf("vanity ns = %+v", resp.VanityNameservers)
	}
}

func TestGetVanityNameserver(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com/vanity_nameservers/ns1.example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(VanityNameserver{Hostname: "ns1.example.com", IPs: []string{"1.2.3.4"}})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.GetVanityNameserver(context.Background(), "example.com", "ns1.example.com")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Hostname != "ns1.example.com" {
		t.Errorf("Hostname = %q", resp.Hostname)
	}
}

func TestCreateVanityNameserver(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/core/v1/domains/example.com/vanity_nameservers" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var ns VanityNameserver
		json.Unmarshal(body, &ns)
		if ns.Hostname != "ns1.example.com" {
			t.Errorf("body = %+v", ns)
		}
		ns.DomainName = "example.com"
		json.NewEncoder(w).Encode(ns)
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.CreateVanityNameserver(context.Background(), "example.com", &VanityNameserver{
		Hostname: "ns1.example.com",
		IPs:      []string{"1.2.3.4"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.DomainName != "example.com" {
		t.Errorf("DomainName = %q", resp.DomainName)
	}
}

func TestUpdateVanityNameserver(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("method = %s, want PUT", r.Method)
		}
		if r.URL.Path != "/core/v1/domains/example.com/vanity_nameservers/ns1.example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(VanityNameserver{Hostname: "ns1.example.com", IPs: []string{"5.6.7.8"}})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.UpdateVanityNameserver(context.Background(), "example.com", "ns1.example.com", &VanityNameserver{
		Hostname: "ns1.example.com",
		IPs:      []string{"5.6.7.8"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.IPs[0] != "5.6.7.8" {
		t.Errorf("IPs = %v", resp.IPs)
	}
}

func TestDeleteVanityNameserver(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s, want DELETE", r.Method)
		}
		if r.URL.Path != "/core/v1/domains/example.com/vanity_nameservers/ns1.example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	err := c.DeleteVanityNameserver(context.Background(), "example.com", "ns1.example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
