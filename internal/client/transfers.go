package client

import (
	"context"
	"fmt"
)

// ListTransfers returns all transfers for the account.
func (c *Client) ListTransfers(ctx context.Context, page PageParams) (*ListTransfersResponse, error) {
	path := "/core/v1/transfers" + page.Query()
	var resp ListTransfersResponse
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("list transfers: %w", err)
	}
	return &resp, nil
}

// GetTransfer returns details for a specific transfer.
func (c *Client) GetTransfer(ctx context.Context, domain string) (*Transfer, error) {
	path := fmt.Sprintf("/core/v1/transfers/%s", domain)
	var resp Transfer
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("get transfer: %w", err)
	}
	return &resp, nil
}

// CreateTransfer initiates a domain transfer.
func (c *Client) CreateTransfer(ctx context.Context, req *CreateTransferRequest) (*Transfer, error) {
	var resp Transfer
	if err := c.Post(ctx, "/core/v1/transfers", req, &resp); err != nil {
		return nil, fmt.Errorf("create transfer: %w", err)
	}
	return &resp, nil
}

// CancelTransfer cancels a pending domain transfer.
func (c *Client) CancelTransfer(ctx context.Context, domain string) error {
	path := fmt.Sprintf("/core/v1/transfers/%s:cancel", domain)
	if err := c.Post(ctx, path, nil, nil); err != nil {
		return fmt.Errorf("cancel transfer: %w", err)
	}
	return nil
}
