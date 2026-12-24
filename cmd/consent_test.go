package cmd

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nicolasacchi/namecomcli/internal/client"
	"github.com/nicolasacchi/namecomcli/internal/confirm"
)

// Every command that asks for consent, with arguments that reach the request.
var changes = []string{
	"dns create example.com --type A --host www --answer 1.2.3.4",
	"dns update example.com 5 --answer 5.6.7.8",
	"dns delete example.com 5",
	"dnssec create example.com --algorithm 13 --digest AB --digest-type 2 --key-tag 1",
	"dnssec delete example.com 5",
	"domains create example.com --years 1",
	"domains delete example.com",
	"domains renew example.com --years 1",
	"domains set-nameservers example.com --ns ns1.example.com",
	"domains set-contacts example.com --first-name Ada",
	"domains purchase-privacy example.com",
	"email-fwd create example.com --from info --to a@example.org",
	"email-fwd update example.com info --to a@example.org",
	"email-fwd delete example.com info",
	"transfers create example.com --auth-code X",
	"transfers cancel example.com",
	"url-fwd create example.com --host www --forwards-to https://example.org",
	"url-fwd update example.com www --forwards-to https://example.org",
	"url-fwd delete example.com www",
	"vanity-ns create example.com --hostname ns1 --ip 1.2.3.4",
	"vanity-ns update example.com ns1 --ip 1.2.3.4",
	"vanity-ns delete example.com ns1",
	"webhooks create --url https://example.org --event domain.transfer.status_change",
	"webhooks update 5 --url https://example.org",
	"webhooks delete 5",
}

// domainBody has complete contacts, which set-contacts reads first.
const domainBody = `{"contacts":{
	"registrant":{"firstName":"Rea","lastName":"Gistrant","address1":"1 Main St","city":"Springfield","state":"IL","zip":"62701","country":"US","email":"rea@example.com","phone":"+1.5550000001","companyName":"Example Inc"},
	"admin":{"firstName":"Adam","lastName":"Min","address1":"2 Main St","city":"Springfield","state":"IL","zip":"62701","country":"US","email":"adam@example.com","phone":"+1.5550000002"},
	"tech":{"firstName":"Tess","lastName":"Ech","address1":"3 Main St","city":"Springfield","state":"IL","zip":"62701","country":"US","email":"tess@example.com","phone":"+1.5550000003"},
	"billing":{"firstName":"Bill","lastName":"Ing","address1":"4 Main St","city":"Springfield","state":"IL","zip":"62701","country":"US","email":"bill@example.com","phone":"+1.5550000004"}}}`

// run executes a command and returns the changes that reached the server.
func run(t *testing.T, args ...string) (sent []string, err error) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			sent = append(sent, r.Method+" "+r.URL.Path)
		}
		_, _ = w.Write([]byte(domainBody))
	}))
	defer srv.Close()
	t.Setenv("NAMECOM_USERNAME", "testuser")
	t.Setenv("NAMECOM_API_TOKEN", "testtoken")

	root := NewRootCmd("test", "", "")
	root.SetArgs(append([]string{"--site", srv.URL, "--output", "json"}, args...))
	err = root.Execute()
	return sent, err
}

func TestChanges_AgentNeedsYes(t *testing.T) {
	t.Setenv("CLAUDE_CODE", "1")
	for _, line := range changes {
		t.Run(line, func(t *testing.T) {
			args := strings.Fields(line)

			sent, err := run(t, args...)
			var refused *confirm.RefusedError
			if !errors.As(err, &refused) {
				t.Errorf("without --yes: err = %v, want a refusal", err)
			}
			if len(sent) != 0 {
				t.Errorf("without --yes: sent %v", sent)
			}

			sent, err = run(t, append(args, "--yes")...)
			if err != nil || len(sent) != 1 {
				t.Errorf("with --yes: err = %v, sent = %v, want one change", err, sent)
			}
		})
	}
}

func TestChanges_DryRunSendsNothing(t *testing.T) {
	others := []string{
		"domains lock example.com",
		"domains unlock example.com",
		"domains enable-autorenew example.com",
		"domains disable-autorenew example.com",
	}
	for _, line := range append(others, changes...) {
		t.Run(line, func(t *testing.T) {
			sent, err := run(t, append(strings.Fields(line), "--dry-run", "--yes")...)
			var held *client.DryRunRequest
			if !errors.As(err, &held) {
				t.Fatalf("err = %v, want the held request", err)
			}
			if len(sent) != 0 {
				t.Errorf("sent %v", sent)
			}
		})
	}
}

// The list above must not fall behind the commands.
func TestChanges_ListIsComplete(t *testing.T) {
	covered := map[string]bool{}
	for _, line := range changes {
		f := strings.Fields(line)
		covered[f[0]+" "+f[1]] = true
	}
	verbs := map[string]bool{"create": true, "update": true, "delete": true, "cancel": true, "renew": true}
	for _, group := range NewRootCmd("test", "", "").Commands() {
		for _, c := range group.Commands() {
			if name := group.Name() + " " + c.Name(); verbs[c.Name()] && !covered[name] {
				t.Errorf("%q changes something and is not in the list", name)
			}
		}
	}
}

func TestDryRunOutput(t *testing.T) {
	var out strings.Builder
	held := &client.DryRunRequest{Method: "DELETE", Path: "/core/v1/domains/example.com"}
	if err := printDryRun(&out, held); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Success bool `json:"success"`
		DryRun  bool `json:"dry_run"`
		Request struct{ Method, Path string }
	}
	if err := json.Unmarshal([]byte(out.String()), &got); err != nil {
		t.Fatal(err)
	}
	if !got.Success || !got.DryRun || got.Request.Method != "DELETE" || got.Request.Path != held.Path {
		t.Errorf("output = %s", out.String())
	}
}
