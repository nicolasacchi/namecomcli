package client

import (
	"context"
	"fmt"
)

// ListRefunds returns all refunds for the account.
func (c *Client) ListRefunds(ctx context.Context, page PageParams) (*ListRefundsResponse, error) {
	path := "/core/v1/refunds" + page.Query()
	var resp ListRefundsResponse
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("list refunds: %w", err)
	}
	return &resp, nil
}

// GetRefund returns a specific refund.
func (c *Client) GetRefund(ctx context.Context, id int32) (*Refund, error) {
	path := fmt.Sprintf("/core/v1/refunds/%d", id)
	var resp Refund
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("get refund: %w", err)
	}
	return &resp, nil
}
