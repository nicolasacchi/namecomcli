package cmd

import (
	"context"
	"fmt"

	"github.com/nicolasacchi/namecomcli/internal/client"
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

const urlFwdTypeUsage = "Forwarding type: redirect (301), 302, masked"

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
			items, err := listPages(app, flagAll, func(p client.PageParams) ([]*client.URLForwarding, int32, error) {
				resp, err := app.Client.ListURLForwarding(context.Background(), args[0], p)
				if err != nil {
					return nil, 0, err
				}
				return resp.URLForwarding, resp.NextPage, nil
			})
			if err != nil {
				return err
			}
			return app.Output.Print(items, urlFwdColumns)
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
	var host, forwardsTo, fwdType, title, meta string

	cmd := &cobra.Command{
		Use:     "create <domain>",
		Short:   "Create a URL forwarding rule",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl url-fwd create example.com --host www --forwards-to https://other.com --type redirect`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl url-fwd create %s", args[0]))
			fwd := &client.URLForwarding{
				Host:       host,
				ForwardsTo: forwardsTo,
				Type:       fwdType,
				Title:      title,
				Meta:       meta,
			}
			if err := app.confirm(fmt.Sprintf("Create URL forward %s.%s → %s?", host, args[0], forwardsTo)); err != nil {
				return err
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
	cmd.Flags().StringVar(&fwdType, "type", "redirect", urlFwdTypeUsage)
	cmd.Flags().StringVar(&title, "title", "", "Page title (for type masked)")
	cmd.Flags().StringVar(&meta, "meta", "", "Meta tags of the page (for type masked)")
	mustRequire(cmd, "host", "forwards-to")
	return cmd
}

func newURLFwdUpdateCmd(app *App) *cobra.Command {
	var forwardsTo, fwdType, title, meta string

	cmd := &cobra.Command{
		Use:     "update <domain> <host>",
		Short:   "Update a URL forwarding rule",
		Long:    "Update a URL forwarding rule. Only the given fields are sent, the others stay as they are.",
		Args:    cobra.ExactArgs(2),
		Example: `  namectl url-fwd update example.com www --forwards-to https://new.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl url-fwd update %s %s", args[0], args[1]))
			fwd := &client.URLForwardingUpdate{}
			changed := false
			for _, f := range []struct {
				flag  string
				value *string
				dst   **string
			}{
				{"forwards-to", &forwardsTo, &fwd.ForwardsTo},
				{"type", &fwdType, &fwd.Type},
				{"title", &title, &fwd.Title},
				{"meta", &meta, &fwd.Meta},
			} {
				if cmd.Flags().Changed(f.flag) {
					*f.dst = f.value
					changed = true
				}
			}
			if !changed {
				return fmt.Errorf("nothing to change: give --forwards-to, --type, --title or --meta")
			}
			if (fwd.ForwardsTo != nil && forwardsTo == "") || (fwd.Type != nil && fwdType == "") {
				return fmt.Errorf("--forwards-to and --type cannot be empty")
			}
			if err := app.confirm(fmt.Sprintf("Update URL forward %s.%s?", args[1], args[0])); err != nil {
				return err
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
	cmd.Flags().StringVar(&fwdType, "type", "", urlFwdTypeUsage)
	cmd.Flags().StringVar(&title, "title", "", "Page title (for type masked)")
	cmd.Flags().StringVar(&meta, "meta", "", "Meta tags of the page (for type masked)")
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
			if err := app.confirm(fmt.Sprintf("Delete URL forward %s.%s?", args[1], args[0])); err != nil {
				return err
			}
			if err := app.Client.DeleteURLForwarding(context.Background(), args[0], args[1]); err != nil {
				return err
			}
			app.Output.Success("URL forwarding deleted")
			return nil
		},
	}
}
