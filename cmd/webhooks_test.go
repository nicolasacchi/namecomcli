package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/nicolasacchi/namecomcli/internal/client"
)

func TestWebhooksCmd_Structure(t *testing.T) {
	root := NewRootCmd("test", "", "")
	webhooks := findCmd(root, "webhooks")
	if webhooks == nil {
		t.Fatal("webhooks command not found")
	}
	for _, name := range []string{"list", "get", "create", "update", "delete"} {
		if findCmd(webhooks, name) == nil {
			t.Errorf("missing webhooks subcommand %q", name)
		}
	}
}

func TestWebhooksListCmd(t *testing.T) {
	err := executeWithMock(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(client.ListWebhooksResponse{
			Webhooks: []*client.Webhook{
				{ID: 1, URL: "https://hook.example.com"},
			},
		})
	}, "webhooks", "list")
	if err != nil {
		t.Fatal(err)
	}
}

func TestWebhooksCreateCmd_RequiresURLFlag(t *testing.T) {
	root := NewRootCmd("test", "", "")
	webhooks := findCmd(root, "webhooks")
	create := findCmd(webhooks, "create")
	if create.Flags().Lookup("url") == nil {
		t.Error("missing --url flag")
	}
}

func TestWebhooksDeleteCmd_RequiresArg(t *testing.T) {
	root := NewRootCmd("test", "", "")
	root.SetArgs([]string{"webhooks", "delete"})
	if err := root.Execute(); err == nil {
		t.Error("webhooks delete with no args should fail")
	}
}
