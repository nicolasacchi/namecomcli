package cmd

import (
	"testing"
)

func TestRefundsCmd_Structure(t *testing.T) {
	root := NewRootCmd("test", "", "")
	refunds := findCmd(root, "refunds")
	if refunds == nil {
		t.Fatal("refunds command not found")
	}
	for _, name := range []string{"list", "get"} {
		if findCmd(refunds, name) == nil {
			t.Errorf("missing refunds subcommand %q", name)
		}
	}
}

func TestRefundsGetCmd_RequiresArg(t *testing.T) {
	root := NewRootCmd("test", "", "")
	root.SetArgs([]string{"refunds", "get"})
	if err := root.Execute(); err == nil {
		t.Error("refunds get with no args should fail")
	}
}
