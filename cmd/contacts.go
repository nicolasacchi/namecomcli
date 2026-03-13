package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

func newContactsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "contacts",
		Short: "Manage domain contacts",
		Long:  "Verify domain contacts for ICANN compliance.",
	}

	cmd.AddCommand(
		newContactsVerifyCmd(app),
	)

	return cmd
}

func newContactsVerifyCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "verify <domain>",
		Short:   "Trigger contact verification for a domain",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl contacts verify example.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl contacts verify %s", args[0]))
			if err := app.Client.VerifyContacts(context.Background(), args[0]); err != nil {
				return err
			}
			app.Output.Success("Contact verification triggered for %s", args[0])
			return nil
		},
	}
}
