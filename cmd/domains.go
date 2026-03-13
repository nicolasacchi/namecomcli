package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/nicolasacchi/namecomcli/internal/client"
	"github.com/nicolasacchi/namecomcli/internal/confirm"
	"github.com/nicolasacchi/namecomcli/internal/output"
	"github.com/spf13/cobra"
)

var domainColumns = []output.Column{
	{Name: "DOMAIN", Field: "domainName"},
	{Name: "EXPIRES", Field: "expireDate"},
	{Name: "AUTORENEW", Field: "autorenewEnabled"},
	{Name: "LOCKED", Field: "locked"},
	{Name: "PRIVACY", Field: "privacyEnabled"},
	{Name: "NAMESERVERS", Field: "nameservers", WideOnly: true},
	{Name: "CREATED", Field: "createDate", WideOnly: true},
}

var searchColumns = []output.Column{
	{Name: "DOMAIN", Field: "domainName"},
	{Name: "AVAILABLE", Field: "purchasable"},
	{Name: "PREMIUM", Field: "premium"},
	{Name: "PRICE", Field: "purchasePrice"},
	{Name: "RENEWAL", Field: "renewalPrice", WideOnly: true},
	{Name: "TYPE", Field: "purchaseType", WideOnly: true},
}

func newDomainsCmd(app *App) *cobra.Command {
	domainsCmd := &cobra.Command{
		Use:   "domains",
		Short: "Manage domains",
		Long:  "List, register, search, and manage domain names.",
	}

	domainsCmd.AddCommand(
		newDomainsListCmd(app),
		newDomainsGetCmd(app),
		newDomainsCreateCmd(app),
		newDomainsDeleteCmd(app),
		newDomainsSearchCmd(app),
		newDomainsCheckCmd(app),
		newDomainsRenewCmd(app),
		newDomainsLockCmd(app),
		newDomainsUnlockCmd(app),
		newDomainsSetNSCmd(app),
		newDomainsSetContactsCmd(app),
		newDomainsGetAuthCodeCmd(app),
		newDomainsEnableAutorenewCmd(app),
		newDomainsDisableAutorenewCmd(app),
		newDomainsPurchasePrivacyCmd(app),
	)

	return domainsCmd
}

func newDomainsListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all domains in the account",
		Example: `  namectl domains list
  namectl domains list --all
  namectl domains list --page 2 --per-page 50`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand("namectl domains list")

			if flagAll {
				return listAllDomains(app)
			}

			resp, err := app.Client.ListDomains(context.Background(), app.PageParams())
			if err != nil {
				return err
			}
			return app.Output.Print(resp.Domains, domainColumns)
		},
	}
}

func newDomainsGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "get <domain>",
		Short:   "Get details for a domain",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl domains get example.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl domains get %s", args[0]))
			domain, err := app.Client.GetDomain(context.Background(), args[0])
			if err != nil {
				return err
			}
			return app.Output.Print(domain, domainColumns)
		},
	}
}

func newDomainsCreateCmd(app *App) *cobra.Command {
	var years int32
	var privacy, autorenew bool
	var nameservers []string

	cmd := &cobra.Command{
		Use:   "create <domain>",
		Short: "Register a new domain",
		Args:  cobra.ExactArgs(1),
		Example: `  namectl domains create example.com --years 1
  namectl domains create example.com --years 2 --privacy --autorenew`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl domains create %s", args[0]))
			domainName := args[0]

			req := &client.CreateDomainRequest{
				Domain: &client.Domain{
					DomainName:       domainName,
					PrivacyEnabled:   privacy,
					AutorenewEnabled: autorenew,
					Nameservers:      nameservers,
				},
				Years: years,
			}

			if !confirm.Ask(
				fmt.Sprintf("Register %s for %d year(s)?", domainName, years),
				app.AutoYes,
			) {
				return fmt.Errorf("cancelled")
			}

			resp, err := app.Client.CreateDomain(context.Background(), req)
			if err != nil {
				return err
			}

			app.Output.Success("Domain %s registered! Order: %d, Paid: $%.2f", domainName, resp.Order, resp.TotalPaid)
			return app.Output.Print(resp.Domain, domainColumns)
		},
	}

	cmd.Flags().Int32Var(&years, "years", 1, "Number of years to register")
	cmd.Flags().BoolVar(&privacy, "privacy", false, "Enable whois privacy")
	cmd.Flags().BoolVar(&autorenew, "autorenew", false, "Enable auto-renewal")
	cmd.Flags().StringSliceVar(&nameservers, "ns", nil, "Nameservers to set")
	return cmd
}

func newDomainsDeleteCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "delete <domain>",
		Short:   "Delete a domain registration",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl domains delete example.com --yes`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl domains delete %s", args[0]))
			if !confirm.Ask(
				fmt.Sprintf("DELETE domain %s? This cannot be undone!", args[0]),
				app.AutoYes,
			) {
				return fmt.Errorf("cancelled")
			}
			if err := app.Client.DeleteDomain(context.Background(), args[0]); err != nil {
				return err
			}
			app.Output.Success("Domain %s deleted", args[0])
			return nil
		},
	}
}

func newDomainsSearchCmd(app *App) *cobra.Command {
	var tlds string

	cmd := &cobra.Command{
		Use:   "search <keyword>",
		Short: "Search for available domains by keyword",
		Args:  cobra.ExactArgs(1),
		Example: `  namectl domains search coffee
  namectl domains search myproject --tlds com,net,org`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl domains search %s", args[0]))
			req := &client.SearchRequest{Keyword: args[0]}
			if tlds != "" {
				req.TLDs = strings.Split(tlds, ",")
			}
			resp, err := app.Client.Search(context.Background(), req)
			if err != nil {
				return err
			}
			hint := "Use 'namectl domains create <domain>' to register an available domain"
			return app.Output.PrintWithHint(resp.Results, searchColumns, hint)
		},
	}

	cmd.Flags().StringVar(&tlds, "tlds", "", "Comma-separated TLD filter (e.g., com,net,org)")
	return cmd
}

func newDomainsCheckCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "check <domain> [domain2...]",
		Short: "Check availability of one or more domains",
		Args:  cobra.MinimumNArgs(1),
		Example: `  namectl domains check example.com
  namectl domains check example.com example.net example.org`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl domains check %s", strings.Join(args, " ")))
			if len(args) > 50 {
				return fmt.Errorf("maximum 50 domains per check (got %d)", len(args))
			}
			resp, err := app.Client.CheckAvailability(context.Background(), args)
			if err != nil {
				return err
			}
			hint := "Use 'namectl domains create <domain>' to register an available domain"
			return app.Output.PrintWithHint(resp.Results, searchColumns, hint)
		},
	}
}

func newDomainsRenewCmd(app *App) *cobra.Command {
	var years int32

	cmd := &cobra.Command{
		Use:     "renew <domain>",
		Short:   "Renew a domain registration",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl domains renew example.com --years 1`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl domains renew %s", args[0]))
			if !confirm.Ask(
				fmt.Sprintf("Renew %s for %d year(s)?", args[0], years),
				app.AutoYes,
			) {
				return fmt.Errorf("cancelled")
			}
			domain, err := app.Client.RenewDomain(context.Background(), args[0], &client.RenewDomainRequest{Years: years})
			if err != nil {
				return err
			}
			app.Output.Success("Domain %s renewed! New expiry: %s", args[0], domain.ExpireDate)
			return app.Output.Print(domain, domainColumns)
		},
	}

	cmd.Flags().Int32Var(&years, "years", 1, "Number of years to renew")
	return cmd
}

func newDomainsLockCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "lock <domain>",
		Short:   "Lock a domain to prevent unauthorized transfers",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl domains lock example.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl domains lock %s", args[0]))
			domain, err := app.Client.LockDomain(context.Background(), args[0])
			if err != nil {
				return err
			}
			app.Output.Success("Domain %s locked", args[0])
			return app.Output.Print(domain, domainColumns)
		},
	}
}

func newDomainsUnlockCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "unlock <domain>",
		Short:   "Unlock a domain to allow transfers",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl domains unlock example.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl domains unlock %s", args[0]))
			domain, err := app.Client.UnlockDomain(context.Background(), args[0])
			if err != nil {
				return err
			}
			app.Output.Success("Domain %s unlocked", args[0])
			return app.Output.Print(domain, domainColumns)
		},
	}
}

func newDomainsSetNSCmd(app *App) *cobra.Command {
	var nameservers []string

	cmd := &cobra.Command{
		Use:   "set-nameservers <domain>",
		Short: "Set nameservers for a domain",
		Args:  cobra.ExactArgs(1),
		Example: `  namectl domains set-nameservers example.com --ns ns1.example.com --ns ns2.example.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl domains set-nameservers %s", args[0]))
			if len(nameservers) == 0 {
				return fmt.Errorf("at least one nameserver is required (use --ns)")
			}
			if !confirm.Ask(
				fmt.Sprintf("Set nameservers for %s to %v?", args[0], nameservers),
				app.AutoYes,
			) {
				return fmt.Errorf("cancelled")
			}
			domain, err := app.Client.SetNameservers(context.Background(), args[0], nameservers)
			if err != nil {
				return err
			}
			app.Output.Success("Nameservers updated for %s", args[0])
			return app.Output.Print(domain, domainColumns)
		},
	}

	cmd.Flags().StringSliceVar(&nameservers, "ns", nil, "Nameservers to set (repeat for multiple)")
	cmd.MarkFlagRequired("ns")
	return cmd
}

func newDomainsSetContactsCmd(app *App) *cobra.Command {
	var firstName, lastName, email, phone, address1, city, state, zip, country string

	cmd := &cobra.Command{
		Use:   "set-contacts <domain>",
		Short: "Set contacts for a domain",
		Args:  cobra.ExactArgs(1),
		Example: `  namectl domains set-contacts example.com --first-name John --last-name Doe --email john@example.com --phone +1.5551234567 --address1 "123 Main St" --city "New York" --state NY --zip 10001 --country US`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl domains set-contacts %s", args[0]))
			contact := &client.Contact{
				FirstName: firstName,
				LastName:  lastName,
				Email:     email,
				Phone:     phone,
				Address1:  address1,
				City:      city,
				State:     state,
				Zip:       zip,
				Country:   country,
			}
			contacts := &client.Contacts{
				Registrant: contact,
				Admin:      contact,
				Tech:       contact,
				Billing:    contact,
			}

			if !confirm.Ask(
				fmt.Sprintf("Set contacts for %s?", args[0]),
				app.AutoYes,
			) {
				return fmt.Errorf("cancelled")
			}

			domain, err := app.Client.SetContacts(context.Background(), args[0], contacts)
			if err != nil {
				return err
			}
			app.Output.Success("Contacts updated for %s", args[0])
			return app.Output.Print(domain, domainColumns)
		},
	}

	cmd.Flags().StringVar(&firstName, "first-name", "", "First name")
	cmd.Flags().StringVar(&lastName, "last-name", "", "Last name")
	cmd.Flags().StringVar(&email, "email", "", "Email address")
	cmd.Flags().StringVar(&phone, "phone", "", "Phone number (e.g., +1.5551234567)")
	cmd.Flags().StringVar(&address1, "address1", "", "Street address")
	cmd.Flags().StringVar(&city, "city", "", "City")
	cmd.Flags().StringVar(&state, "state", "", "State/province")
	cmd.Flags().StringVar(&zip, "zip", "", "Postal/ZIP code")
	cmd.Flags().StringVar(&country, "country", "", "Country code (e.g., US)")
	return cmd
}

func newDomainsGetAuthCodeCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "get-auth-code <domain>",
		Short:   "Get the EPP auth code for domain transfer",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl domains get-auth-code example.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl domains get-auth-code %s", args[0]))
			resp, err := app.Client.GetAuthCode(context.Background(), args[0])
			if err != nil {
				return err
			}
			return app.Output.Print(resp, []output.Column{
				{Name: "AUTH CODE", Field: "authCode"},
			})
		},
	}
}

func newDomainsEnableAutorenewCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "enable-autorenew <domain>",
		Short:   "Enable auto-renewal for a domain",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl domains enable-autorenew example.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl domains enable-autorenew %s", args[0]))
			domain, err := app.Client.EnableAutorenew(context.Background(), args[0])
			if err != nil {
				return err
			}
			app.Output.Success("Auto-renewal enabled for %s", args[0])
			return app.Output.Print(domain, domainColumns)
		},
	}
}

func newDomainsDisableAutorenewCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "disable-autorenew <domain>",
		Short:   "Disable auto-renewal for a domain",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl domains disable-autorenew example.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl domains disable-autorenew %s", args[0]))
			domain, err := app.Client.DisableAutorenew(context.Background(), args[0])
			if err != nil {
				return err
			}
			app.Output.Success("Auto-renewal disabled for %s", args[0])
			return app.Output.Print(domain, domainColumns)
		},
	}
}

func newDomainsPurchasePrivacyCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "purchase-privacy <domain>",
		Short:   "Purchase whois privacy for a domain",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl domains purchase-privacy example.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl domains purchase-privacy %s", args[0]))
			if !confirm.Ask(
				fmt.Sprintf("Purchase whois privacy for %s?", args[0]),
				app.AutoYes,
			) {
				return fmt.Errorf("cancelled")
			}
			domain, err := app.Client.PurchasePrivacy(context.Background(), args[0], &client.PurchasePrivacyRequest{})
			if err != nil {
				return err
			}
			app.Output.Success("Privacy enabled for %s", args[0])
			return app.Output.Print(domain, domainColumns)
		},
	}
}

func listAllDomains(app *App) error {
	var all []*client.Domain
	page := 1
	for {
		resp, err := app.Client.ListDomains(context.Background(), client.PageParams{Page: page, PerPage: 1000})
		if err != nil {
			return err
		}
		all = append(all, resp.Domains...)
		if resp.NextPage == 0 {
			break
		}
		page = int(resp.NextPage)
	}
	return app.Output.Print(all, domainColumns)
}
