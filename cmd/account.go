package cmd

import (
	"context"
	"fmt"

	"github.com/nicolasacchi/namecomcli/internal/output"
	"github.com/spf13/cobra"
)

func newAccountCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "account",
		Short: "View account information",
		Long:  "Show account details and credit balance.",
	}

	cmd.AddCommand(
		newAccountBalanceCmd(app),
	)

	return cmd
}

func newAccountBalanceCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "balance",
		Aliases: []string{"credit"},
		Short:   "Show account credit balance",
		Example: `  namectl account balance`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand("namectl account balance")
			balance, err := app.Client.GetAccountBalance(context.Background())
			if err != nil {
				return err
			}
			return app.Output.Print(balance, []output.Column{
				{Name: "BALANCE", Field: "balance", Format: func(v interface{}) string {
					if f, ok := v.(float64); ok {
						return fmt.Sprintf("$%.2f", f)
					}
					return fmt.Sprintf("%v", v)
				}},
			})
		},
	}
}
