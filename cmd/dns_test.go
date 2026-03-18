package cmd

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/nicolasacchi/namecomcli/internal/client"
)

func TestDNSCmd_Structure(t *testing.T) {
	root := NewRootCmd("test", "", "")
	dns := findCmd(root, "dns")
	if dns == nil {
		t.Fatal("dns command not found")
	}

	expected := []string{"list", "get", "create", "update", "delete"}
	for _, name := range expected {
		if findCmd(dns, name) == nil {
			t.Errorf("missing dns subcommand %q", name)
		}
	}
}

func TestDNSList_RequiresOneArg(t *testing.T) {
	root := NewRootCmd("test", "", "")
	root.SetArgs([]string{"dns", "list"})
	err := root.Execute()
	if err == nil {
		t.Error("dns list with no args should fail")
	}
}

func TestDNSList_HasFilterFlags(t *testing.T) {
	root := NewRootCmd("test", "", "")
	dns := findCmd(root, "dns")
	list := findCmd(dns, "list")
	if list == nil {
		t.Fatal("dns list not found")
	}
	if list.Flags().Lookup("type") == nil {
		t.Error("missing --type flag on dns list")
	}
	if list.Flags().Lookup("host") == nil {
		t.Error("missing --host flag on dns list")
	}
}

func TestDNSGet_RequiresTwoArgs(t *testing.T) {
	root := NewRootCmd("test", "", "")
	root.SetArgs([]string{"dns", "get", "example.com"})
	err := root.Execute()
	if err == nil {
		t.Error("dns get with 1 arg should fail")
	}
}

func TestDNSDelete_RequiresTwoArgs(t *testing.T) {
	root := NewRootCmd("test", "", "")
	root.SetArgs([]string{"dns", "delete", "example.com"})
	err := root.Execute()
	if err == nil {
		t.Error("dns delete with 1 arg should fail")
	}
}

func TestDNSCreate_RequiresFlags(t *testing.T) {
	root := NewRootCmd("test", "", "")
	dns := findCmd(root, "dns")
	create := findCmd(dns, "create")
	if create == nil {
		t.Fatal("dns create not found")
	}
	if create.Flags().Lookup("type") == nil {
		t.Error("missing --type flag")
	}
	if create.Flags().Lookup("answer") == nil {
		t.Error("missing --answer flag")
	}
	if create.Flags().Lookup("host") == nil {
		t.Error("missing --host flag")
	}
	if create.Flags().Lookup("ttl") == nil {
		t.Error("missing --ttl flag")
	}
	if create.Flags().Lookup("priority") == nil {
		t.Error("missing --priority flag")
	}
}

func TestDNSListCmd_RunE(t *testing.T) {
	err := executeWithMock(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/core/v1/domains/example.com/records" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(client.ListRecordsResponse{
			Records: []*client.Record{
				{ID: 1, Type: "A", Host: "www", Answer: "1.2.3.4", TTL: 300},
			},
		})
	}, "dns", "list", "example.com")
	if err != nil {
		t.Fatal(err)
	}
}

func TestDNSCreateCmd_RunE(t *testing.T) {
	err := executeWithMock(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(client.Record{ID: 42, Type: "A", Host: "www", Answer: "1.2.3.4"})
	}, "dns", "create", "example.com", "--type", "A", "--answer", "1.2.3.4", "--host", "www")
	if err != nil {
		t.Fatal(err)
	}
}

func TestDNSDeleteCmd_RunE(t *testing.T) {
	err := executeWithMock(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}, "dns", "delete", "example.com", "123")
	if err != nil {
		t.Fatal(err)
	}
}

func TestFilterRecords(t *testing.T) {
	records := []*client.Record{
		{ID: 1, Type: "A", Host: "www"},
		{ID: 2, Type: "CNAME", Host: "blog"},
		{ID: 3, Type: "A", Host: "mail"},
		{ID: 4, Type: "MX", Host: ""},
	}

	// No filter
	got := filterRecords(records, "", "")
	if len(got) != 4 {
		t.Errorf("no filter: got %d, want 4", len(got))
	}

	// Filter by type
	got = filterRecords(records, "A", "")
	if len(got) != 2 {
		t.Errorf("type=A: got %d, want 2", len(got))
	}

	// Filter by host
	got = filterRecords(records, "", "www")
	if len(got) != 1 {
		t.Errorf("host=www: got %d, want 1", len(got))
	}

	// Filter by both
	got = filterRecords(records, "A", "mail")
	if len(got) != 1 {
		t.Errorf("type=A,host=mail: got %d, want 1", len(got))
	}

	// No match
	got = filterRecords(records, "TXT", "")
	if len(got) != 0 {
		t.Errorf("type=TXT: got %d, want 0", len(got))
	}
}
