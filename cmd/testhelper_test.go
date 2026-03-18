package cmd

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// executeWithMock runs a namectl command against a mock HTTP server.
// It sets env vars for credentials and uses --site to point at the mock.
// Returns any error from command execution.
func executeWithMock(t *testing.T, handler http.HandlerFunc, args ...string) error {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	t.Setenv("NAMECOM_USERNAME", "testuser")
	t.Setenv("NAMECOM_API_TOKEN", "testtoken")

	root := NewRootCmd("test", "abc123", "2024-01-01")

	fullArgs := append([]string{"--site", srv.URL, "--output", "json", "--yes"}, args...)
	root.SetArgs(fullArgs)
	return root.Execute()
}

// jsonHandler is a helper to create a handler that returns JSON for a specific path.
func jsonHandler(t *testing.T, wantMethod, wantPath string, response interface{}) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != wantMethod {
			t.Errorf("method = %s, want %s", r.Method, wantMethod)
		}
		if r.URL.Path != wantPath {
			t.Errorf("path = %s, want %s", r.URL.Path, wantPath)
		}
		if response != nil {
			json.NewEncoder(w).Encode(response)
		} else {
			w.WriteHeader(http.StatusNoContent)
		}
	}
}
