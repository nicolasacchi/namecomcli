package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/nicolasacchi/namecomcli/internal/client"
)

func TestOrdersCmd_Structure(t *testing.T) {
	root := NewRootCmd("test", "", "")
	orders := findCmd(root, "orders")
	if orders == nil {
		t.Fatal("orders command not found")
	}
	for _, name := range []string{"list", "get"} {
		if findCmd(orders, name) == nil {
			t.Errorf("missing orders subcommand %q", name)
		}
	}
}

func TestOrdersListCmd(t *testing.T) {
	err := executeWithMock(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(client.ListOrdersResponse{
			Orders: []*client.Order{{ID: 100, FinalAmount: 9.99, Currency: "USD"}},
		})
	}, "orders", "list")
	if err != nil {
		t.Fatal(err)
	}
}

func TestOrdersGetCmd_RequiresArg(t *testing.T) {
	root := NewRootCmd("test", "", "")
	root.SetArgs([]string{"orders", "get"})
	if err := root.Execute(); err == nil {
		t.Error("orders get with no args should fail")
	}
}
