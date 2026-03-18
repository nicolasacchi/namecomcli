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

func TestListRecords(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/core/v1/domains/example.com/records" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(ListRecordsResponse{
			Records: []*Record{
				{ID: 1, Type: "A", Host: "www", Answer: "1.2.3.4", TTL: 300},
				{ID: 2, Type: "CNAME", Host: "blog", Answer: "example.com", TTL: 300},
			},
			NextPage: 2,
		})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.ListRecords(context.Background(), "example.com", PageParams{})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Records) != 2 {
		t.Fatalf("got %d records, want 2", len(resp.Records))
	}
	if resp.Records[0].Type != "A" {
		t.Errorf("type = %q, want A", resp.Records[0].Type)
	}
	if resp.NextPage != 2 {
		t.Errorf("NextPage = %d, want 2", resp.NextPage)
	}
}

func TestListRecords_Pagination(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.RawQuery
		if !strings.Contains(q, "page=2") || !strings.Contains(q, "perPage=50") {
			t.Errorf("query = %q, want page=2&perPage=50", q)
		}
		json.NewEncoder(w).Encode(ListRecordsResponse{})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))
	c.ListRecords(context.Background(), "example.com", PageParams{Page: 2, PerPage: 50})
}

func TestCreateRecord(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/core/v1/domains/example.com/records" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var rec Record
		json.Unmarshal(body, &rec)
		if rec.Type != "A" || rec.Answer != "1.2.3.4" {
			t.Errorf("body = %+v", rec)
		}
		rec.ID = 42
		json.NewEncoder(w).Encode(rec)
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	created, err := c.CreateRecord(context.Background(), "example.com", &Record{
		Type: "A", Host: "www", Answer: "1.2.3.4", TTL: 300,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != 42 {
		t.Errorf("ID = %d, want 42", created.ID)
	}
}

func TestGetRecord(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com/records/123" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(Record{ID: 123, Type: "A", Answer: "1.2.3.4"})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	rec, err := c.GetRecord(context.Background(), "example.com", 123)
	if err != nil {
		t.Fatal(err)
	}
	if rec.ID != 123 {
		t.Errorf("ID = %d, want 123", rec.ID)
	}
}

func TestUpdateRecord(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("method = %s, want PUT", r.Method)
		}
		if r.URL.Path != "/core/v1/domains/example.com/records/99" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var rec Record
		json.Unmarshal(body, &rec)
		if rec.Answer != "5.6.7.8" {
			t.Errorf("answer = %q, want 5.6.7.8", rec.Answer)
		}
		rec.ID = 99
		json.NewEncoder(w).Encode(rec)
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	updated, err := c.UpdateRecord(context.Background(), "example.com", 99, &Record{
		Type: "A", Host: "www", Answer: "5.6.7.8", TTL: 600,
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.ID != 99 {
		t.Errorf("ID = %d, want 99", updated.ID)
	}
}

func TestDeleteRecord(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s, want DELETE", r.Method)
		}
		if r.URL.Path != "/core/v1/domains/example.com/records/55" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	err := c.DeleteRecord(context.Background(), "example.com", 55)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
