package cmd

import (
	"context"
	"fmt"

	"github.com/nicolasacchi/namecomcli/internal/output"
	"github.com/spf13/cobra"
)

var pricingColumns = []output.Column{
	{Name: "TLD", Field: "tld"},
	{Name: "REGISTER", Field: "registrationPrice"},
	{Name: "RENEW", Field: "renewalPrice"},
	{Name: "TRANSFER", Field: "transferInPrice", WideOnly: true},
	{Name: "RESTORE", Field: "domainRestorationPrice", WideOnly: true},
}

func newPricingCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pricing",
		Short: "View TLD pricing",
		Long:  "List pricing for all TLDs or get pricing for a specific TLD.",
	}

	cmd.AddCommand(
		newPricingListCmd(app),
		newPricingGetCmd(app),
	)

	return cmd
}

func newPricingListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Short:   "List pricing for all TLDs",
		Example: `  namectl pricing list`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand("namectl pricing list")
			resp, err := app.Client.ListTLDPricing(context.Background(), app.PageParams())
			if err != nil {
				return err
			}
			return app.Output.Print(resp.Pricing, pricingColumns)
		},
	}
}

func newPricingGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "get <tld>",
		Short:   "Get pricing for a specific TLD",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl pricing get com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl pricing get %s", args[0]))
			pricing, err := app.Client.GetTLDPricing(context.Background(), args[0])
			if err != nil {
				return err
			}
			return app.Output.Print(pricing, pricingColumns)
		},
	}
}
