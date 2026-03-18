package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/nicolasacchi/namecomcli/internal/client"
)

func TestPricingCmd_Structure(t *testing.T) {
	root := NewRootCmd("test", "", "")
	pricing := findCmd(root, "pricing")
	if pricing == nil {
		t.Fatal("pricing command not found")
	}
	for _, name := range []string{"list", "get"} {
		if findCmd(pricing, name) == nil {
			t.Errorf("missing pricing subcommand %q", name)
		}
	}
}

func TestPricingListCmd(t *testing.T) {
	err := executeWithMock(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(client.ListTLDPricingResponse{
			Pricing: []*client.TLDPricing{{TLD: "com", RegistrationPrice: 12.99}},
		})
	}, "pricing", "list")
	if err != nil {
		t.Fatal(err)
	}
}

func TestPricingGetCmd_RequiresArg(t *testing.T) {
	root := NewRootCmd("test", "", "")
	root.SetArgs([]string{"pricing", "get"})
	if err := root.Execute(); err == nil {
		t.Error("pricing get with no args should fail")
	}
}
