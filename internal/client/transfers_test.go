package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestListTransfers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/transfers" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(ListTransfersResponse{
			Transfers: []*Transfer{{DomainName: "example.com", Status: "pending"}},
		})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.ListTransfers(context.Background(), PageParams{})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Transfers) != 1 || resp.Transfers[0].DomainName != "example.com" {
		t.Errorf("transfers = %+v", resp.Transfers)
	}
}

func TestGetTransfer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/transfers/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(Transfer{DomainName: "example.com", Status: "pending"})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.GetTransfer(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if resp.Status != "pending" {
		t.Errorf("Status = %q", resp.Status)
	}
}

func TestCreateTransfer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/core/v1/transfers" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var req CreateTransferRequest
		json.Unmarshal(body, &req)
		if req.DomainName != "example.com" || req.AuthCode != "ABC123" {
			t.Errorf("body = %+v", req)
		}
		json.NewEncoder(w).Encode(Transfer{DomainName: "example.com", Status: "pending"})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.CreateTransfer(context.Background(), &CreateTransferRequest{
		DomainName: "example.com",
		AuthCode:   "ABC123",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.DomainName != "example.com" {
		t.Errorf("DomainName = %q", resp.DomainName)
	}
}

func TestCancelTransfer_ColonPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, ":cancel") {
			t.Errorf("path = %s, want colon path", r.URL.Path)
		}
		if r.URL.Path != "/core/v1/transfers/example.com:cancel" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	err := c.CancelTransfer(context.Background(), "example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
