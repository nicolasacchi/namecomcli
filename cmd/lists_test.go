package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/nicolasacchi/namecomcli/internal/client"
	"github.com/nicolasacchi/namecomcli/internal/config"
	"github.com/nicolasacchi/namecomcli/internal/output"
)

// capture runs a command against the handler, outside agent mode, and returns
// what it printed.
func capture(t *testing.T, handler http.HandlerFunc, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	srv := httptest.NewServer(handler)
	defer srv.Close()
	t.Setenv("CLAUDECODE", "")
	t.Setenv("CLAUDE_CODE", "")
	t.Setenv("NAMECTL_CONFIG_DIR", t.TempDir())
	t.Setenv("NAMECOM_USERNAME", "testuser")
	t.Setenv("NAMECOM_API_TOKEN", "testtoken")

	read := func(target **os.File) func() string {
		r, w, pipeErr := os.Pipe()
		if pipeErr != nil {
			t.Fatal(pipeErr)
		}
		old := *target
		*target = w
		text := make(chan string)
		go func() {
			b, _ := io.ReadAll(r)
			text <- string(b)
		}()
		return func() string {
			*target = old
			_ = w.Close()
			return <-text
		}
	}
	out, errOut := read(&os.Stdout), read(&os.Stderr)
	root := NewRootCmd("test", "", "")
	root.SetArgs(append([]string{"--site", srv.URL}, args...))
	err = root.Execute()
	return out(), errOut(), err
}

// threePages serves one item per page under every name a list uses.
func threePages(w http.ResponseWriter, r *http.Request) {
	page := r.URL.Query().Get("page")
	next := map[string]int{"": 2, "1": 2, "2": 3}[page]
	n := map[string]int{"": 1, "1": 1, "2": 2, "3": 3}[page]
	item := map[string]any{"type": map[int]string{1: "A", 2: "A", 3: "TXT"}[n], "host": fmt.Sprintf("h%d", n)}
	body := map[string]any{}
	if next > 0 {
		body["nextPage"] = next
	}
	for _, key := range []string{"records", "domains", "transfers", "emailForwarding", "urlForwarding", "dnssec", "vanityNameservers", "webhooks", "orders", "refunds", "pricing"} {
		body[key] = []any{item}
	}
	_ = json.NewEncoder(w).Encode(body)
}

func count(t *testing.T, stdout string) int {
	t.Helper()
	var items []map[string]any
	if err := json.Unmarshal([]byte(stdout), &items); err != nil {
		t.Fatalf("%v in %q", err, stdout)
	}
	return len(items)
}

func TestLists_AllReadsEveryPageElseNote(t *testing.T) {
	for _, line := range []string{
		"dns list example.com", "domains list", "transfers list", "email-fwd list example.com",
		"url-fwd list example.com", "dnssec list example.com", "vanity-ns list example.com",
		"webhooks list", "orders list", "refunds list", "premium list", "pricing list",
	} {
		t.Run(line, func(t *testing.T) {
			stdout, stderr, err := capture(t, threePages, strings.Fields(line)...)
			if err != nil {
				t.Fatal(err)
			}
			if n := count(t, stdout); n != 1 || !strings.Contains(stderr, "--all") {
				t.Errorf("one page: %d items, stderr %q, want 1 and a note", n, stderr)
			}

			stdout, stderr, err = capture(t, threePages, append(strings.Fields(line), "--all")...)
			if err != nil {
				t.Fatal(err)
			}
			if n := count(t, stdout); n != 3 || stderr != "" {
				t.Errorf("--all: %d items, stderr %q, want 3 and no note", n, stderr)
			}
		})
	}
}

func TestLists_AgentEnvelopeSaysTruncated(t *testing.T) {
	stdout, _, err := capture(t, threePages, "orders", "list", "--agent")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout, `"truncated":true`) {
		t.Errorf("stdout = %s", stdout)
	}
}

func TestLists_AllStopsOnALoop(t *testing.T) {
	loop := func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"nextPage":1}`)) }
	if _, _, err := capture(t, loop, "orders", "list", "--all"); err == nil {
		t.Error("no error for a page followed by itself")
	}
}

func TestLists_AllAndPageExcludeEachOther(t *testing.T) {
	if _, _, err := capture(t, threePages, "orders", "list", "--all", "--page", "2"); err == nil {
		t.Error("no error")
	}
}

func TestDNSList_FilterReadsEveryPage(t *testing.T) {
	stdout, stderr, err := capture(t, threePages, "dns", "list", "example.com", "--type", "txt")
	if err != nil {
		t.Fatal(err)
	}
	if n := count(t, stdout); n != 1 || stderr != "" {
		t.Errorf("%d items, stderr %q, want the record of page 3", n, stderr)
	}

	stdout, stderr, err = capture(t, threePages, "dns", "list", "example.com", "--type", "TXT", "--page", "1")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(stdout) != "[]" || !strings.Contains(stderr, "--all") {
		t.Errorf("one page: stdout %q, stderr %q, want [] and a note", stdout, stderr)
	}
}

func TestOutput_Precedence(t *testing.T) {
	tests := []struct {
		name, flag, env, want string
	}{
		{"piped", "", "", "["},
		{"variable", "", "yaml", "- "},
		{"flag wins", "json", "yaml", "["},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("NAMECTL_OUTPUT", tt.env)
			args := []string{"orders", "list", "--all"}
			if tt.flag != "" {
				args = append(args, "-o", tt.flag)
			}
			stdout, _, err := capture(t, threePages, args...)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(stdout, tt.want) {
				t.Errorf("stdout = %q, want prefix %q", stdout, tt.want)
			}
		})
	}

	t.Run("config file", func(t *testing.T) {
		flagOutput = ""
		got, err := chooseFormat(false, &config.Config{DefaultOutput: "wide"})
		if err != nil || got != output.FormatWide {
			t.Errorf("format = %v, err = %v, want wide", got, err)
		}
		if _, err := chooseFormat(false, &config.Config{DefaultOutput: "xml"}); err == nil {
			t.Error("no error for an unknown default_output")
		}
	})
}

func TestServerFor_SandboxByName(t *testing.T) {
	flagSite, flagSandbox = "", false
	if got := serverFor(&config.Config{Server: "sandbox"}); got != client.SandboxServer {
		t.Errorf("server = %q", got)
	}
}

func TestAuthStatus_MasksTheToken(t *testing.T) {
	for token, want := range map[string]string{
		"abc":                      "****", // used to panic
		"abcdefgh":                 "****", // used to be shown whole
		"dummy-token-0123456789yz": "****89yz",
	} {
		t.Run(want, func(t *testing.T) {
			stdout, _, err := capture(t, threePages, "auth", "status")
			if err != nil || strings.Contains(stdout, "testtoken") {
				t.Errorf("stdout = %q, err = %v", stdout, err)
			}
			if got := maskToken(token); got != want {
				t.Errorf("maskToken = %q, want %q", got, want)
			}
		})
	}
}
