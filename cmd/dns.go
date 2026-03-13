package cmd

import (
	"context"
	"fmt"
	"strconv"

	"github.com/nicolasacchi/namecomcli/internal/client"
	"github.com/nicolasacchi/namecomcli/internal/confirm"
	"github.com/nicolasacchi/namecomcli/internal/output"
	"github.com/spf13/cobra"
)

func newDNSCmd(app *App) *cobra.Command {
	dnsCmd := &cobra.Command{
		Use:   "dns",
		Short: "Manage DNS records",
		Long:  "List, create, update, and delete DNS records for your domains.",
	}

	dnsCmd.AddCommand(
		newDNSListCmd(app),
		newDNSGetCmd(app),
		newDNSCreateCmd(app),
		newDNSUpdateCmd(app),
		newDNSDeleteCmd(app),
	)

	return dnsCmd
}

var dnsColumns = []output.Column{
	{Name: "ID", Field: "id"},
	{Name: "TYPE", Field: "type"},
	{Name: "HOST", Field: "host"},
	{Name: "ANSWER", Field: "answer"},
	{Name: "TTL", Field: "ttl"},
	{Name: "FQDN", Field: "fqdn", WideOnly: true},
	{Name: "PRIORITY", Field: "priority", WideOnly: true},
}

func newDNSListCmd(app *App) *cobra.Command {
	var filterType, filterHost string

	cmd := &cobra.Command{
		Use:   "list <domain>",
		Short: "List DNS records for a domain",
		Args:  cobra.ExactArgs(1),
		Example: `  namectl dns list example.com
  namectl dns list example.com --type A
  namectl dns list example.com --type TXT --host _acme-challenge`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl dns list %s", args[0]))
			domain := args[0]

			if flagAll {
				return listAllRecords(app, domain, filterType, filterHost)
			}

			resp, err := app.Client.ListRecords(context.Background(), domain, app.PageParams())
			if err != nil {
				return err
			}

			records := filterRecords(resp.Records, filterType, filterHost)
			hint := fmt.Sprintf("Use 'namectl dns get %s <id>' to see record details", domain)
			return app.Output.PrintWithHint(records, dnsColumns, hint)
		},
	}

	cmd.Flags().StringVar(&filterType, "type", "", "Filter by record type (A, AAAA, CNAME, MX, TXT, NS, SRV)")
	cmd.Flags().StringVar(&filterHost, "host", "", "Filter by host name")
	return cmd
}

func newDNSGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "get <domain> <record-id>",
		Short:   "Get a specific DNS record",
		Args:    cobra.ExactArgs(2),
		Example: `  namectl dns get example.com 12345`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl dns get %s %s", args[0], args[1]))
			domain := args[0]
			id, err := strconv.ParseInt(args[1], 10, 32)
			if err != nil {
				return fmt.Errorf("invalid record ID: %s", args[1])
			}
			record, err := app.Client.GetRecord(context.Background(), domain, int32(id))
			if err != nil {
				return err
			}
			return app.Output.Print(record, dnsColumns)
		},
	}
}

func newDNSCreateCmd(app *App) *cobra.Command {
	var recType, host, answer string
	var ttl uint32
	var priority uint32

	cmd := &cobra.Command{
		Use:   "create <domain>",
		Short: "Create a DNS record",
		Args:  cobra.ExactArgs(1),
		Example: `  namectl dns create example.com --type A --host www --answer 1.2.3.4 --ttl 300
  namectl dns create example.com --type MX --host "" --answer mail.example.com --priority 10
  namectl dns create example.com --type TXT --host _acme-challenge --answer "verification-token"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl dns create %s", args[0]))
			domain := args[0]

			if recType == "" {
				return fmt.Errorf("--type is required")
			}
			if answer == "" {
				return fmt.Errorf("--answer is required")
			}

			record := &client.Record{
				Type:     recType,
				Host:     host,
				Answer:   answer,
				TTL:      ttl,
				Priority: priority,
			}

			if !confirm.Ask(
				fmt.Sprintf("Create %s record for %s → %s?", recType, host+"."+domain, answer),
				app.AutoYes,
			) {
				return fmt.Errorf("cancelled")
			}

			created, err := app.Client.CreateRecord(context.Background(), domain, record)
			if err != nil {
				return err
			}

			app.Output.Success("Record created (ID: %d)", created.ID)
			return app.Output.Print(created, dnsColumns)
		},
	}

	cmd.Flags().StringVar(&recType, "type", "", "Record type (A, AAAA, ANAME, CNAME, MX, NS, SRV, TXT)")
	cmd.Flags().StringVar(&host, "host", "", "Host name (e.g., www, @, or subdomain)")
	cmd.Flags().StringVar(&answer, "answer", "", "Record answer/value")
	cmd.Flags().Uint32Var(&ttl, "ttl", 300, "TTL in seconds")
	cmd.Flags().Uint32Var(&priority, "priority", 0, "Priority (for MX, SRV)")
	cmd.MarkFlagRequired("type")
	cmd.MarkFlagRequired("answer")
	return cmd
}

func newDNSUpdateCmd(app *App) *cobra.Command {
	var recType, host, answer string
	var ttl uint32
	var priority uint32

	cmd := &cobra.Command{
		Use:   "update <domain> <record-id>",
		Short: "Update a DNS record",
		Args:  cobra.ExactArgs(2),
		Example: `  namectl dns update example.com 12345 --answer 5.6.7.8
  namectl dns update example.com 12345 --ttl 3600`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl dns update %s %s", args[0], args[1]))
			domain := args[0]
			id, err := strconv.ParseInt(args[1], 10, 32)
			if err != nil {
				return fmt.Errorf("invalid record ID: %s", args[1])
			}

			// Fetch existing record to merge changes
			existing, err := app.Client.GetRecord(context.Background(), domain, int32(id))
			if err != nil {
				return err
			}

			if recType != "" {
				existing.Type = recType
			}
			if cmd.Flags().Changed("host") {
				existing.Host = host
			}
			if answer != "" {
				existing.Answer = answer
			}
			if cmd.Flags().Changed("ttl") {
				existing.TTL = ttl
			}
			if cmd.Flags().Changed("priority") {
				existing.Priority = priority
			}

			if !confirm.Ask(
				fmt.Sprintf("Update record %d for %s?", id, domain),
				app.AutoYes,
			) {
				return fmt.Errorf("cancelled")
			}

			updated, err := app.Client.UpdateRecord(context.Background(), domain, int32(id), existing)
			if err != nil {
				return err
			}

			app.Output.Success("Record updated (ID: %d)", updated.ID)
			return app.Output.Print(updated, dnsColumns)
		},
	}

	cmd.Flags().StringVar(&recType, "type", "", "Record type")
	cmd.Flags().StringVar(&host, "host", "", "Host name")
	cmd.Flags().StringVar(&answer, "answer", "", "Record answer/value")
	cmd.Flags().Uint32Var(&ttl, "ttl", 0, "TTL in seconds")
	cmd.Flags().Uint32Var(&priority, "priority", 0, "Priority (for MX, SRV)")
	return cmd
}

func newDNSDeleteCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "delete <domain> <record-id>",
		Short: "Delete a DNS record",
		Args:  cobra.ExactArgs(2),
		Example: `  namectl dns delete example.com 12345
  namectl dns delete example.com 12345 --yes`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl dns delete %s %s", args[0], args[1]))
			domain := args[0]
			id, err := strconv.ParseInt(args[1], 10, 32)
			if err != nil {
				return fmt.Errorf("invalid record ID: %s", args[1])
			}

			if !confirm.Ask(
				fmt.Sprintf("Delete record %d from %s?", id, domain),
				app.AutoYes,
			) {
				return fmt.Errorf("cancelled")
			}

			if err := app.Client.DeleteRecord(context.Background(), domain, int32(id)); err != nil {
				return err
			}

			app.Output.Success("Record %d deleted", id)
			return nil
		},
	}
}

func listAllRecords(app *App, domain, filterType, filterHost string) error {
	var all []*client.Record
	page := 1
	for {
		resp, err := app.Client.ListRecords(context.Background(), domain, client.PageParams{Page: page, PerPage: 1000})
		if err != nil {
			return err
		}
		all = append(all, resp.Records...)
		if resp.NextPage == 0 {
			break
		}
		page = int(resp.NextPage)
	}
	records := filterRecords(all, filterType, filterHost)
	return app.Output.Print(records, dnsColumns)
}

func filterRecords(records []*client.Record, filterType, filterHost string) []*client.Record {
	if filterType == "" && filterHost == "" {
		return records
	}
	var filtered []*client.Record
	for _, r := range records {
		if filterType != "" && r.Type != filterType {
			continue
		}
		if filterHost != "" && r.Host != filterHost {
			continue
		}
		filtered = append(filtered, r)
	}
	return filtered
}
