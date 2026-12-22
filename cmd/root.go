package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"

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
	pf.StringVarP(&flagOutput, "output", "o", "", "Output format: json, table, yaml, wide")
	pf.BoolVarP(&flagYes, "yes", "y", false, "Approve the change (required in agent mode)")
	pf.BoolVar(&flagSandbox, "sandbox", false, "Use sandbox/dev environment")
	pf.StringVar(&flagSite, "site", "", "Override API base URL")
	pf.StringVar(&flagConfig, "config", "", "Config file path")
	pf.BoolVarP(&flagVerbose, "verbose", "v", false, "Verbose logging")
	pf.BoolVar(&flagDebug, "debug", false, "Debug mode (dump request/response)")
	pf.BoolVar(&flagDryRun, "dry-run", false, "Print the request of a change without sending it")
	pf.BoolVar(&flagAgent, "agent", false, "Force agent mode (structured JSON envelope)")
	pf.BoolVar(&flagNoColor, "no-color", false, "Disable colored output")
	pf.BoolVar(&flagAll, "all", false, "Auto-paginate and return all results")
	pf.IntVar(&flagPage, "page", 0, "Page number for paginated results")
	pf.IntVar(&flagPerPage, "per-page", 0, "Results per page (default: 100, max: 1000)")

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
	err := NewRootCmd(version, commit, date).Execute()
	var held *client.DryRunRequest
	if errors.As(err, &held) {
		return printDryRun(os.Stdout, held)
	}
	return err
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

	// Output format
	format := output.FormatJSON
	if flagOutput != "" {
		var err error
		format, err = output.ParseFormat(flagOutput)
		if err != nil {
			return err
		}
	} else if !a.AgentMode {
		format = output.FormatTable
	}
	a.Output = output.NewPrinter(os.Stdout, os.Stderr, format, a.AgentMode, flagNoColor)

	// Skip config/client init for commands that don't need it
	if skipInit(cmd) {
		return nil
	}

	// Load config
	cfg, err := config.Load(flagConfig)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	a.Config = cfg

	// Resolve server
	server := cfg.Server
	if flagSite != "" {
		server = flagSite
	}
	if flagSandbox {
		server = client.SandboxServer
	}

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

// PageParams returns pagination parameters from global flags.
func (a *App) PageParams() client.PageParams {
	return client.PageParams{
		Page:    flagPage,
		PerPage: flagPerPage,
	}
}
