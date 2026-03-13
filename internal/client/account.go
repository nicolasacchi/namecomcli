package client

import (
	"context"
	"fmt"
)

// GetAccountBalance returns the account credit balance.
func (c *Client) GetAccountBalance(ctx context.Context) (*AccountBalance, error) {
	var resp AccountBalance
	if err := c.Get(ctx, "/core/v1/accountinfo/balance", &resp); err != nil {
		return nil, fmt.Errorf("get account balance: %w", err)
	}
	return &resp, nil
}
