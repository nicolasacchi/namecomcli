package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestMain lets the test binary act as namectl.
func TestMain(m *testing.M) {
	if os.Getenv("NAMECTL_TEST_MAIN") == "1" {
		main()
		return
	}
	os.Exit(m.Run())
}

func namectl(t *testing.T, env []string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	c := exec.Command(os.Args[0], args...)
	c.Env = append([]string{"NAMECTL_TEST_MAIN=1", "HOME=" + t.TempDir()}, env...)
	var out, errOut bytes.Buffer
	c.Stdout, c.Stderr = &out, &errOut
	err := c.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	return out.String(), errOut.String(), c.ProcessState.ExitCode()
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name     string
		env      []string
		args     string
		envelope bool
	}{
		{"typo in a group", nil, "dns lisst", false},
		{"typo at the root", nil, "dnss", false},
		{"--agent", nil, "orders list --agent", true},
		{"--agent after a bad flag", nil, "orders list --nope --agent", true},
		{"typo with --agent", nil, "dns lisst --agent", true},
		{"CLAUDECODE", []string{"CLAUDECODE=1"}, "orders list", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, stderr, code := namectl(t, tt.env, strings.Fields(tt.args)...)
			if code != 1 {
				t.Errorf("exit code = %d, want 1", code)
			}
			if got := strings.HasPrefix(stdout, `{"error":`); got != tt.envelope {
				t.Errorf("stdout = %q, want an envelope: %v", stdout, tt.envelope)
			}
			if got := strings.Contains(stderr, "Error:"); got == tt.envelope {
				t.Errorf("stderr = %q", stderr)
			}
		})
	}
}

func TestGroupWithoutSubcommandShowsHelp(t *testing.T) {
	if stdout, _, code := namectl(t, nil, "dns"); code != 0 || !strings.Contains(stdout, "Usage:") {
		t.Errorf("exit code = %d, stdout = %q", code, stdout)
	}
}
