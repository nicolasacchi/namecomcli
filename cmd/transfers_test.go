package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/nicolasacchi/namecomcli/internal/client"
)

func TestTransfersCmd_Structure(t *testing.T) {
	root := NewRootCmd("test", "", "")
	transfers := findCmd(root, "transfers")
	if transfers == nil {
		t.Fatal("transfers command not found")
	}
	for _, name := range []string{"list", "get", "create", "cancel"} {
		if findCmd(transfers, name) == nil {
			t.Errorf("missing transfers subcommand %q", name)
		}
	}
}

func TestTransfersListCmd(t *testing.T) {
	err := executeWithMock(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/transfers" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(client.ListTransfersResponse{
			Transfers: []*client.Transfer{{DomainName: "example.com", Status: "pending"}},
		})
	}, "transfers", "list")
	if err != nil {
		t.Fatal(err)
	}
}

func TestTransfersGetCmd_RequiresArg(t *testing.T) {
	root := NewRootCmd("test", "", "")
	root.SetArgs([]string{"transfers", "get"})
	if err := root.Execute(); err == nil {
		t.Error("transfers get with no args should fail")
	}
}

func TestTransfersCreateCmd_RequiresAuthCode(t *testing.T) {
	root := NewRootCmd("test", "", "")
	root.SetArgs([]string{"transfers", "create", "example.com"})
	if err := root.Execute(); err == nil {
		t.Error("transfers create without --auth-code should fail")
	}
}
