package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/nicolasacchi/namecomcli/internal/client"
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

			items, err := listPages(app, flagAll, func(p client.PageParams) ([]*client.Domain, int32, error) {
				resp, err := app.Client.ListDomains(context.Background(), p)
				if err != nil {
					return nil, 0, err
				}
				return resp.Domains, resp.NextPage, nil
			})
			if err != nil {
				return err
			}
			return app.Output.Print(items, domainColumns)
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

			if err := app.confirm(fmt.Sprintf("Register %s for %d year(s)?", domainName, years)); err != nil {
				return err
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
			if err := app.confirm(fmt.Sprintf("DELETE domain %s? This cannot be undone!", args[0])); err != nil {
				return err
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
			if err := app.confirm(fmt.Sprintf("Renew %s for %d year(s)?", args[0], years)); err != nil {
				return err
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
		Use:     "set-nameservers <domain>",
		Short:   "Set nameservers for a domain",
		Args:    cobra.ExactArgs(1),
		Example: `  namectl domains set-nameservers example.com --ns ns1.example.com --ns ns2.example.com`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl domains set-nameservers %s", args[0]))
			if len(nameservers) == 0 {
				return fmt.Errorf("at least one nameserver is required (use --ns)")
			}
			if err := app.confirm(fmt.Sprintf("Set nameservers for %s to %v?", args[0], nameservers)); err != nil {
				return err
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
	mustRequire(cmd, "ns")
	return cmd
}

func newDomainsSetContactsCmd(app *App) *cobra.Command {
	fields := map[string]*string{}

	cmd := &cobra.Command{
		Use:   "set-contacts <domain>",
		Short: "Set contacts for a domain",
		Long: `Change the registrant, admin, tech and billing contacts of a domain.

The API replaces all four contacts at once, so the current ones are read first:
the fields given here are set on all four, the others keep their value.`,
		Args: cobra.ExactArgs(1),
		Example: `  namectl domains set-contacts example.com --email john@example.com
  namectl domains set-contacts example.com --first-name John --last-name Doe --email john@example.com --phone +1.5551234567 --address1 "123 Main St" --city "New York" --state NY --zip 10001 --country US`,
		RunE: func(cmd *cobra.Command, args []string) error {
			app.Output.SetCommand(fmt.Sprintf("namectl domains set-contacts %s", args[0]))
			changes := map[string]string{}
			for name, value := range fields {
				if cmd.Flags().Changed(name) {
					changes[name] = *value
				}
			}
			if len(changes) == 0 {
				return fmt.Errorf("nothing to change: give at least one contact field")
			}
			current, err := app.Client.GetDomain(context.Background(), args[0])
			if err != nil {
				return err
			}
			contacts, err := mergeContacts(current.Contacts, changes)
			if err != nil {
				return err
			}

			if err := app.confirm(fmt.Sprintf("Set contacts for %s?", args[0])); err != nil {
				return err
			}

			domain, err := app.Client.SetContacts(context.Background(), args[0], contacts)
			if err != nil {
				return err
			}
			app.Output.Success("Contacts updated for %s", args[0])
			return app.Output.Print(domain, domainColumns)
		},
	}

	for _, f := range contactFields {
		fields[f.flag] = cmd.Flags().String(f.flag, "", f.usage)
	}
	return cmd
}

// contactFields maps the flags of set-contacts to the fields of a contact.
var contactFields = []struct {
	flag, usage string
	required    bool // by the API
	field       func(*client.Contact) *string
}{
	{"first-name", "First name", true, func(c *client.Contact) *string { return &c.FirstName }},
	{"last-name", "Last name", true, func(c *client.Contact) *string { return &c.LastName }},
	{"company-name", "Company name (empty for an individual)", false, func(c *client.Contact) *string { return &c.CompanyName }},
	{"email", "Email address", true, func(c *client.Contact) *string { return &c.Email }},
	{"phone", "Phone number (e.g., +1.5551234567)", true, func(c *client.Contact) *string { return &c.Phone }},
	{"fax", "Fax number", false, func(c *client.Contact) *string { return &c.Fax }},
	{"address1", "Street address", true, func(c *client.Contact) *string { return &c.Address1 }},
	{"address2", "Second address line", false, func(c *client.Contact) *string { return &c.Address2 }},
	{"city", "City", true, func(c *client.Contact) *string { return &c.City }},
	{"state", "State/province", true, func(c *client.Contact) *string { return &c.State }},
	{"zip", "Postal/ZIP code", true, func(c *client.Contact) *string { return &c.Zip }},
	{"country", "Country code (e.g., US)", true, func(c *client.Contact) *string { return &c.Country }},
}

// mergeContacts applies the changes to each current contact. It fails if a
// field that the API requires would be sent empty.
func mergeContacts(current *client.Contacts, changes map[string]string) (*client.Contacts, error) {
	if current == nil {
		current = &client.Contacts{}
	}
	merge := func(role string, old *client.Contact) (*client.Contact, error) {
		c := client.Contact{}
		if old != nil {
			c = *old
		}
		var missing []string
		for _, f := range contactFields {
			value := f.field(&c)
			if v, ok := changes[f.flag]; ok {
				*value = v
			}
			if f.required && *value == "" {
				missing = append(missing, "--"+f.flag)
			}
		}
		if len(missing) > 0 {
			return nil, fmt.Errorf("the %s contact would lack required fields: give %s", role, strings.Join(missing, ", "))
		}
		return &c, nil
	}

	merged := &client.Contacts{}
	for _, r := range []struct {
		role string
		old  *client.Contact
		dst  **client.Contact
	}{
		{"registrant", current.Registrant, &merged.Registrant},
		{"admin", current.Admin, &merged.Admin},
		{"tech", current.Tech, &merged.Tech},
		{"billing", current.Billing, &merged.Billing},
	} {
		c, err := merge(r.role, r.old)
		if err != nil {
			return nil, err
		}
		*r.dst = c
	}
	return merged, nil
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
			if err := app.confirm(fmt.Sprintf("Purchase whois privacy for %s?", args[0])); err != nil {
				return err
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
