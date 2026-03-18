package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/nicolasacchi/namecomcli/internal/client"
)

func TestVanityNSCmd_Structure(t *testing.T) {
	root := NewRootCmd("test", "", "")
	vanityNS := findCmd(root, "vanity-ns")
	if vanityNS == nil {
		t.Fatal("vanity-ns command not found")
	}
	for _, name := range []string{"list", "get", "create", "update", "delete"} {
		if findCmd(vanityNS, name) == nil {
			t.Errorf("missing vanity-ns subcommand %q", name)
		}
	}
}

func TestVanityNSListCmd(t *testing.T) {
	err := executeWithMock(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(client.ListVanityNameserversResponse{
			VanityNameservers: []*client.VanityNameserver{
				{Hostname: "ns1.example.com", IPs: []string{"1.2.3.4"}},
			},
		})
	}, "vanity-ns", "list", "example.com")
	if err != nil {
		t.Fatal(err)
	}
}

func TestVanityNSCreateCmd_RequiresFlags(t *testing.T) {
	root := NewRootCmd("test", "", "")
	vanityNS := findCmd(root, "vanity-ns")
	create := findCmd(vanityNS, "create")
	if create.Flags().Lookup("hostname") == nil {
		t.Error("missing --hostname flag")
	}
	if create.Flags().Lookup("ip") == nil {
		t.Error("missing --ip flag")
	}
}
