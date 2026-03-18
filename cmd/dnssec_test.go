package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/nicolasacchi/namecomcli/internal/client"
)

func TestDNSSECCmd_Structure(t *testing.T) {
	root := NewRootCmd("test", "", "")
	dnssec := findCmd(root, "dnssec")
	if dnssec == nil {
		t.Fatal("dnssec command not found")
	}
	for _, name := range []string{"list", "get", "create", "delete"} {
		if findCmd(dnssec, name) == nil {
			t.Errorf("missing dnssec subcommand %q", name)
		}
	}
}

func TestDNSSECListCmd(t *testing.T) {
	err := executeWithMock(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(client.ListDNSSECResponse{
			DNSSECs: []*client.DNSSEC{
				{DomainName: "example.com", KeyTag: 12345, Algorithm: 13},
			},
		})
	}, "dnssec", "list", "example.com")
	if err != nil {
		t.Fatal(err)
	}
}

func TestDNSSECCreateCmd_RequiresFlags(t *testing.T) {
	root := NewRootCmd("test", "", "")
	dnssec := findCmd(root, "dnssec")
	create := findCmd(dnssec, "create")
	for _, flag := range []string{"key-tag", "algorithm", "digest-type", "digest"} {
		if create.Flags().Lookup(flag) == nil {
			t.Errorf("missing --%s flag", flag)
		}
	}
}

func TestDNSSECDeleteCmd_RequiresTwoArgs(t *testing.T) {
	root := NewRootCmd("test", "", "")
	root.SetArgs([]string{"dnssec", "delete", "example.com"})
	if err := root.Execute(); err == nil {
		t.Error("dnssec delete with 1 arg should fail")
	}
}
