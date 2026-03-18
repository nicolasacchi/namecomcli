package cmd

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestNewRootCmd_HasSubcommands(t *testing.T) {
	root := NewRootCmd("test", "abc123", "2024-01-01")

	expected := []string{
		"version", "hello", "auth", "dns", "domains", "transfers",
		"email-fwd", "url-fwd", "dnssec", "vanity-ns", "webhooks",
		"orders", "refunds", "premium", "pricing", "account",
		"contacts", "completion",
	}

	cmds := root.Commands()
	names := make(map[string]bool)
	for _, c := range cmds {
		names[c.Name()] = true
	}

	for _, exp := range expected {
		if !names[exp] {
			t.Errorf("missing subcommand %q", exp)
		}
	}
}

func TestSkipInit(t *testing.T) {
	tests := []struct {
		name       string
		cmdName    string
		parentName string
		want       bool
	}{
		{"version", "version", "", true},
		{"completion", "completion", "", true},
		{"help", "help", "", true},
		{"bash completion", "bash", "", true},
		{"zsh completion", "zsh", "", true},
		{"auth login", "login", "auth", true},
		{"auth status", "status", "auth", true},
		{"dns list", "list", "dns", false},
		{"domains get", "get", "domains", false},
		{"hello", "hello", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &cobra.Command{Use: tt.cmdName}
			if tt.parentName != "" {
				parent := &cobra.Command{Use: tt.parentName}
				parent.AddCommand(cmd)
			}
			got := skipInit(cmd)
			if got != tt.want {
				t.Errorf("skipInit(%q) = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}

func TestGlobalFlags_Registered(t *testing.T) {
	root := NewRootCmd("test", "", "")
	flags := []string{
		"output", "yes", "sandbox", "site", "config",
		"verbose", "debug", "dry-run", "agent", "no-color",
		"all", "page", "per-page",
	}

	for _, name := range flags {
		if root.PersistentFlags().Lookup(name) == nil {
			t.Errorf("missing global flag --%s", name)
		}
	}
}

func TestGlobalFlags_ShortFlags(t *testing.T) {
	root := NewRootCmd("test", "", "")
	shorts := map[string]string{
		"output":  "o",
		"yes":     "y",
		"verbose": "v",
	}
	for name, short := range shorts {
		f := root.PersistentFlags().Lookup(name)
		if f == nil {
			t.Errorf("missing flag --%s", name)
			continue
		}
		if f.Shorthand != short {
			t.Errorf("--%s shorthand = %q, want %q", name, f.Shorthand, short)
		}
	}
}
