package confirm

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// Ask prompts the user for yes/no confirmation. Returns true if confirmed.
// If autoYes is true (--yes flag or agent mode), returns true immediately.
func Ask(prompt string, autoYes bool) bool {
	return AskWith(prompt, autoYes, os.Stdin, os.Stderr)
}

// AskWith prompts using the provided reader and writer (for testing).
func AskWith(prompt string, autoYes bool, in io.Reader, out io.Writer) bool {
	if autoYes {
		return true
	}
	fmt.Fprintf(out, "%s [y/N]: ", prompt)
	scanner := bufio.NewScanner(in)
	if scanner.Scan() {
		answer := strings.TrimSpace(strings.ToLower(scanner.Text()))
		return answer == "y" || answer == "yes"
	}
	return false
}
