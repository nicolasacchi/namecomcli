package cmd

import (
	"testing"
)

func TestContactsCmd_Structure(t *testing.T) {
	root := NewRootCmd("test", "", "")
	contacts := findCmd(root, "contacts")
	if contacts == nil {
		t.Fatal("contacts command not found")
	}
	if findCmd(contacts, "verify") == nil {
		t.Error("missing contacts verify subcommand")
	}
}

func TestContactsVerifyCmd_RequiresArg(t *testing.T) {
	root := NewRootCmd("test", "", "")
	root.SetArgs([]string{"contacts", "verify"})
	if err := root.Execute(); err == nil {
		t.Error("contacts verify with no args should fail")
	}
}
