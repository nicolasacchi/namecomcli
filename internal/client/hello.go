package client

import (
	"context"
	"fmt"
)

// Hello calls GET /core/v1/hello to test connectivity and authentication.
func (c *Client) Hello(ctx context.Context) (*HelloResponse, error) {
	var resp HelloResponse
	if err := c.Get(ctx, "/core/v1/hello", &resp); err != nil {
		return nil, fmt.Errorf("hello: %w", err)
	}
	return &resp, nil
}
