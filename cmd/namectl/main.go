package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime/debug"

	"github.com/nicolasacchi/namecomcli/cmd"
	"github.com/nicolasacchi/namecomcli/internal/confirm"
)

// exitNotConfirmed marks a change refused for lack of --yes.
const exitNotConfirmed = 6

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	// go install sets no ldflags, but records the module version.
	if bi, ok := debug.ReadBuildInfo(); version == "dev" && ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		version = bi.Main.Version
	}
	if err := cmd.Execute(version, commit, date); err != nil {
		var hinted interface{ Hint() string }
		hint := ""
		if errors.As(err, &hinted) {
			hint = hinted.Hint()
		}
		if cmd.AgentMode() {
			env := map[string]interface{}{
				"success": false,
				"error":   err.Error(),
			}
			if hint != "" {
				env["hint"] = hint
			}
			enc := json.NewEncoder(os.Stdout)
			enc.SetEscapeHTML(false)
			_ = enc.Encode(env)
		} else {
			_, _ = fmt.Fprintf(os.Stderr, "Error: %s\n", err)
			if hint != "" {
				_, _ = fmt.Fprintf(os.Stderr, "Hint: %s\n", hint)
			}
		}
		var refused *confirm.RefusedError
		if errors.As(err, &refused) {
			os.Exit(exitNotConfirmed)
		}
		os.Exit(1)
	}
}
