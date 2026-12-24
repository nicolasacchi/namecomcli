package cmd

import (
	"context"
	"fmt"

	"github.com/nicolasacchi/namecomcli/internal/client"
	"github.com/nicolasacchi/namecomcli/internal/output"
	"github.com/spf13/cobra"
)

var vanityNSColumns = []output.Column{
	{Name: "DOMAIN", Field: "domainName"},
	{Name: "HOSTNAME", Field: "hostname"},
	{Name: "IPS", Field: "ips"},
}

func newVanityNSCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vanity-ns",
		Short: "Manage vanity nameservers",
		Long:  "List, create, update, and delete vanity nameservers for your domains.",
	}

	cmd.AddCommand(
		newVanityNSListCmd(app),
		newVanityNSGetCmd(app),
		newVanityNSCreateCmd(app),
		newVanityNSUpdateCmd(app),
		newVanityNSDeleteCmd(app),
	)

	return cmd
}

func newVanityNSListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "list <domain>",
		Short:   "List vanity nameservers",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl vanity-ns list example.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl vanity-ns list %s", args[0]))
			items, err := listPages(app, flagAll, func(p client.PageParams) ([]*client.VanityNameserver, int32, error) {
				resp, err := app.Client.ListVanityNameservers(context.Background(), args[0], p)
				if err != nil {
					return nil, 0, err
				}
				return resp.VanityNameservers, resp.NextPage, nil
			})
			if err != nil {
				return err
			}
			return app.Output.Print(items, vanityNSColumns)
		},
	}
}

func newVanityNSGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "get <domain> <hostname>",
		Short:   "Get a vanity nameserver",
		Args:    cobra.ExactArgs(2),
		Example: `  namectl vanity-ns get example.com ns1.example.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl vanity-ns get %s %s", args[0], args[1]))
			ns, err := app.Client.GetVanityNameserver(context.Background(), args[0], args[1])
			if err != nil {
				return err
			}
			return app.Output.Print(ns, vanityNSColumns)
		},
	}
}

func newVanityNSCreateCmd(app *App) *cobra.Command {
	var hostname string
	var ips []string

	cmd := &cobra.Command{
		Use:     "create <domain>",
		Short:   "Create a vanity nameserver",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl vanity-ns create example.com --hostname ns1.example.com --ip 1.2.3.4 --ip 5.6.7.8`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl vanity-ns create %s", args[0]))
			ns := &client.VanityNameserver{
				Hostname: hostname,
				IPs:      ips,
			}
			if err := app.confirm(fmt.Sprintf("Create vanity nameserver %s for %s?", hostname, args[0])); err != nil {
				return err
			}
			created, err := app.Client.CreateVanityNameserver(context.Background(), args[0], ns)
			if err != nil {
				return err
			}
			app.Output.Success("Vanity nameserver created")
			return app.Output.Print(created, vanityNSColumns)
		},
	}

	cmd.Flags().StringVar(&hostname, "hostname", "", "Nameserver hostname")
	cmd.Flags().StringSliceVar(&ips, "ip", nil, "IP addresses (repeat for multiple)")
	mustRequire(cmd, "hostname", "ip")
	return cmd
}

func newVanityNSUpdateCmd(app *App) *cobra.Command {
	var ips []string

	cmd := &cobra.Command{
		Use:     "update <domain> <hostname>",
		Short:   "Update a vanity nameserver",
		Args:    cobra.ExactArgs(2),
		Example: `  namectl vanity-ns update example.com ns1.example.com --ip 9.10.11.12`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl vanity-ns update %s %s", args[0], args[1]))
			ns := &client.VanityNameserver{
				Hostname: args[1],
				IPs:      ips,
			}
			if err := app.confirm(fmt.Sprintf("Update vanity nameserver %s for %s?", args[1], args[0])); err != nil {
				return err
			}
			updated, err := app.Client.UpdateVanityNameserver(context.Background(), args[0], args[1], ns)
			if err != nil {
				return err
			}
			app.Output.Success("Vanity nameserver updated")
			return app.Output.Print(updated, vanityNSColumns)
		},
	}

	cmd.Flags().StringSliceVar(&ips, "ip", nil, "IP addresses")
	mustRequire(cmd, "ip")
	return cmd
}

func newVanityNSDeleteCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "delete <domain> <hostname>",
		Short:   "Delete a vanity nameserver",
		Args:    cobra.ExactArgs(2),
		Example: `  namectl vanity-ns delete example.com ns1.example.com --yes`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl vanity-ns delete %s %s", args[0], args[1]))
			if err := app.confirm(fmt.Sprintf("Delete vanity nameserver %s from %s?", args[1], args[0])); err != nil {
				return err
			}
			if err := app.Client.DeleteVanityNameserver(context.Background(), args[0], args[1]); err != nil {
				return err
			}
			app.Output.Success("Vanity nameserver deleted")
			return nil
		},
	}
}
