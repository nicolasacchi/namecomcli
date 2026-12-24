package client

import (
	"context"
	"fmt"
)

// ListDomains returns all domains for the account.
func (c *Client) ListDomains(ctx context.Context, page PageParams) (*ListDomainsResponse, error) {
	path := "/core/v1/domains" + page.Query()
	var resp ListDomainsResponse
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("list domains: %w", err)
	}
	return &resp, nil
}

// GetDomain returns details for a specific domain.
func (c *Client) GetDomain(ctx context.Context, domain string) (*Domain, error) {
	path := fmt.Sprintf("/core/v1/domains/%s", domain)
	var resp Domain
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("get domain: %w", err)
	}
	return &resp, nil
}

// CreateDomainResponse wraps the response from domain creation.
type CreateDomainResponse struct {
	Domain    *Domain `json:"domain"`
	Order     int64   `json:"order,omitempty"`
	TotalPaid float64 `json:"totalPaid,omitempty"`
}

// CreateDomain registers a new domain.
func (c *Client) CreateDomain(ctx context.Context, req *CreateDomainRequest) (*CreateDomainResponse, error) {
	var resp CreateDomainResponse
	if err := c.Post(ctx, "/core/v1/domains", req, &resp); err != nil {
		return nil, fmt.Errorf("create domain: %w", err)
	}
	return &resp, nil
}

// DeleteDomain deletes a domain registration.
func (c *Client) DeleteDomain(ctx context.Context, domain string) error {
	path := fmt.Sprintf("/core/v1/domains/%s", domain)
	if err := c.Delete(ctx, path, nil); err != nil {
		return fmt.Errorf("delete domain: %w", err)
	}
	return nil
}

// CheckAvailability checks availability of one or more domains.
func (c *Client) CheckAvailability(ctx context.Context, domains []string) (*CheckAvailabilityResponse, error) {
	req := &CheckAvailabilityRequest{DomainNames: domains}
	var resp CheckAvailabilityResponse
	if err := c.Post(ctx, "/core/v1/domains:checkAvailability", req, &resp); err != nil {
		return nil, fmt.Errorf("check availability: %w", err)
	}
	return &resp, nil
}

// Search searches for available domains by keyword.
func (c *Client) Search(ctx context.Context, req *SearchRequest) (*SearchResponse, error) {
	var resp SearchResponse
	if err := c.Post(ctx, "/core/v1/domains:search", req, &resp); err != nil {
		return nil, fmt.Errorf("search domains: %w", err)
	}
	return &resp, nil
}

// RenewDomain renews a domain registration.
func (c *Client) RenewDomain(ctx context.Context, domain string, req *RenewDomainRequest) (*Domain, error) {
	path := fmt.Sprintf("/core/v1/domains/%s:renew", domain)
	var resp Domain
	if err := c.Post(ctx, path, req, &resp); err != nil {
		return nil, fmt.Errorf("renew domain: %w", err)
	}
	return &resp, nil
}

// LockDomain locks a domain to prevent transfers.
func (c *Client) LockDomain(ctx context.Context, domain string) (*Domain, error) {
	path := fmt.Sprintf("/core/v1/domains/%s:lock", domain)
	var resp Domain
	if err := c.Post(ctx, path, nil, &resp); err != nil {
		return nil, fmt.Errorf("lock domain: %w", err)
	}
	return &resp, nil
}

// UnlockDomain unlocks a domain.
func (c *Client) UnlockDomain(ctx context.Context, domain string) (*Domain, error) {
	path := fmt.Sprintf("/core/v1/domains/%s:unlock", domain)
	var resp Domain
	if err := c.Post(ctx, path, nil, &resp); err != nil {
		return nil, fmt.Errorf("unlock domain: %w", err)
	}
	return &resp, nil
}

// EnableAutorenew enables auto-renewal for a domain.
func (c *Client) EnableAutorenew(ctx context.Context, domain string) (*Domain, error) {
	path := fmt.Sprintf("/core/v1/domains/%s:enableAutorenew", domain)
	var resp Domain
	if err := c.Post(ctx, path, nil, &resp); err != nil {
		return nil, fmt.Errorf("enable autorenew: %w", err)
	}
	return &resp, nil
}

// DisableAutorenew disables auto-renewal for a domain.
func (c *Client) DisableAutorenew(ctx context.Context, domain string) (*Domain, error) {
	path := fmt.Sprintf("/core/v1/domains/%s:disableAutorenew", domain)
	var resp Domain
	if err := c.Post(ctx, path, nil, &resp); err != nil {
		return nil, fmt.Errorf("disable autorenew: %w", err)
	}
	return &resp, nil
}

// SetNameservers sets nameservers for a domain.
func (c *Client) SetNameservers(ctx context.Context, domain string, nameservers []string) (*Domain, error) {
	path := fmt.Sprintf("/core/v1/domains/%s:setNameservers", domain)
	req := &SetNameserversRequest{Nameservers: nameservers}
	var resp Domain
	if err := c.Post(ctx, path, req, &resp); err != nil {
		return nil, fmt.Errorf("set nameservers: %w", err)
	}
	return &resp, nil
}

// SetContacts replaces all the contacts of a domain.
func (c *Client) SetContacts(ctx context.Context, domain string, contacts *Contacts) (*Domain, error) {
	path := fmt.Sprintf("/core/v1/domains/%s:setContacts", domain)
	var resp Domain
	body := map[string]*Contacts{"contacts": contacts}
	if err := c.Post(ctx, path, body, &resp); err != nil {
		return nil, fmt.Errorf("set contacts: %w", err)
	}
	return &resp, nil
}

// GetAuthCode retrieves the EPP auth code for a domain transfer.
func (c *Client) GetAuthCode(ctx context.Context, domain string) (*AuthCodeResponse, error) {
	path := fmt.Sprintf("/core/v1/domains/%s:getAuthCode", domain)
	var resp AuthCodeResponse
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("get auth code: %w", err)
	}
	return &resp, nil
}

// PurchasePrivacy enables whois privacy for a domain.
func (c *Client) PurchasePrivacy(ctx context.Context, domain string, req *PurchasePrivacyRequest) (*Domain, error) {
	path := fmt.Sprintf("/core/v1/domains/%s:purchasePrivacy", domain)
	var resp Domain
	if err := c.Post(ctx, path, req, &resp); err != nil {
		return nil, fmt.Errorf("purchase privacy: %w", err)
	}
	return &resp, nil
}

// VerifyContacts triggers contact verification for a domain.
func (c *Client) VerifyContacts(ctx context.Context, domain string) error {
	path := fmt.Sprintf("/core/v1/domains/%s:verifyContacts", domain)
	if err := c.Post(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("verify contacts: %w", err)
	}
	return nil
}
