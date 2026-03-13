package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/nicolasacchi/namecomcli/cmd"
	"github.com/nicolasacchi/namecomcli/internal/agent"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	if err := cmd.Execute(version, commit, date); err != nil {
		if agent.IsAgentMode() {
			env := map[string]interface{}{
				"success": false,
				"error":   err.Error(),
			}
			enc := json.NewEncoder(os.Stdout)
			enc.SetEscapeHTML(false)
			enc.Encode(env)
		} else {
			fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		}
		os.Exit(1)
	}
}
