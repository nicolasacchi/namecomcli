package cmd

import (
	"testing"
)

func TestVersionCmd(t *testing.T) {
	root := NewRootCmd("1.2.3", "abc123", "2024-01-01")
	root.SetArgs([]string{"version"})
	// version doesn't need credentials, it's in skipInit
	err := root.Execute()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
