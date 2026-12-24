package cmd

import (
	"context"
	"fmt"
	"strconv"

	"github.com/nicolasacchi/namecomcli/internal/client"
	"github.com/nicolasacchi/namecomcli/internal/output"
	"github.com/spf13/cobra"
)

var refundColumns = []output.Column{
	{Name: "ID", Field: "refundId"},
	{Name: "ORDER ID", Field: "orderId"},
	{Name: "AMOUNT", Field: "amount"},
	{Name: "REASON", Field: "reason"},
	{Name: "DATE", Field: "createDate"},
}

func newRefundsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "refunds",
		Short: "View refunds",
		Long:  "List and view refund details.",
	}

	cmd.AddCommand(
		newRefundsListCmd(app),
		newRefundsGetCmd(app),
	)

	return cmd
}

func newRefundsListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Short:   "List all refunds",
		Example: `  namectl refunds list`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand("namectl refunds list")
			items, err := listPages(app, flagAll, func(p client.PageParams) ([]*client.Refund, int32, error) {
				resp, err := app.Client.ListRefunds(context.Background(), p)
				if err != nil {
					return nil, 0, err
				}
				return resp.Refunds, resp.NextPage, nil
			})
			if err != nil {
				return err
			}
			return app.Output.Print(items, refundColumns)
		},
	}
}

func newRefundsGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "get <id>",
		Short:   "Get refund details",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl refunds get 12345`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl refunds get %s", args[0]))
			id, err := strconv.ParseInt(args[0], 10, 32)
			if err != nil {
				return fmt.Errorf("invalid refund ID: %s", args[0])
			}
			refund, err := app.Client.GetRefund(context.Background(), int32(id))
			if err != nil {
				return err
			}
			return app.Output.Print(refund, refundColumns)
		},
	}
}
