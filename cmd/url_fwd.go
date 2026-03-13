package cmd

import (
	"context"
	"fmt"

	"github.com/nicolasacchi/namecomcli/internal/client"
	"github.com/nicolasacchi/namecomcli/internal/confirm"
	"github.com/nicolasacchi/namecomcli/internal/output"
	"github.com/spf13/cobra"
)

var urlFwdColumns = []output.Column{
	{Name: "DOMAIN", Field: "domainName"},
	{Name: "HOST", Field: "host"},
	{Name: "FORWARDS TO", Field: "forwardsTo"},
	{Name: "TYPE", Field: "type"},
	{Name: "TITLE", Field: "title", WideOnly: true},
}

func newURLFwdCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "url-fwd",
		Short: "Manage URL forwarding rules",
		Long:  "List, create, update, and delete URL forwarding rules for your domains.",
	}

	cmd.AddCommand(
		newURLFwdListCmd(app),
		newURLFwdGetCmd(app),
		newURLFwdCreateCmd(app),
		newURLFwdUpdateCmd(app),
		newURLFwdDeleteCmd(app),
	)

	return cmd
}

func newURLFwdListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "list <domain>",
		Short:   "List URL forwarding rules",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl url-fwd list example.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl url-fwd list %s", args[0]))
			resp, err := app.Client.ListURLForwarding(context.Background(), args[0], app.PageParams())
			if err != nil {
				return err
			}
			return app.Output.Print(resp.URLForwarding, urlFwdColumns)
		},
	}
}

func newURLFwdGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "get <domain> <host>",
		Short:   "Get a URL forwarding rule",
		Args:    cobra.ExactArgs(2),
		Example: `  namectl url-fwd get example.com www`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl url-fwd get %s %s", args[0], args[1]))
			fwd, err := app.Client.GetURLForwarding(context.Background(), args[0], args[1])
			if err != nil {
				return err
			}
			return app.Output.Print(fwd, urlFwdColumns)
		},
	}
}

func newURLFwdCreateCmd(app *App) *cobra.Command {
	var host, forwardsTo, fwdType, title string

	cmd := &cobra.Command{
		Use:   "create <domain>",
		Short: "Create a URL forwarding rule",
		Args:  cobra.ExactArgs(1),
		Example: `  namectl url-fwd create example.com --host www --forwards-to https://other.com --type redirect`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl url-fwd create %s", args[0]))
			fwd := &client.URLForwarding{
				Host:       host,
				ForwardsTo: forwardsTo,
				Type:       fwdType,
				Title:      title,
			}
			if !confirm.Ask(
				fmt.Sprintf("Create URL forward %s.%s → %s?", host, args[0], forwardsTo),
				app.AutoYes,
			) {
				return fmt.Errorf("cancelled")
			}
			created, err := app.Client.CreateURLForwarding(context.Background(), args[0], fwd)
			if err != nil {
				return err
			}
			app.Output.Success("URL forwarding created")
			return app.Output.Print(created, urlFwdColumns)
		},
	}

	cmd.Flags().StringVar(&host, "host", "", "Host name (e.g., www, @)")
	cmd.Flags().StringVar(&forwardsTo, "forwards-to", "", "Destination URL")
	cmd.Flags().StringVar(&fwdType, "type", "redirect", "Forwarding type (redirect, masking)")
	cmd.Flags().StringVar(&title, "title", "", "Page title (for masking type)")
	cmd.MarkFlagRequired("host")
	cmd.MarkFlagRequired("forwards-to")
	return cmd
}

func newURLFwdUpdateCmd(app *App) *cobra.Command {
	var forwardsTo, fwdType, title string

	cmd := &cobra.Command{
		Use:   "update <domain> <host>",
		Short: "Update a URL forwarding rule",
		Args:  cobra.ExactArgs(2),
		Example: `  namectl url-fwd update example.com www --forwards-to https://new.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl url-fwd update %s %s", args[0], args[1]))
			fwd := &client.URLForwarding{
				Host:       args[1],
				ForwardsTo: forwardsTo,
				Type:       fwdType,
				Title:      title,
			}
			if !confirm.Ask(
				fmt.Sprintf("Update URL forward %s.%s?", args[1], args[0]),
				app.AutoYes,
			) {
				return fmt.Errorf("cancelled")
			}
			updated, err := app.Client.UpdateURLForwarding(context.Background(), args[0], args[1], fwd)
			if err != nil {
				return err
			}
			app.Output.Success("URL forwarding updated")
			return app.Output.Print(updated, urlFwdColumns)
		},
	}

	cmd.Flags().StringVar(&forwardsTo, "forwards-to", "", "Destination URL")
	cmd.Flags().StringVar(&fwdType, "type", "", "Forwarding type")
	cmd.Flags().StringVar(&title, "title", "", "Page title")
	return cmd
}

func newURLFwdDeleteCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "delete <domain> <host>",
		Short:   "Delete a URL forwarding rule",
		Args:    cobra.ExactArgs(2),
		Example: `  namectl url-fwd delete example.com www --yes`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl url-fwd delete %s %s", args[0], args[1]))
			if !confirm.Ask(
				fmt.Sprintf("Delete URL forward %s.%s?", args[1], args[0]),
				app.AutoYes,
			) {
				return fmt.Errorf("cancelled")
			}
			if err := app.Client.DeleteURLForwarding(context.Background(), args[0], args[1]); err != nil {
				return err
			}
			app.Output.Success("URL forwarding deleted")
			return nil
		},
	}
}
