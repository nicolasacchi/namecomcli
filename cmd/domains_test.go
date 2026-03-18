package cmd

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestDomainsCmd_Structure(t *testing.T) {
	root := NewRootCmd("test", "", "")
	domains := findCmd(root, "domains")
	if domains == nil {
		t.Fatal("domains command not found")
	}

	expected := []string{
		"list", "get", "create", "delete", "search", "check",
		"renew", "lock", "unlock", "set-nameservers", "set-contacts",
		"get-auth-code", "enable-autorenew", "disable-autorenew",
		"purchase-privacy",
	}
	for _, name := range expected {
		if findCmd(domains, name) == nil {
			t.Errorf("missing domains subcommand %q", name)
		}
	}
}

func TestDomainsCheck_RequiresAtLeastOneArg(t *testing.T) {
	root := NewRootCmd("test", "", "")
	root.SetArgs([]string{"domains", "check"})
	err := root.Execute()
	if err == nil {
		t.Error("domains check with no args should fail")
	}
}

func TestDomainsSearch_RequiresExactlyOneArg(t *testing.T) {
	root := NewRootCmd("test", "", "")
	root.SetArgs([]string{"domains", "search"})
	err := root.Execute()
	if err == nil {
		t.Error("domains search with no args should fail")
	}
}

func TestDomainsSearch_HasTLDsFlag(t *testing.T) {
	root := NewRootCmd("test", "", "")
	domains := findCmd(root, "domains")
	search := findCmd(domains, "search")
	if search == nil {
		t.Fatal("domains search not found")
	}
	if search.Flags().Lookup("tlds") == nil {
		t.Error("missing --tlds flag")
	}
}

func TestDomainsCreate_RequiresOneArg(t *testing.T) {
	root := NewRootCmd("test", "", "")
	root.SetArgs([]string{"domains", "create"})
	err := root.Execute()
	if err == nil {
		t.Error("domains create with no args should fail")
	}
}

func TestDomainsSetNameservers_HasNSFlag(t *testing.T) {
	root := NewRootCmd("test", "", "")
	domains := findCmd(root, "domains")
	setNS := findCmd(domains, "set-nameservers")
	if setNS == nil {
		t.Fatal("domains set-nameservers not found")
	}
	if setNS.Flags().Lookup("ns") == nil {
		t.Error("missing --ns flag")
	}
}

func findCmd(parent *cobra.Command, name string) *cobra.Command {
	for _, c := range parent.Commands() {
		if c.Name() == name {
			return c
		}
	}
	return nil
}
