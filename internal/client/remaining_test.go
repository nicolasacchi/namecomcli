package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHello(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/core/v1/hello" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(HelloResponse{
			ServerName: "api.name.com",
			Username:   "testuser",
			Motd:       "Welcome",
			ServerTime: "2024-01-01T00:00:00Z",
		})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.Hello(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if resp.ServerName != "api.name.com" {
		t.Errorf("ServerName = %q", resp.ServerName)
	}
	if resp.Username != "testuser" {
		t.Errorf("Username = %q", resp.Username)
	}
}

func TestHello_Error(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte(`{"message":"Unauthorized"}`))
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	_, err := c.Hello(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "hello") {
		t.Errorf("error should wrap with 'hello': %v", err)
	}
}

func TestGetAccountBalance(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/accountinfo/balance" {
			t.Errorf("path = %s, want /core/v1/accountinfo/balance", r.URL.Path)
		}
		json.NewEncoder(w).Encode(AccountBalance{Balance: 42.50})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.GetAccountBalance(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if resp.Balance != 42.50 {
		t.Errorf("Balance = %f, want 42.50", resp.Balance)
	}
}

func TestListOrders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/orders" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(ListOrdersResponse{
			Orders:   []*Order{{ID: 100, FinalAmount: 9.99, Currency: "USD"}},
			NextPage: 2,
		})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.ListOrders(context.Background(), PageParams{})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Orders) != 1 {
		t.Fatalf("orders = %d, want 1", len(resp.Orders))
	}
	if resp.Orders[0].ID != 100 {
		t.Errorf("ID = %d, want 100", resp.Orders[0].ID)
	}
}

func TestGetOrder(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/orders/12345" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(Order{ID: 12345, FinalAmount: 19.99})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.GetOrder(context.Background(), 12345)
	if err != nil {
		t.Fatal(err)
	}
	if resp.ID != 12345 {
		t.Errorf("ID = %d, want 12345", resp.ID)
	}
}

func TestListRefunds(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/refunds" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(ListRefundsResponse{
			Refunds: []*Refund{{RefundID: 1, Amount: 5.00}},
		})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.ListRefunds(context.Background(), PageParams{})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Refunds) != 1 || resp.Refunds[0].RefundID != 1 {
		t.Errorf("refunds = %+v", resp.Refunds)
	}
}

func TestGetRefund(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/refunds/99" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(Refund{RefundID: 99, Amount: 10.00})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.GetRefund(context.Background(), 99)
	if err != nil {
		t.Fatal(err)
	}
	if resp.RefundID != 99 {
		t.Errorf("RefundID = %d, want 99", resp.RefundID)
	}
}

func TestListTLDPricing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/tldpricing" {
			t.Errorf("path = %s, want /core/v1/tldpricing", r.URL.Path)
		}
		json.NewEncoder(w).Encode(ListTLDPricingResponse{
			Pricing: []*TLDPricing{{TLD: "com", RegistrationPrice: 12.99}},
		})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.ListTLDPricing(context.Background(), PageParams{})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Pricing) != 1 || resp.Pricing[0].TLD != "com" {
		t.Errorf("pricing = %+v", resp.Pricing)
	}
}

func TestGetTLDPricing(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/tldpricing/com" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(TLDPricing{TLD: "com", RegistrationPrice: 12.99, RenewalPrice: 14.99})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.GetTLDPricing(context.Background(), "com")
	if err != nil {
		t.Fatal(err)
	}
	if resp.TLD != "com" {
		t.Errorf("TLD = %q", resp.TLD)
	}
	if resp.RenewalPrice != 14.99 {
		t.Errorf("RenewalPrice = %f", resp.RenewalPrice)
	}
}

func TestListPremiumDomains(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, ":premium") {
			t.Errorf("path = %s, want colon path", r.URL.Path)
		}
		json.NewEncoder(w).Encode(map[string]interface{}{
			"domains": []PremiumDomain{{DomainName: "luxury.com", Price: 999.99}},
		})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.ListPremiumDomains(context.Background(), PageParams{})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Domains) != 1 || resp.Domains[0].DomainName != "luxury.com" {
		t.Errorf("premium = %+v", resp)
	}
}

func TestCheckPremium(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if !strings.Contains(r.URL.Path, ":checkPremium") {
			t.Errorf("path = %s, want colon path", r.URL.Path)
		}
		json.NewEncoder(w).Encode(PremiumDomain{DomainName: "test.com", Price: 500.00})
	}))
	t.Cleanup(srv.Close)
	c := New("u", "t", WithServer(srv.URL))

	resp, err := c.CheckPremium(context.Background(), "test.com")
	if err != nil {
		t.Fatal(err)
	}
	if resp.DomainName != "test.com" {
		t.Errorf("DomainName = %q", resp.DomainName)
	}
	if resp.Price != 500.00 {
		t.Errorf("Price = %f", resp.Price)
	}
}
