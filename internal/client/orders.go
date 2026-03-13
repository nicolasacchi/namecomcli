package client

import (
	"context"
	"fmt"
)

// ListOrders returns all orders for the account.
func (c *Client) ListOrders(ctx context.Context, page PageParams) (*ListOrdersResponse, error) {
	path := "/core/v1/orders" + page.Query()
	var resp ListOrdersResponse
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	return &resp, nil
}

// GetOrder returns a specific order.
func (c *Client) GetOrder(ctx context.Context, id int64) (*Order, error) {
	path := fmt.Sprintf("/core/v1/orders/%d", id)
	var resp Order
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("get order: %w", err)
	}
	return &resp, nil
}
