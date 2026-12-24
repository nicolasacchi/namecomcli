package cmd

import (
	"context"
	"fmt"
	"strconv"

	"github.com/nicolasacchi/namecomcli/internal/client"
	"github.com/nicolasacchi/namecomcli/internal/output"
	"github.com/spf13/cobra"
)

var orderColumns = []output.Column{
	{Name: "ID", Field: "id"},
	{Name: "AMOUNT", Field: "finalAmount"},
	{Name: "CURRENCY", Field: "currency"},
	{Name: "DATE", Field: "createDate"},
	{Name: "ITEMS", Field: "orderItems", WideOnly: true},
}

func newOrdersCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "orders",
		Short: "View orders",
		Long:  "List and view order details.",
	}

	cmd.AddCommand(
		newOrdersListCmd(app),
		newOrdersGetCmd(app),
	)

	return cmd
}

func newOrdersListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Short:   "List all orders",
		Example: `  namectl orders list`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand("namectl orders list")
			items, err := listPages(app, flagAll, func(p client.PageParams) ([]*client.Order, int32, error) {
				resp, err := app.Client.ListOrders(context.Background(), p)
				if err != nil {
					return nil, 0, err
				}
				return resp.Orders, resp.NextPage, nil
			})
			if err != nil {
				return err
			}
			return app.Output.Print(items, orderColumns)
		},
	}
}

func newOrdersGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "get <id>",
		Short:   "Get order details",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl orders get 12345`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl orders get %s", args[0]))
			id, err := strconv.ParseInt(args[0], 10, 64)
			if err != nil {
				return fmt.Errorf("invalid order ID: %s", args[0])
			}
			order, err := app.Client.GetOrder(context.Background(), id)
			if err != nil {
				return err
			}
			return app.Output.Print(order, orderColumns)
		},
	}
}
