package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"slices"

	"github.com/nicolasacchi/clicore/cobrahelp"
	"github.com/nicolasacchi/namecomcli/internal/agent"
	"github.com/nicolasacchi/namecomcli/internal/client"
	"github.com/nicolasacchi/namecomcli/internal/config"
	"github.com/nicolasacchi/namecomcli/internal/confirm"
	"github.com/nicolasacchi/namecomcli/internal/output"
	"github.com/spf13/cobra"
)

// App holds shared dependencies for all commands.
type App struct {
	Config    *config.Config
	Client    *client.Client
	Output    *output.Printer
	Logger    *slog.Logger
	AgentMode bool
}

// confirm asks for consent before a change. Agent mode never implies it: an
// agent has to pass --yes. A dry run needs none, the client sends no change.
func (a *App) confirm(prompt string) error {
	if flagDryRun {
		return nil
	}
	return confirm.Require(prompt, flagYes, !a.AgentMode)
}

var (
	// Global flag values
	flagOutput  string
	flagYes     bool
	flagSandbox bool
	flagSite    string
	flagConfig  string
	flagVerbose bool
	flagDebug   bool
	flagDryRun  bool
	flagAgent   bool
	flagNoColor bool
	flagAll     bool
	flagPage    int
	flagPerPage int
)

// NewRootCmd builds and returns the root cobra command. Exported for doc generation.
func NewRootCmd(version, commit, date string) *cobra.Command {
	app := &App{}

	rootCmd := &cobra.Command{
		Use:   "namectl",
		Short: "CLI for the name.com domain registrar API",
		Long: `namectl is a full-featured CLI for the name.com domain registrar CORE v1 API.
Designed for both humans and AI coding agents with structured output,
self-discoverable commands, and agent-mode auto-detection.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return app.init(cmd)
		},
	}

	// Global flags
	pf := rootCmd.PersistentFlags()
	pf.StringVarP(&flagOutput, "output", "o", "", "Output format: json, table, yaml, wide (default: table in a terminal, else json)")
	pf.BoolVarP(&flagYes, "yes", "y", false, "Approve the change (required in agent mode)")
	pf.BoolVar(&flagSandbox, "sandbox", false, "Use sandbox/dev environment")
	pf.StringVar(&flagSite, "site", "", "Override API base URL")
	pf.StringVar(&flagConfig, "config", "", "Config file path")
	pf.BoolVarP(&flagVerbose, "verbose", "v", false, "Verbose logging")
	pf.BoolVar(&flagDebug, "debug", false, "Debug mode (dump request/response)")
	pf.BoolVar(&flagDryRun, "dry-run", false, "Print the request of a change without sending it")
	pf.BoolVar(&flagAgent, "agent", false, "Force agent mode (structured JSON envelope)")
	pf.BoolVar(&flagNoColor, "no-color", false, "Disable colored output")
	pf.BoolVar(&flagAll, "all", false, "Read all pages of a list")
	pf.IntVar(&flagPage, "page", 0, "Page number for paginated results")
	pf.IntVar(&flagPerPage, "per-page", 0, "Results per page, max 1000 (default: set by the API for each list; 1000 with --all)")

	// Register command groups
	rootCmd.AddCommand(
		newVersionCmd(version, commit, date),
		newHelloCmd(app),
		newAuthCmd(app),
		newDNSCmd(app),
		newDomainsCmd(app),
		newTransfersCmd(app),
		newEmailFwdCmd(app),
		newURLFwdCmd(app),
		newDNSSECCmd(app),
		newVanityNSCmd(app),
		newWebhooksCmd(app),
		newOrdersCmd(app),
		newRefundsCmd(app),
		newPremiumCmd(app),
		newPricingCmd(app),
		newAccountCmd(app),
		newContactsCmd(app),
		newCompletionCmd(),
	)

	return rootCmd
}

// Execute is the entry point for the CLI.
func Execute(version, commit, date string) error {
	err := cobrahelp.Execute(NewRootCmd(version, commit, date))
	var held *client.DryRunRequest
	if errors.As(err, &held) {
		return printDryRun(os.Stdout, held)
	}
	return err
}

// AgentMode reports whether errors go out as the JSON envelope. The arguments
// are searched too, because parsing can fail before it reaches --agent.
func AgentMode() bool {
	return flagAgent || agent.IsAgentMode() || slices.Contains(os.Args[1:], "--agent")
}

func printDryRun(w io.Writer, held *client.DryRunRequest) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(struct {
		Success bool                  `json:"success"`
		DryRun  bool                  `json:"dry_run"`
		Request *client.DryRunRequest `json:"request"`
	}{true, true, held})
}

// init initializes the App based on flags and config.
func (a *App) init(cmd *cobra.Command) error {
	// Agent mode detection
	a.AgentMode = flagAgent || agent.IsAgentMode()

	// Logger setup
	logLevel := slog.LevelWarn
	if flagVerbose {
		logLevel = slog.LevelInfo
	}
	if flagDebug {
		logLevel = slog.LevelDebug
	}

	var handler slog.Handler
	if a.AgentMode {
		handler = slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: logLevel})
	} else {
		handler = slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: logLevel})
	}
	a.Logger = slog.New(handler)

	// Commands that do not need the config must work without a valid one.
	skip := skipInit(cmd)
	var cfg *config.Config
	if !skip {
		var err error
		if cfg, err = config.Load(flagConfig); err != nil {
			return fmt.Errorf("load config: %w", err)
		}
		a.Config = cfg
	}

	format, err := chooseFormat(a.AgentMode, cfg)
	if err != nil {
		return err
	}
	a.Output = output.NewPrinter(os.Stdout, os.Stderr, format, a.AgentMode, flagNoColor)
	if skip {
		return nil
	}

	if flagAll && flagPage > 0 {
		return fmt.Errorf("--all and --page exclude each other")
	}

	server := serverFor(cfg)

	// Check credentials
	if cfg.Username == "" || cfg.APIToken == "" {
		return fmt.Errorf("missing credentials — run 'namectl auth login' or set NAMECOM_USERNAME and NAMECOM_API_TOKEN")
	}

	// Create client
	opts := []client.Option{client.WithLogger(a.Logger), client.WithDryRun(flagDryRun)}
	if server != "" {
		opts = append(opts, client.WithServer(server))
	}
	a.Client = client.New(cfg.Username, cfg.APIToken, opts...)

	return nil
}

// chooseFormat resolves the output format: --output, then NAMECTL_OUTPUT or
// default_output in the config file, then a table in a terminal and JSON
// elsewhere.
func chooseFormat(agentMode bool, cfg *config.Config) (output.Format, error) {
	switch {
	case flagOutput != "":
		return output.ParseFormat(flagOutput)
	case agentMode: // the envelope is always JSON
		return output.FormatJSON, nil
	case cfg != nil && cfg.DefaultOutput != "":
		format, err := output.ParseFormat(cfg.DefaultOutput)
		if err != nil {
			return format, fmt.Errorf("NAMECTL_OUTPUT or default_output: %w", err)
		}
		return format, nil
	}
	return output.DefaultFormat(os.Stdout), nil
}

// serverFor resolves the API server: --sandbox, then --site, then the config.
// "sandbox" is accepted as a name. An empty result means production.
func serverFor(cfg *config.Config) string {
	server := cfg.Server
	if flagSite != "" {
		server = flagSite
	}
	if flagSandbox || server == "sandbox" {
		return client.SandboxServer
	}
	return server
}

// mustRequire marks flags as required. It fails only on a misspelled name.
func mustRequire(cmd *cobra.Command, flags ...string) {
	for _, name := range flags {
		if err := cmd.MarkFlagRequired(name); err != nil {
			panic(err)
		}
	}
}

// skipInit returns true for commands that don't need config/client initialization.
func skipInit(cmd *cobra.Command) bool {
	name := cmd.Name()
	// auth subcommands manage their own init
	if cmd.Parent() != nil && cmd.Parent().Name() == "auth" {
		return true
	}
	switch name {
	case "version", "completion", "help", "bash", "zsh", "fish", "powershell":
		return true
	}
	return false
}

// listPages reads a list under the global paging flags: every page with --all,
// else one page, and then the output is marked as truncated if more follow.
func listPages[T any](app *App, all bool, fetch func(client.PageParams) ([]T, int32, error)) ([]T, error) {
	if !all {
		items, next, err := fetch(client.PageParams{Page: flagPage, PerPage: flagPerPage})
		if err == nil && next > 0 {
			app.Output.SetTruncated()
		}
		if items == nil {
			items = []T{}
		}
		return items, err
	}

	params := client.PageParams{Page: 1, PerPage: flagPerPage}
	if params.PerPage == 0 {
		params.PerPage = 1000
	}
	items := []T{}
	for {
		page, next, err := fetch(params)
		if err != nil {
			return nil, err
		}
		items = append(items, page...)
		if next == 0 {
			return items, nil
		}
		if int(next) <= params.Page {
			return nil, fmt.Errorf("pagination does not end: page %d is followed by page %d", params.Page, next)
		}
		params.Page = int(next)
	}
}
