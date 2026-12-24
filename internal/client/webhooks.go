package client

import (
	"context"
	"fmt"
)

// ListWebhooks returns all webhooks.
func (c *Client) ListWebhooks(ctx context.Context, page PageParams) (*ListWebhooksResponse, error) {
	path := "/core/v1/webhooks" + page.Query()
	var resp ListWebhooksResponse
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("list webhooks: %w", err)
	}
	return &resp, nil
}

// GetWebhook returns a specific webhook.
func (c *Client) GetWebhook(ctx context.Context, id int32) (*Webhook, error) {
	path := fmt.Sprintf("/core/v1/webhooks/%d", id)
	var resp Webhook
	if err := c.Get(ctx, path, &resp); err != nil {
		return nil, fmt.Errorf("get webhook: %w", err)
	}
	return &resp, nil
}

// CreateWebhook creates a webhook.
func (c *Client) CreateWebhook(ctx context.Context, wh *Webhook) (*Webhook, error) {
	var resp Webhook
	if err := c.Post(ctx, "/core/v1/webhooks", wh, &resp); err != nil {
		return nil, fmt.Errorf("create webhook: %w", err)
	}
	return &resp, nil
}

// UpdateWebhook updates a webhook.
func (c *Client) UpdateWebhook(ctx context.Context, id int32, wh *WebhookUpdate) (*Webhook, error) {
	path := fmt.Sprintf("/core/v1/webhooks/%d", id)
	var resp Webhook
	if err := c.Put(ctx, path, wh, &resp); err != nil {
		return nil, fmt.Errorf("update webhook: %w", err)
	}
	return &resp, nil
}

// DeleteWebhook deletes a webhook.
func (c *Client) DeleteWebhook(ctx context.Context, id int32) error {
	path := fmt.Sprintf("/core/v1/webhooks/%d", id)
	if err := c.Delete(ctx, path, nil); err != nil {
		return fmt.Errorf("delete webhook: %w", err)
	}
	return nil
}
