package cmd

import (
	"context"

	"github.com/nicolasacchi/namecomcli/internal/output"
	"github.com/spf13/cobra"
)

func newHelloCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "hello",
		Short: "Test API connectivity and authentication",
		Long:  "Calls the /core/v1/hello endpoint to verify connectivity, authentication, and show server info.",
		Example: `  namectl hello
  namectl --sandbox hello`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand("namectl hello")
			resp, err := app.Client.Hello(context.Background())
			if err != nil {
				return err
			}
			return app.Output.Print(resp, []output.Column{
				{Name: "USERNAME", Field: "username"},
				{Name: "SERVER", Field: "serverName"},
				{Name: "MOTD", Field: "motd"},
				{Name: "TIME", Field: "serverTime"},
			})
		},
	}
}
