package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/nicolasacchi/namecomcli/internal/client"
)

func TestURLFwdCmd_Structure(t *testing.T) {
	root := NewRootCmd("test", "", "")
	urlFwd := findCmd(root, "url-fwd")
	if urlFwd == nil {
		t.Fatal("url-fwd command not found")
	}
	for _, name := range []string{"list", "get", "create", "update", "delete"} {
		if findCmd(urlFwd, name) == nil {
			t.Errorf("missing url-fwd subcommand %q", name)
		}
	}
}

func TestURLFwdListCmd(t *testing.T) {
	err := executeWithMock(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(client.ListURLForwardingResponse{
			URLForwarding: []*client.URLForwarding{
				{Host: "www", ForwardsTo: "https://other.com", Type: "redirect"},
			},
		})
	}, "url-fwd", "list", "example.com")
	if err != nil {
		t.Fatal(err)
	}
}

func TestURLFwdCreateCmd_RequiresFlags(t *testing.T) {
	root := NewRootCmd("test", "", "")
	urlFwd := findCmd(root, "url-fwd")
	create := findCmd(urlFwd, "create")
	if create.Flags().Lookup("host") == nil {
		t.Error("missing --host flag")
	}
	if create.Flags().Lookup("forwards-to") == nil {
		t.Error("missing --forwards-to flag")
	}
}
