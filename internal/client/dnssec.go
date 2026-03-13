package client

import (
	"context"
	"fmt"
)

// ListDNSSEC returns DNSSEC records for a domain.
func (c *Client) ListDNSSEC(ctx context.Context, domain string, page PageParams) (*ListDNSSECResponse, error) {
	path := fmt.Sprintf("/core/v1/domains/%s/dnssec%s", domain, page.Query())
	var resp ListDNSSECResponse
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("list dnssec: %w", err)
	}
	return &resp, nil
}

// GetDNSSEC returns a specific DNSSEC record.
func (c *Client) GetDNSSEC(ctx context.Context, domain string, id int32) (*DNSSEC, error) {
	path := fmt.Sprintf("/core/v1/domains/%s/dnssec/%d", domain, id)
	var resp DNSSEC
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("get dnssec: %w", err)
	}
	return &resp, nil
}

// CreateDNSSEC creates a DNSSEC record.
func (c *Client) CreateDNSSEC(ctx context.Context, domain string, ds *DNSSEC) (*DNSSEC, error) {
	path := fmt.Sprintf("/core/v1/domains/%s/dnssec", domain)
	var resp DNSSEC
	if err := c.Post(ctx, path, ds, &resp); err != nil {
		return nil, fmt.Errorf("create dnssec: %w", err)
	}
	return &resp, nil
}

// DeleteDNSSEC deletes a DNSSEC record.
func (c *Client) DeleteDNSSEC(ctx context.Context, domain string, id int32) error {
	path := fmt.Sprintf("/core/v1/domains/%s/dnssec/%d", domain, id)
	if err := c.Delete(ctx, path, nil); err != nil {
		return fmt.Errorf("delete dnssec: %w", err)
	}
	return nil
}
