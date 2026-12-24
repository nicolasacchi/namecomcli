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

func TestListDomains(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/core/v1/domains" {
			t.Errorf("path = %s, want /core/v1/domains", r.URL.Path)
		}
		json.NewEncoder(w).Encode(ListDomainsResponse{
			Domains:  []*Domain{{DomainName: "example.com"}},
			NextPage: 2,
			LastPage: 3,
		})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.ListDomains(context.Background(), PageParams{})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Domains) != 1 || resp.Domains[0].DomainName != "example.com" {
		t.Errorf("domains = %+v", resp.Domains)
	}
	if resp.NextPage != 2 {
		t.Errorf("NextPage = %d, want 2", resp.NextPage)
	}
}

func TestListDomains_PaginationForwarded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.RawQuery
		if !strings.Contains(q, "page=3") || !strings.Contains(q, "perPage=25") {
			t.Errorf("query = %q, want page=3&perPage=25", q)
		}
		json.NewEncoder(w).Encode(ListDomainsResponse{})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))
	c.ListDomains(context.Background(), PageParams{Page: 3, PerPage: 25})
}

func TestGetDomain(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(Domain{
			DomainName: "example.com",
			Locked:     true,
		})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	d, err := c.GetDomain(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if d.DomainName != "example.com" {
		t.Errorf("DomainName = %q", d.DomainName)
	}
	if !d.Locked {
		t.Error("Locked = false, want true")
	}
}

func TestCreateDomain(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		// Must POST to /core/v1/domains, NOT /core/v1/domains/{name}
		if r.URL.Path != "/core/v1/domains" {
			t.Errorf("path = %s, want /core/v1/domains", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var req CreateDomainRequest
		json.Unmarshal(body, &req)
		if req.Domain.DomainName != "test.com" || req.Years != 1 {
			t.Errorf("body = %+v", req)
		}
		json.NewEncoder(w).Encode(CreateDomainResponse{
			Domain:    &Domain{DomainName: "test.com"},
			Order:     12345,
			TotalPaid: 9.99,
		})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.CreateDomain(context.Background(), &CreateDomainRequest{
		Domain: &Domain{DomainName: "test.com"},
		Years:  1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Domain.DomainName != "test.com" {
		t.Errorf("DomainName = %q", resp.Domain.DomainName)
	}
	if resp.Order != 12345 {
		t.Errorf("Order = %d, want 12345", resp.Order)
	}
}

func TestCheckAvailability_ColonPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify colon is preserved, not encoded to %3A
		if !strings.Contains(r.URL.Path, ":checkAvailability") {
			t.Errorf("path = %s, colon was encoded", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var req CheckAvailabilityRequest
		json.Unmarshal(body, &req)
		if len(req.DomainNames) != 2 {
			t.Errorf("domains = %v", req.DomainNames)
		}
		json.NewEncoder(w).Encode(CheckAvailabilityResponse{
			Results: []*SearchResult{
				{DomainName: "test.com", Purchasable: true},
				{DomainName: "test.net", Purchasable: false},
			},
		})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.CheckAvailability(context.Background(), []string{"test.com", "test.net"})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Results) != 2 {
		t.Fatalf("results = %d, want 2", len(resp.Results))
	}
	if !resp.Results[0].Purchasable {
		t.Error("test.com should be purchasable")
	}
}

func TestSearch_ColonPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, ":search") {
			t.Errorf("path = %s, colon was encoded", r.URL.Path)
		}
		json.NewEncoder(w).Encode(SearchResponse{
			Results: []*SearchResult{{DomainName: "coffee.com"}},
		})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.Search(context.Background(), &SearchRequest{Keyword: "coffee"})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Results) != 1 {
		t.Fatalf("results = %d, want 1", len(resp.Results))
	}
}

func TestLockDomain_ColonPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com:lock" {
			t.Errorf("path = %s, want /core/v1/domains/example.com:lock", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		json.NewEncoder(w).Encode(Domain{DomainName: "example.com", Locked: true})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	d, err := c.LockDomain(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if !d.Locked {
		t.Error("expected locked domain")
	}
}

func TestDeleteDomain(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s, want DELETE", r.Method)
		}
		if r.URL.Path != "/core/v1/domains/example.com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	err := c.DeleteDomain(context.Background(), "example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUnlockDomain(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com:unlock" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(Domain{DomainName: "example.com", Locked: false})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	d, err := c.UnlockDomain(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if d.Locked {
		t.Error("expected unlocked domain")
	}
}

func TestRenewDomain(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com:renew" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var req RenewDomainRequest
		json.Unmarshal(body, &req)
		if req.Years != 2 {
			t.Errorf("Years = %d, want 2", req.Years)
		}
		json.NewEncoder(w).Encode(Domain{DomainName: "example.com", ExpireDate: "2027-01-01"})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	d, err := c.RenewDomain(context.Background(), "example.com", &RenewDomainRequest{Years: 2})
	if err != nil {
		t.Fatal(err)
	}
	if d.ExpireDate != "2027-01-01" {
		t.Errorf("ExpireDate = %q", d.ExpireDate)
	}
}

func TestEnableAutorenew(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com:enableAutorenew" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(Domain{DomainName: "example.com", AutorenewEnabled: true})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	d, err := c.EnableAutorenew(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if !d.AutorenewEnabled {
		t.Error("expected autorenew enabled")
	}
}

func TestDisableAutorenew(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com:disableAutorenew" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(Domain{DomainName: "example.com", AutorenewEnabled: false})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	d, err := c.DisableAutorenew(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if d.AutorenewEnabled {
		t.Error("expected autorenew disabled")
	}
}

func TestSetNameservers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com:setNameservers" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var req SetNameserversRequest
		json.Unmarshal(body, &req)
		if len(req.Nameservers) != 2 || req.Nameservers[0] != "ns1.example.com" {
			t.Errorf("nameservers = %v", req.Nameservers)
		}
		json.NewEncoder(w).Encode(Domain{DomainName: "example.com", Nameservers: req.Nameservers})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	d, err := c.SetNameservers(context.Background(), "example.com", []string{"ns1.example.com", "ns2.example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Nameservers) != 2 {
		t.Errorf("Nameservers = %v", d.Nameservers)
	}
}

func TestSetContacts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com:setContacts" {
			t.Errorf("path = %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		var req struct {
			Contacts Contacts `json:"contacts"`
		}
		if err := json.Unmarshal(body, &req); err != nil {
			t.Error(err)
		}
		contacts := req.Contacts
		if contacts.Registrant == nil || contacts.Registrant.FirstName != "John" {
			t.Errorf("contacts = %+v", contacts)
		}
		json.NewEncoder(w).Encode(Domain{DomainName: "example.com"})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	contact := &Contact{FirstName: "John", LastName: "Doe", Email: "john@example.com"}
	d, err := c.SetContacts(context.Background(), "example.com", &Contacts{Registrant: contact})
	if err != nil {
		t.Fatal(err)
	}
	if d.DomainName != "example.com" {
		t.Errorf("DomainName = %q", d.DomainName)
	}
}

func TestGetAuthCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com:getAuthCode" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		json.NewEncoder(w).Encode(AuthCodeResponse{AuthCode: "ABC123XYZ"})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.GetAuthCode(context.Background(), "example.com")
	if err != nil {
		t.Fatal(err)
	}
	if resp.AuthCode != "ABC123XYZ" {
		t.Errorf("AuthCode = %q", resp.AuthCode)
	}
}

func TestPurchasePrivacy(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com:purchasePrivacy" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(Domain{DomainName: "example.com", PrivacyEnabled: true})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	d, err := c.PurchasePrivacy(context.Background(), "example.com", &PurchasePrivacyRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if !d.PrivacyEnabled {
		t.Error("expected privacy enabled")
	}
}

func TestVerifyContacts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com:verifyContacts" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	err := c.VerifyContacts(context.Background(), "example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
