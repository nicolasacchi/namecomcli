package client

import (
	"context"
	"fmt"
)

// ListURLForwarding returns URL forwarding rules for a domain.
func (c *Client) ListURLForwarding(ctx context.Context, domain string, page PageParams) (*ListURLForwardingResponse, error) {
	path := fmt.Sprintf("/core/v1/domains/%s/url/forwarding%s", domain, page.Query())
	var resp ListURLForwardingResponse
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("list url forwarding: %w", err)
	}
	return &resp, nil
}

// GetURLForwarding returns a specific URL forwarding rule.
func (c *Client) GetURLForwarding(ctx context.Context, domain, host string) (*URLForwarding, error) {
	path := fmt.Sprintf("/core/v1/domains/%s/url/forwarding/%s", domain, host)
	var resp URLForwarding
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("get url forwarding: %w", err)
	}
	return &resp, nil
}

// CreateURLForwarding creates a URL forwarding rule.
func (c *Client) CreateURLForwarding(ctx context.Context, domain string, fwd *URLForwarding) (*URLForwarding, error) {
	path := fmt.Sprintf("/core/v1/domains/%s/url/forwarding", domain)
	var resp URLForwarding
	if err := c.Post(ctx, path, fwd, &resp); err != nil {
		return nil, fmt.Errorf("create url forwarding: %w", err)
	}
	return &resp, nil
}

// UpdateURLForwarding updates a URL forwarding rule.
func (c *Client) UpdateURLForwarding(ctx context.Context, domain, host string, fwd *URLForwardingUpdate) (*URLForwarding, error) {
	path := fmt.Sprintf("/core/v1/domains/%s/url/forwarding/%s", domain, host)
	var resp URLForwarding
	if err := c.Put(ctx, path, fwd, &resp); err != nil {
		return nil, fmt.Errorf("update url forwarding: %w", err)
	}
	return &resp, nil
}

// DeleteURLForwarding deletes a URL forwarding rule.
func (c *Client) DeleteURLForwarding(ctx context.Context, domain, host string) error {
	path := fmt.Sprintf("/core/v1/domains/%s/url/forwarding/%s", domain, host)
	if err := c.Delete(ctx, path, nil); err != nil {
		return fmt.Errorf("delete url forwarding: %w", err)
	}
	return nil
}
