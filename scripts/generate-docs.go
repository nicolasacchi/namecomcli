//go:build ignore
// +build ignore

package main

import (
	"fmt"
	"os"

	"github.com/nicolasacchi/namecomcli/cmd"
	"github.com/spf13/cobra/doc"
)

func main() {
	root := cmd.NewRootCmd("dev", "none", "unknown")
	if err := os.MkdirAll("docs/commands", 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating docs dir: %v\n", err)
		os.Exit(1)
	}
	if err := doc.GenMarkdownTree(root, "docs/commands"); err != nil {
		fmt.Fprintf(os.Stderr, "Error generating docs: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Documentation generated in docs/commands/")
}
