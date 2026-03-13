package client

import (
	"context"
	"fmt"
)

// ListTLDPricing returns pricing for all TLDs.
func (c *Client) ListTLDPricing(ctx context.Context, page PageParams) (*ListTLDPricingResponse, error) {
	path := "/core/v1/tldpricing" + page.Query()
	var resp ListTLDPricingResponse
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("list tld pricing: %w", err)
	}
	return &resp, nil
}

// GetTLDPricing returns pricing for a specific TLD.
func (c *Client) GetTLDPricing(ctx context.Context, tld string) (*TLDPricing, error) {
	path := fmt.Sprintf("/core/v1/tldpricing/%s", tld)
	var resp TLDPricing
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("get tld pricing: %w", err)
	}
	return &resp, nil
}
