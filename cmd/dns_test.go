package cmd

import (
	"testing"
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
