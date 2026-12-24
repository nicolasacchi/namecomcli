package confirm

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// RefusedError reports a change that nobody approved. Nothing was sent.
type RefusedError struct {
	Prompt string
}

func (e *RefusedError) Error() string {
	return "not confirmed: " + e.Prompt
}

// Hint tells the caller how to approve the change.
func (e *RefusedError) Hint() string {
	return "add --yes to approve it, or --dry-run to see the request without sending it"
}

// Require returns nil when the change is approved, by yes (--yes) or by an
// interactive "y". With interactive false it never reads stdin.
func Require(prompt string, yes, interactive bool) error {
	return requireWith(prompt, yes, interactive, os.Stdin, os.Stderr)
}

func requireWith(prompt string, yes, interactive bool, in io.Reader, out io.Writer) error {
	if yes || (interactive && ask(prompt, in, out)) {
		return nil
	}
	return &RefusedError{Prompt: prompt}
}

func ask(prompt string, in io.Reader, out io.Writer) bool {
	_, _ = fmt.Fprintf(out, "%s [y/N]: ", prompt)
	scanner := bufio.NewScanner(in)
	if !scanner.Scan() {
		return false
	}
	answer := strings.TrimSpace(strings.ToLower(scanner.Text()))
	return answer == "y" || answer == "yes"
}
