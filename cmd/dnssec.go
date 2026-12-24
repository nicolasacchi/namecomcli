package cmd

import (
	"context"
	"fmt"
	"strconv"

	"github.com/nicolasacchi/namecomcli/internal/client"
	"github.com/nicolasacchi/namecomcli/internal/output"
	"github.com/spf13/cobra"
)

var dnssecColumns = []output.Column{
	{Name: "DOMAIN", Field: "domainName"},
	{Name: "KEY TAG", Field: "keyTag"},
	{Name: "ALGORITHM", Field: "algorithm"},
	{Name: "DIGEST TYPE", Field: "digestType"},
	{Name: "DIGEST", Field: "digest", WideOnly: true},
}

func newDNSSECCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dnssec",
		Short: "Manage DNSSEC records",
		Long:  "List, create, and delete DNSSEC records for your domains.",
	}

	cmd.AddCommand(
		newDNSSECListCmd(app),
		newDNSSECGetCmd(app),
		newDNSSECCreateCmd(app),
		newDNSSECDeleteCmd(app),
	)

	return cmd
}

func newDNSSECListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "list <domain>",
		Short:   "List DNSSEC records",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl dnssec list example.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl dnssec list %s", args[0]))
			items, err := listPages(app, flagAll, func(p client.PageParams) ([]*client.DNSSEC, int32, error) {
				resp, err := app.Client.ListDNSSEC(context.Background(), args[0], p)
				if err != nil {
					return nil, 0, err
				}
				return resp.DNSSECs, resp.NextPage, nil
			})
			if err != nil {
				return err
			}
			return app.Output.Print(items, dnssecColumns)
		},
	}
}

func newDNSSECGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "get <domain> <id>",
		Short:   "Get a DNSSEC record",
		Args:    cobra.ExactArgs(2),
		Example: `  namectl dnssec get example.com 12345`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl dnssec get %s %s", args[0], args[1]))
			id, err := strconv.ParseInt(args[1], 10, 32)
			if err != nil {
				return fmt.Errorf("invalid DNSSEC ID: %s", args[1])
			}
			ds, err := app.Client.GetDNSSEC(context.Background(), args[0], int32(id))
			if err != nil {
				return err
			}
			return app.Output.Print(ds, dnssecColumns)
		},
	}
}

func newDNSSECCreateCmd(app *App) *cobra.Command {
	var keyTag, algorithm, digestType int32
	var digest string

	cmd := &cobra.Command{
		Use:     "create <domain>",
		Short:   "Create a DNSSEC record",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl dnssec create example.com --key-tag 12345 --algorithm 13 --digest-type 2 --digest "ABCDEF..."`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl dnssec create %s", args[0]))
			ds := &client.DNSSEC{
				KeyTag:     keyTag,
				Algorithm:  algorithm,
				DigestType: digestType,
				Digest:     digest,
			}
			if err := app.confirm(fmt.Sprintf("Create DNSSEC record for %s?", args[0])); err != nil {
				return err
			}
			created, err := app.Client.CreateDNSSEC(context.Background(), args[0], ds)
			if err != nil {
				return err
			}
			app.Output.Success("DNSSEC record created")
			return app.Output.Print(created, dnssecColumns)
		},
	}

	cmd.Flags().Int32Var(&keyTag, "key-tag", 0, "Key tag")
	cmd.Flags().Int32Var(&algorithm, "algorithm", 0, "Algorithm number")
	cmd.Flags().Int32Var(&digestType, "digest-type", 0, "Digest type")
	cmd.Flags().StringVar(&digest, "digest", "", "Digest value")
	mustRequire(cmd, "key-tag", "algorithm", "digest-type", "digest")
	return cmd
}

func newDNSSECDeleteCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "delete <domain> <id>",
		Short:   "Delete a DNSSEC record",
		Args:    cobra.ExactArgs(2),
		Example: `  namectl dnssec delete example.com 12345 --yes`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl dnssec delete %s %s", args[0], args[1]))
			id, err := strconv.ParseInt(args[1], 10, 32)
			if err != nil {
				return fmt.Errorf("invalid DNSSEC ID: %s", args[1])
			}
			if err := app.confirm(fmt.Sprintf("Delete DNSSEC record %d from %s?", id, args[0])); err != nil {
				return err
			}
			if err := app.Client.DeleteDNSSEC(context.Background(), args[0], int32(id)); err != nil {
				return err
			}
			app.Output.Success("DNSSEC record deleted")
			return nil
		},
	}
}
