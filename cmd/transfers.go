package cmd

import (
	"context"
	"fmt"

	"github.com/nicolasacchi/namecomcli/internal/client"
	"github.com/nicolasacchi/namecomcli/internal/output"
	"github.com/spf13/cobra"
)

var transferColumns = []output.Column{
	{Name: "DOMAIN", Field: "domainName"},
	{Name: "STATUS", Field: "status"},
	{Name: "EMAIL", Field: "email", WideOnly: true},
}

func newTransfersCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "transfers",
		Short: "Manage domain transfers",
		Long:  "List, create, and cancel domain transfers.",
	}

	cmd.AddCommand(
		newTransfersListCmd(app),
		newTransfersGetCmd(app),
		newTransfersCreateCmd(app),
		newTransfersCancelCmd(app),
	)

	return cmd
}

func newTransfersListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Short:   "List all transfers",
		Example: `  namectl transfers list`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand("namectl transfers list")
			items, err := listPages(app, flagAll, func(p client.PageParams) ([]*client.Transfer, int32, error) {
				resp, err := app.Client.ListTransfers(context.Background(), p)
				if err != nil {
					return nil, 0, err
				}
				return resp.Transfers, resp.NextPage, nil
			})
			if err != nil {
				return err
			}
			return app.Output.Print(items, transferColumns)
		},
	}
}

func newTransfersGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "get <domain>",
		Short:   "Get transfer details",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl transfers get example.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl transfers get %s", args[0]))
			transfer, err := app.Client.GetTransfer(context.Background(), args[0])
			if err != nil {
				return err
			}
			return app.Output.Print(transfer, transferColumns)
		},
	}
}

func newTransfersCreateCmd(app *App) *cobra.Command {
	var authCode string
	var privacy bool

	cmd := &cobra.Command{
		Use:   "create <domain>",
		Short: "Initiate a domain transfer",
		Args:  cobra.ExactArgs(1),
		Example: `  namectl transfers create example.com --auth-code ABC123
  namectl transfers create example.com --auth-code ABC123 --privacy`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl transfers create %s", args[0]))
			if authCode == "" {
				return fmt.Errorf("--auth-code is required")
			}
			if err := app.confirm(fmt.Sprintf("Transfer %s to your account?", args[0])); err != nil {
				return err
			}
			req := &client.CreateTransferRequest{
				DomainName: args[0],
				AuthCode:   authCode,
				Privacy:    privacy,
			}
			transfer, err := app.Client.CreateTransfer(context.Background(), req)
			if err != nil {
				return err
			}
			app.Output.Success("Transfer initiated for %s", args[0])
			return app.Output.Print(transfer, transferColumns)
		},
	}

	cmd.Flags().StringVar(&authCode, "auth-code", "", "EPP auth code from current registrar")
	cmd.Flags().BoolVar(&privacy, "privacy", false, "Enable whois privacy")
	mustRequire(cmd, "auth-code")
	return cmd
}

func newTransfersCancelCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "cancel <domain>",
		Short:   "Cancel a pending transfer",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl transfers cancel example.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl transfers cancel %s", args[0]))
			if err := app.confirm(fmt.Sprintf("Cancel transfer of %s?", args[0])); err != nil {
				return err
			}
			if err := app.Client.CancelTransfer(context.Background(), args[0]); err != nil {
				return err
			}
			app.Output.Success("Transfer cancelled for %s", args[0])
			return nil
		},
	}
}
