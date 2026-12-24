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
				fmt.Fprint(os.Stderr, "Username: ")
				scanner := bufio.NewScanner(os.Stdin)
				if scanner.Scan() {
					username = strings.TrimSpace(scanner.Text())
				}
			}
			if username == "" {
				return fmt.Errorf("username is required")
			}

			if token == "" {
				fmt.Fprint(os.Stderr, "API Token: ")
				raw, err := term.ReadPassword(int(syscall.Stdin))
				if err != nil {
					return fmt.Errorf("read token: %w", err)
				}
				fmt.Fprintln(os.Stderr)
				token = strings.TrimSpace(string(raw))
			}
			if token == "" {
				return fmt.Errorf("API token is required")
			}

			// Determine server
			server := ""
			if flagSandbox {
				server = client.SandboxServer
			} else if flagSite != "" {
				server = flagSite
			}

			// Validate credentials
			opts := []client.Option{}
			if server != "" {
				opts = append(opts, client.WithServer(server))
			}
			c := client.New(username, token, opts...)

			fmt.Fprint(os.Stderr, "Validating credentials... ")
			resp, err := c.Hello(context.Background())
			if err != nil {
				fmt.Fprintln(os.Stderr, "failed")
				return fmt.Errorf("auth validation: %w", err)
			}
			fmt.Fprintln(os.Stderr, "ok")

			// Save config
			cfg := &config.Config{
				Username:      username,
				APIToken:      token,
				Server:        server,
				DefaultOutput: "json",
			}
			if err := config.Save(cfg); err != nil {
				return fmt.Errorf("save config: %w", err)
			}

			fp, _ := config.FilePath()
			fmt.Fprintf(os.Stderr, "Authenticated as %s\n", resp.Username)
			fmt.Fprintf(os.Stderr, "Credentials saved to %s\n", fp)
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
				fmt.Fprintln(os.Stderr, "Not authenticated. Run 'namectl auth login' to set up credentials.")
				return nil
			}

			server := cfg.Server
			if server == "" {
				server = client.ProductionServer
			}

			fmt.Fprintf(os.Stdout, "Username:    %s\n", cfg.Username)
			fmt.Fprintf(os.Stdout, "Server:      %s\n", server)
			fmt.Fprintf(os.Stdout, "Config file: %s\n", fp)
			fmt.Fprintf(os.Stdout, "Token:       %s...%s\n", cfg.APIToken[:4], cfg.APIToken[len(cfg.APIToken)-4:])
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
			fmt.Fprintln(os.Stderr, "Credentials removed.")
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

			server := cfg.Server
			if flagSandbox {
				server = client.SandboxServer
			} else if flagSite != "" {
				server = flagSite
			}

			opts := []client.Option{}
			if server != "" {
				opts = append(opts, client.WithServer(server))
			}
			c := client.New(cfg.Username, cfg.APIToken, opts...)

			resp, err := c.Hello(context.Background())
			if err != nil {
				return fmt.Errorf("auth test failed: %w", err)
			}

			fmt.Fprintf(os.Stdout, "Authentication successful!\n")
			fmt.Fprintf(os.Stdout, "Username:    %s\n", resp.Username)
			fmt.Fprintf(os.Stdout, "Server:      %s\n", resp.ServerName)
			fmt.Fprintf(os.Stdout, "Server time: %s\n", resp.ServerTime)
			if resp.Motd != "" {
				fmt.Fprintf(os.Stdout, "MOTD:        %s\n", resp.Motd)
			}
			return nil
		},
	}
}
