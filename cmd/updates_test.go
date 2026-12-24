package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// sentBody runs a change and returns the body that reached the API.
func sentBody(t *testing.T, line, current string) (string, error) {
	t.Helper()
	var sent string
	_, _, err := capture(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			b, _ := io.ReadAll(r.Body)
			sent = strings.TrimSpace(string(b))
		}
		_, _ = w.Write([]byte(current))
	}, append(strings.Fields(line), "--yes")...)
	return sent, err
}

func TestUpdates_SendOnlyWhatWasGiven(t *testing.T) {
	tests := []struct{ line, want string }{
		{"url-fwd update example.com www --title New", `{"title":"New"}`},
		{"url-fwd update example.com www --title=", `{"title":""}`},
		{"url-fwd update example.com www --forwards-to https://example.org", `{"forwardsTo":"https://example.org"}`},
		{"webhooks update 5 --url https://example.org", `{"url":"https://example.org"}`},
		{"webhooks update 5 --event domain.expiration", `{"event_types":["domain.expiration"]}`},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			got, err := sentBody(t, tt.line, `{}`)
			if err != nil || got != tt.want {
				t.Errorf("sent %s, err = %v, want %s", got, err, tt.want)
			}
		})
	}
}

func TestUpdates_RefuseNothingToChange(t *testing.T) {
	for _, line := range []string{
		"url-fwd update example.com www",
		"url-fwd update example.com www --forwards-to=",
		"webhooks update 5",
		"domains set-contacts example.com",
	} {
		t.Run(line, func(t *testing.T) {
			if sent, err := sentBody(t, line, domainBody); err == nil || sent != "" {
				t.Errorf("err = %v, sent = %q", err, sent)
			}
		})
	}
}

func TestSetContacts_KeepsTheOtherFields(t *testing.T) {
	sent, err := sentBody(t, "domains set-contacts example.com --email ada@example.com", domainBody)
	if err != nil {
		t.Fatal(err)
	}
	type contact map[string]any
	var before, after struct {
		Contacts map[string]contact `json:"contacts"`
	}
	if err := json.Unmarshal([]byte(domainBody), &before); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(sent), &after); err != nil {
		t.Fatalf("%v in %s", err, sent)
	}
	for role, old := range before.Contacts {
		got := after.Contacts[role]
		if got["email"] != "ada@example.com" {
			t.Errorf("%s email = %v", role, got["email"])
		}
		for field, value := range old {
			if field != "email" && got[field] != value {
				t.Errorf("%s %s = %v, want %v", role, field, got[field], value)
			}
		}
	}
}

func TestSetContacts_RefusesIncompleteContacts(t *testing.T) {
	sent, err := sentBody(t, "domains set-contacts example.com --first-name Ada", `{}`)
	if err == nil || sent != "" || !strings.Contains(err.Error(), "--last-name") {
		t.Errorf("err = %v, sent = %q", err, sent)
	}
}

// The API takes phone numbers as + and digits only (E.164).
func TestSetContacts_DocumentedPhoneIsValid(t *testing.T) {
	cmd := newDomainsSetContactsCmd(&App{})
	valid := regexp.MustCompile(`\+[1-9]\d{7,14}\b`)
	for name, text := range map[string]string{"example": cmd.Example, "--phone": cmd.Flags().Lookup("phone").Usage} {
		if !valid.MatchString(text) {
			t.Errorf("%s has no valid phone number: %s", name, text)
		}
	}
}
