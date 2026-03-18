package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/nicolasacchi/namecomcli/internal/client"
)

func TestAccountCmd_Structure(t *testing.T) {
	root := NewRootCmd("test", "", "")
	account := findCmd(root, "account")
	if account == nil {
		t.Fatal("account command not found")
	}
	if findCmd(account, "balance") == nil {
		t.Error("missing account balance subcommand")
	}
}

func TestAccountBalanceCmd(t *testing.T) {
	err := executeWithMock(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/accountinfo/balance" {
			t.Errorf("path = %s, want /core/v1/accountinfo/balance", r.URL.Path)
		}
		json.NewEncoder(w).Encode(client.AccountBalance{Balance: 42.50})
	}, "account", "balance")
	if err != nil {
		t.Fatal(err)
	}
}
