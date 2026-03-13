package client

import (
	"context"
	"fmt"
)

// ListPremiumDomains returns premium domain listings.
func (c *Client) ListPremiumDomains(ctx context.Context, page PageParams) ([]*PremiumDomain, error) {
	path := "/core/v1/domains:premium" + page.Query()
	var resp struct {
		Domains []*PremiumDomain `json:"domains"`
	}
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("list premium domains: %w", err)
	}
	return resp.Domains, nil
}

// CheckPremium checks if a domain is premium and its pricing.
func (c *Client) CheckPremium(ctx context.Context, domain string) (*PremiumDomain, error) {
	req := map[string]string{"domainName": domain}
	var resp PremiumDomain
	if err := c.Post(ctx, "/core/v1/domains:checkPremium", req, &resp); err != nil {
		return nil, fmt.Errorf("check premium: %w", err)
	}
	return &resp, nil
}
