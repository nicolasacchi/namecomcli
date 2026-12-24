package cmd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"syscall"

	"github.com/nicolasacchi/namecomcli/internal/client"
	"github.com/nicolasacchi/namecomcli/internal/config"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func newAuthCmd(app *App) *cobra.Command {
	authCmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage authentication credentials",
		Long:  "Login, logout, and check authentication status for the name.com API.",
	}

	authCmd.AddCommand(
		newAuthLoginCmd(app),
		newAuthStatusCmd(app),
		newAuthLogoutCmd(app),
		newAuthTestCmd(app),
	)

	return authCmd
}

func newAuthLoginCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Store API credentials",
		Long:  "Interactively prompts for username and API token, validates them, and stores in config file.",
		Example: `  namectl auth login
  NAMECOM_USERNAME=user NAMECOM_API_TOKEN=token namectl auth login`,
		RunE: func(cmd *cobra.Command, args []string) error {
			username := os.Getenv("NAMECOM_USERNAME")
			token := os.Getenv("NAMECOM_API_TOKEN")

			if username == "" {
				_, _ = fmt.Fprint(os.Stderr, "Username: ")
				scanner := bufio.NewScanner(os.Stdin)
				if scanner.Scan() {
					username = strings.TrimSpace(scanner.Text())
				}
			}
			if username == "" {
				return fmt.Errorf("username is required")
			}

			if token == "" {
				_, _ = fmt.Fprint(os.Stderr, "API Token: ")
				raw, err := term.ReadPassword(int(syscall.Stdin))
				if err != nil {
					return fmt.Errorf("read token: %w", err)
				}
				_, _ = fmt.Fprintln(os.Stderr)
				token = strings.TrimSpace(string(raw))
			}
			if token == "" {
				return fmt.Errorf("API token is required")
			}

			server := serverFor(&config.Config{})

			// Validate credentials
			opts := []client.Option{}
			if server != "" {
				opts = append(opts, client.WithServer(server))
			}
			c := client.New(username, token, opts...)

			_, _ = fmt.Fprint(os.Stderr, "Validating credentials... ")
			resp, err := c.Hello(context.Background())
			if err != nil {
				_, _ = fmt.Fprintln(os.Stderr, "failed")
				return fmt.Errorf("auth validation: %w", err)
			}
			_, _ = fmt.Fprintln(os.Stderr, "ok")

			// Save config
			cfg := &config.Config{
				Username: username,
				APIToken: token,
				Server:   server,
			}
			if err := config.Save(cfg); err != nil {
				return fmt.Errorf("save config: %w", err)
			}

			fp, _ := config.FilePath()
			_, _ = fmt.Fprintf(os.Stderr, "Authenticated as %s\n", resp.Username)
			_, _ = fmt.Fprintf(os.Stderr, "Credentials saved to %s\n", fp)
			return nil
		},
	}
}

func newAuthStatusCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "status",
		Short:   "Show current authentication status",
		Example: `  namectl auth status`,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(flagConfig)
			if err != nil {
				return err
			}

			fp, _ := config.FilePath()

			if cfg.Username == "" || cfg.APIToken == "" {
				_, _ = fmt.Fprintln(os.Stderr, "Not authenticated. Run 'namectl auth login' to set up credentials.")
				return nil
			}

			server := serverFor(cfg)
			if server == "" {
				server = client.ProductionServer
			}

			_, _ = fmt.Fprintf(os.Stdout, "Username:    %s\n", cfg.Username)
			_, _ = fmt.Fprintf(os.Stdout, "Server:      %s\n", server)
			_, _ = fmt.Fprintf(os.Stdout, "Config file: %s\n", fp)
			_, _ = fmt.Fprintf(os.Stdout, "Token:       %s\n", maskToken(cfg.APIToken))
			return nil
		},
	}
}

func newAuthLogoutCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "logout",
		Short:   "Remove stored credentials",
		Example: `  namectl auth logout`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := config.Remove(); err != nil {
				return err
			}
			_, _ = fmt.Fprintln(os.Stderr, "Credentials removed.")
			return nil
		},
	}
}

func newAuthTestCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "test",
		Short: "Test authentication by calling the hello endpoint",
		Example: `  namectl auth test
  namectl --sandbox auth test`,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load(flagConfig)
			if err != nil {
				return err
			}

			if cfg.Username == "" || cfg.APIToken == "" {
				return fmt.Errorf("not authenticated — run 'namectl auth login' first")
			}

			server := serverFor(cfg)

			opts := []client.Option{}
			if server != "" {
				opts = append(opts, client.WithServer(server))
			}
			c := client.New(cfg.Username, cfg.APIToken, opts...)

			resp, err := c.Hello(context.Background())
			if err != nil {
				return fmt.Errorf("auth test failed: %w", err)
			}

			_, _ = fmt.Fprintf(os.Stdout, "Authentication successful!\n")
			_, _ = fmt.Fprintf(os.Stdout, "Username:    %s\n", resp.Username)
			_, _ = fmt.Fprintf(os.Stdout, "Server:      %s\n", resp.ServerName)
			_, _ = fmt.Fprintf(os.Stdout, "Server time: %s\n", resp.ServerTime)
			if resp.Motd != "" {
				_, _ = fmt.Fprintf(os.Stdout, "MOTD:        %s\n", resp.Motd)
			}
			return nil
		},
	}
}

// maskToken shows the end of a token, enough to tell two tokens apart, and
// nothing of a short one.
func maskToken(token string) string {
	const shown = 4
	if len(token) < 4*shown {
		return "****"
	}
	return "****" + token[len(token)-shown:]
}
