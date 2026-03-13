package client

import (
	"context"
	"fmt"
)

// ListVanityNameservers returns vanity nameservers for a domain.
func (c *Client) ListVanityNameservers(ctx context.Context, domain string, page PageParams) (*ListVanityNameserversResponse, error) {
	path := fmt.Sprintf("/core/v1/domains/%s/vanity_nameservers%s", domain, page.Query())
	var resp ListVanityNameserversResponse
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("list vanity nameservers: %w", err)
	}
	return &resp, nil
}

// GetVanityNameserver returns a specific vanity nameserver.
func (c *Client) GetVanityNameserver(ctx context.Context, domain, hostname string) (*VanityNameserver, error) {
	path := fmt.Sprintf("/core/v1/domains/%s/vanity_nameservers/%s", domain, hostname)
	var resp VanityNameserver
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("get vanity nameserver: %w", err)
	}
	return &resp, nil
}

// CreateVanityNameserver creates a vanity nameserver.
func (c *Client) CreateVanityNameserver(ctx context.Context, domain string, ns *VanityNameserver) (*VanityNameserver, error) {
	path := fmt.Sprintf("/core/v1/domains/%s/vanity_nameservers", domain)
	var resp VanityNameserver
	if err := c.Post(ctx, path, ns, &resp); err != nil {
		return nil, fmt.Errorf("create vanity nameserver: %w", err)
	}
	return &resp, nil
}

// UpdateVanityNameserver updates a vanity nameserver.
func (c *Client) UpdateVanityNameserver(ctx context.Context, domain, hostname string, ns *VanityNameserver) (*VanityNameserver, error) {
	path := fmt.Sprintf("/core/v1/domains/%s/vanity_nameservers/%s", domain, hostname)
	var resp VanityNameserver
	if err := c.Put(ctx, path, ns, &resp); err != nil {
		return nil, fmt.Errorf("update vanity nameserver: %w", err)
	}
	return &resp, nil
}

// DeleteVanityNameserver deletes a vanity nameserver.
func (c *Client) DeleteVanityNameserver(ctx context.Context, domain, hostname string) error {
	path := fmt.Sprintf("/core/v1/domains/%s/vanity_nameservers/%s", domain, hostname)
	if err := c.Delete(ctx, path, nil); err != nil {
		return fmt.Errorf("delete vanity nameserver: %w", err)
	}
	return nil
}
