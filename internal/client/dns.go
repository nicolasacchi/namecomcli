package client

import (
	"context"
	"fmt"
)

// ListRecords returns DNS records for a domain.
func (c *Client) ListRecords(ctx context.Context, domain string, page PageParams) (*ListRecordsResponse, error) {
	path := fmt.Sprintf("/core/v1/domains/%s/records%s", domain, page.Query())
	var resp ListRecordsResponse
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("list records: %w", err)
	}
	return &resp, nil
}

// GetRecord returns a specific DNS record.
func (c *Client) GetRecord(ctx context.Context, domain string, id int32) (*Record, error) {
	path := fmt.Sprintf("/core/v1/domains/%s/records/%d", domain, id)
	var resp Record
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("get record: %w", err)
	}
	return &resp, nil
}

// CreateRecord creates a new DNS record.
func (c *Client) CreateRecord(ctx context.Context, domain string, record *Record) (*Record, error) {
	path := fmt.Sprintf("/core/v1/domains/%s/records", domain)
	var resp Record
	if err := c.Post(ctx, path, record, &resp); err != nil {
		return nil, fmt.Errorf("create record: %w", err)
	}
	return &resp, nil
}

// UpdateRecord updates an existing DNS record.
func (c *Client) UpdateRecord(ctx context.Context, domain string, id int32, record *Record) (*Record, error) {
	path := fmt.Sprintf("/core/v1/domains/%s/records/%d", domain, id)
	var resp Record
	if err := c.Put(ctx, path, record, &resp); err != nil {
		return nil, fmt.Errorf("update record: %w", err)
	}
	return &resp, nil
}

// DeleteRecord deletes a DNS record.
func (c *Client) DeleteRecord(ctx context.Context, domain string, id int32) error {
	path := fmt.Sprintf("/core/v1/domains/%s/records/%d", domain, id)
	if err := c.Delete(ctx, path, nil); err != nil {
		return fmt.Errorf("delete record: %w", err)
	}
	return nil
}
