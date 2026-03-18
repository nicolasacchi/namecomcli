package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/nicolasacchi/namecomcli/internal/client"
)

func TestEmailFwdCmd_Structure(t *testing.T) {
	root := NewRootCmd("test", "", "")
	emailFwd := findCmd(root, "email-fwd")
	if emailFwd == nil {
		t.Fatal("email-fwd command not found")
	}
	for _, name := range []string{"list", "get", "create", "update", "delete"} {
		if findCmd(emailFwd, name) == nil {
			t.Errorf("missing email-fwd subcommand %q", name)
		}
	}
}

func TestEmailFwdListCmd(t *testing.T) {
	err := executeWithMock(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(client.ListEmailForwardingResponse{
			EmailForwarding: []*client.EmailForwarding{
				{EmailBox: "info", EmailTo: "user@gmail.com"},
			},
		})
	}, "email-fwd", "list", "example.com")
	if err != nil {
		t.Fatal(err)
	}
}

func TestEmailFwdGetCmd_RequiresTwoArgs(t *testing.T) {
	root := NewRootCmd("test", "", "")
	root.SetArgs([]string{"email-fwd", "get", "example.com"})
	if err := root.Execute(); err == nil {
		t.Error("email-fwd get with 1 arg should fail")
	}
}

func TestEmailFwdCreateCmd_RequiresFlags(t *testing.T) {
	root := NewRootCmd("test", "", "")
	emailFwd := findCmd(root, "email-fwd")
	create := findCmd(emailFwd, "create")
	if create.Flags().Lookup("from") == nil {
		t.Error("missing --from flag")
	}
	if create.Flags().Lookup("to") == nil {
		t.Error("missing --to flag")
	}
}
