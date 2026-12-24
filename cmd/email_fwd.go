package cmd

import (
	"context"
	"fmt"

	"github.com/nicolasacchi/namecomcli/internal/client"
	"github.com/nicolasacchi/namecomcli/internal/output"
	"github.com/spf13/cobra"
)

var emailFwdColumns = []output.Column{
	{Name: "DOMAIN", Field: "domainName"},
	{Name: "FROM", Field: "emailBox"},
	{Name: "TO", Field: "emailTo"},
}

func newEmailFwdCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "email-fwd",
		Short: "Manage email forwarding rules",
		Long:  "List, create, update, and delete email forwarding rules for your domains.",
	}

	cmd.AddCommand(
		newEmailFwdListCmd(app),
		newEmailFwdGetCmd(app),
		newEmailFwdCreateCmd(app),
		newEmailFwdUpdateCmd(app),
		newEmailFwdDeleteCmd(app),
	)

	return cmd
}

func newEmailFwdListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "list <domain>",
		Short:   "List email forwarding rules",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl email-fwd list example.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl email-fwd list %s", args[0]))
			items, err := listPages(app, flagAll, func(p client.PageParams) ([]*client.EmailForwarding, int32, error) {
				resp, err := app.Client.ListEmailForwarding(context.Background(), args[0], p)
				if err != nil {
					return nil, 0, err
				}
				return resp.EmailForwarding, resp.NextPage, nil
			})
			if err != nil {
				return err
			}
			return app.Output.Print(items, emailFwdColumns)
		},
	}
}

func newEmailFwdGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "get <domain> <email-box>",
		Short:   "Get an email forwarding rule",
		Args:    cobra.ExactArgs(2),
		Example: `  namectl email-fwd get example.com info`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl email-fwd get %s %s", args[0], args[1]))
			fwd, err := app.Client.GetEmailForwarding(context.Background(), args[0], args[1])
			if err != nil {
				return err
			}
			return app.Output.Print(fwd, emailFwdColumns)
		},
	}
}

func newEmailFwdCreateCmd(app *App) *cobra.Command {
	var emailBox, emailTo string

	cmd := &cobra.Command{
		Use:     "create <domain>",
		Short:   "Create an email forwarding rule",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl email-fwd create example.com --from info --to user@gmail.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl email-fwd create %s", args[0]))
			fwd := &client.EmailForwarding{
				EmailBox: emailBox,
				EmailTo:  emailTo,
			}
			if err := app.confirm(fmt.Sprintf("Create email forward %s@%s → %s?", emailBox, args[0], emailTo)); err != nil {
				return err
			}
			created, err := app.Client.CreateEmailForwarding(context.Background(), args[0], fwd)
			if err != nil {
				return err
			}
			app.Output.Success("Email forwarding created")
			return app.Output.Print(created, emailFwdColumns)
		},
	}

	cmd.Flags().StringVar(&emailBox, "from", "", "Email box name (e.g., info, support)")
	cmd.Flags().StringVar(&emailTo, "to", "", "Destination email address")
	mustRequire(cmd, "from", "to")
	return cmd
}

func newEmailFwdUpdateCmd(app *App) *cobra.Command {
	var emailTo string

	cmd := &cobra.Command{
		Use:     "update <domain> <email-box>",
		Short:   "Update an email forwarding rule",
		Args:    cobra.ExactArgs(2),
		Example: `  namectl email-fwd update example.com info --to newemail@gmail.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl email-fwd update %s %s", args[0], args[1]))
			fwd := &client.EmailForwarding{
				EmailBox: args[1],
				EmailTo:  emailTo,
			}
			if err := app.confirm(fmt.Sprintf("Update email forward %s@%s → %s?", args[1], args[0], emailTo)); err != nil {
				return err
			}
			updated, err := app.Client.UpdateEmailForwarding(context.Background(), args[0], args[1], fwd)
			if err != nil {
				return err
			}
			app.Output.Success("Email forwarding updated")
			return app.Output.Print(updated, emailFwdColumns)
		},
	}

	cmd.Flags().StringVar(&emailTo, "to", "", "New destination email address")
	mustRequire(cmd, "to")
	return cmd
}

func newEmailFwdDeleteCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "delete <domain> <email-box>",
		Short:   "Delete an email forwarding rule",
		Args:    cobra.ExactArgs(2),
		Example: `  namectl email-fwd delete example.com info --yes`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl email-fwd delete %s %s", args[0], args[1]))
			if err := app.confirm(fmt.Sprintf("Delete email forward %s@%s?", args[1], args[0])); err != nil {
				return err
			}
			if err := app.Client.DeleteEmailForwarding(context.Background(), args[0], args[1]); err != nil {
				return err
			}
			app.Output.Success("Email forwarding deleted")
			return nil
		},
	}
}
