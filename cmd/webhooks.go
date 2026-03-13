package cmd

import (
	"context"
	"fmt"
	"strconv"

	"github.com/nicolasacchi/namecomcli/internal/client"
	"github.com/nicolasacchi/namecomcli/internal/confirm"
	"github.com/nicolasacchi/namecomcli/internal/output"
	"github.com/spf13/cobra"
)

var webhookColumns = []output.Column{
	{Name: "ID", Field: "id"},
	{Name: "URL", Field: "url"},
	{Name: "EVENTS", Field: "event_types"},
}

func newWebhooksCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "webhooks",
		Short: "Manage webhooks",
		Long:  "List, create, update, and delete webhook subscriptions.",
	}

	cmd.AddCommand(
		newWebhooksListCmd(app),
		newWebhooksGetCmd(app),
		newWebhooksCreateCmd(app),
		newWebhooksUpdateCmd(app),
		newWebhooksDeleteCmd(app),
	)

	return cmd
}

func newWebhooksListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Short:   "List all webhooks",
		Example: `  namectl webhooks list`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand("namectl webhooks list")
			resp, err := app.Client.ListWebhooks(context.Background(), app.PageParams())
			if err != nil {
				return err
			}
			return app.Output.Print(resp.Webhooks, webhookColumns)
		},
	}
}

func newWebhooksGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "get <id>",
		Short:   "Get a webhook",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl webhooks get 12345`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl webhooks get %s", args[0]))
			id, err := strconv.ParseInt(args[0], 10, 32)
			if err != nil {
				return fmt.Errorf("invalid webhook ID: %s", args[0])
			}
			wh, err := app.Client.GetWebhook(context.Background(), int32(id))
			if err != nil {
				return err
			}
			return app.Output.Print(wh, webhookColumns)
		},
	}
}

func newWebhooksCreateCmd(app *App) *cobra.Command {
	var url string
	var events []string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a webhook",
		Example: `  namectl webhooks create --url https://example.com/hook --event domain.lock.status_change`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand("namectl webhooks create")
			wh := &client.Webhook{
				URL:       url,
				EventType: events,
			}
			if !confirm.Ask(
				fmt.Sprintf("Create webhook for %s?", url),
				app.AutoYes,
			) {
				return fmt.Errorf("cancelled")
			}
			created, err := app.Client.CreateWebhook(context.Background(), wh)
			if err != nil {
				return err
			}
			app.Output.Success("Webhook created (ID: %d)", created.ID)
			return app.Output.Print(created, webhookColumns)
		},
	}

	cmd.Flags().StringVar(&url, "url", "", "Webhook URL")
	cmd.Flags().StringSliceVar(&events, "event", nil, "Event types to subscribe to")
	cmd.MarkFlagRequired("url")
	return cmd
}

func newWebhooksUpdateCmd(app *App) *cobra.Command {
	var url string
	var events []string

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a webhook",
		Args:  cobra.ExactArgs(1),
		Example: `  namectl webhooks update 12345 --url https://new.example.com/hook`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl webhooks update %s", args[0]))
			id, err := strconv.ParseInt(args[0], 10, 32)
			if err != nil {
				return fmt.Errorf("invalid webhook ID: %s", args[0])
			}
			wh := &client.Webhook{
				URL:       url,
				EventType: events,
			}
			if !confirm.Ask(
				fmt.Sprintf("Update webhook %d?", id),
				app.AutoYes,
			) {
				return fmt.Errorf("cancelled")
			}
			updated, err := app.Client.UpdateWebhook(context.Background(), int32(id), wh)
			if err != nil {
				return err
			}
			app.Output.Success("Webhook updated")
			return app.Output.Print(updated, webhookColumns)
		},
	}

	cmd.Flags().StringVar(&url, "url", "", "Webhook URL")
	cmd.Flags().StringSliceVar(&events, "event", nil, "Event types")
	return cmd
}

func newWebhooksDeleteCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "delete <id>",
		Short:   "Delete a webhook",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl webhooks delete 12345 --yes`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl webhooks delete %s", args[0]))
			id, err := strconv.ParseInt(args[0], 10, 32)
			if err != nil {
				return fmt.Errorf("invalid webhook ID: %s", args[0])
			}
			if !confirm.Ask(
				fmt.Sprintf("Delete webhook %d?", id),
				app.AutoYes,
			) {
				return fmt.Errorf("cancelled")
			}
			if err := app.Client.DeleteWebhook(context.Background(), int32(id)); err != nil {
				return err
			}
			app.Output.Success("Webhook deleted")
			return nil
		},
	}
}
