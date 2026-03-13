package client

import (
	"context"
	"fmt"
)

// ListEmailForwarding returns email forwarding rules for a domain.
func (c *Client) ListEmailForwarding(ctx context.Context, domain string, page PageParams) (*ListEmailForwardingResponse, error) {
	path := fmt.Sprintf("/core/v1/domains/%s/email/forwarding%s", domain, page.Query())
	var resp ListEmailForwardingResponse
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("list email forwarding: %w", err)
	}
	return &resp, nil
}

// GetEmailForwarding returns a specific email forwarding rule.
func (c *Client) GetEmailForwarding(ctx context.Context, domain, emailBox string) (*EmailForwarding, error) {
	path := fmt.Sprintf("/core/v1/domains/%s/email/forwarding/%s", domain, emailBox)
	var resp EmailForwarding
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("get email forwarding: %w", err)
	}
	return &resp, nil
}

// CreateEmailForwarding creates an email forwarding rule.
func (c *Client) CreateEmailForwarding(ctx context.Context, domain string, fwd *EmailForwarding) (*EmailForwarding, error) {
	path := fmt.Sprintf("/core/v1/domains/%s/email/forwarding", domain)
	var resp EmailForwarding
	if err := c.Post(ctx, path, fwd, &resp); err != nil {
		return nil, fmt.Errorf("create email forwarding: %w", err)
	}
	return &resp, nil
}

// UpdateEmailForwarding updates an email forwarding rule.
func (c *Client) UpdateEmailForwarding(ctx context.Context, domain, emailBox string, fwd *EmailForwarding) (*EmailForwarding, error) {
	path := fmt.Sprintf("/core/v1/domains/%s/email/forwarding/%s", domain, emailBox)
	var resp EmailForwarding
	if err := c.Put(ctx, path, fwd, &resp); err != nil {
		return nil, fmt.Errorf("update email forwarding: %w", err)
	}
	return &resp, nil
}

// DeleteEmailForwarding deletes an email forwarding rule.
func (c *Client) DeleteEmailForwarding(ctx context.Context, domain, emailBox string) error {
	path := fmt.Sprintf("/core/v1/domains/%s/email/forwarding/%s", domain, emailBox)
	if err := c.Delete(ctx, path, nil); err != nil {
		return fmt.Errorf("delete email forwarding: %w", err)
	}
	return nil
}
