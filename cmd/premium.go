package cmd

import (
	"context"
	"fmt"

	"github.com/nicolasacchi/namecomcli/internal/client"
	"github.com/nicolasacchi/namecomcli/internal/output"
	"github.com/spf13/cobra"
)

var premiumColumns = []output.Column{
	{Name: "DOMAIN", Field: "domainName"},
	{Name: "PRICE", Field: "price"},
}

func newPremiumCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "premium",
		Short: "Premium domain listings",
		Long:  "List and check premium domain availability and pricing.",
	}

	cmd.AddCommand(
		newPremiumListCmd(app),
		newPremiumCheckCmd(app),
	)

	return cmd
}

func newPremiumListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Short:   "List premium domains",
		Example: `  namectl premium list`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand("namectl premium list")
			domains, err := listPages(app, flagAll, func(p client.PageParams) ([]*client.PremiumDomain, int32, error) {
				resp, err := app.Client.ListPremiumDomains(context.Background(), p)
				if err != nil {
					return nil, 0, err
				}
				return resp.Domains, resp.NextPage, nil
			})
			if err != nil {
				return err
			}
			return app.Output.Print(domains, premiumColumns)
		},
	}
}

func newPremiumCheckCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "check <domain>",
		Short:   "Check if a domain is premium",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl premium check luxury.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl premium check %s", args[0]))
			domain, err := app.Client.CheckPremium(context.Background(), args[0])
			if err != nil {
				return err
			}
			return app.Output.Print(domain, premiumColumns)
		},
	}
}
