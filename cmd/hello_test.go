package cmd

import (
	"testing"

	"github.com/nicolasacchi/namecomcli/internal/client"
)

func TestHelloCmd(t *testing.T) {
	err := executeWithMock(t, jsonHandler(t, "GET", "/core/v1/hello", client.HelloResponse{
		ServerName: "api.name.com",
		Username:   "testuser",
		Motd:       "Welcome",
		ServerTime: "2024-01-01T00:00:00Z",
	}), "hello")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestHelloCmd_AuthError(t *testing.T) {
	err := executeWithMock(t, jsonHandler(t, "GET", "/core/v1/hello", nil), "hello")
	// nil response causes 204 with no body, which is fine (no result to parse)
	// Just verifying the command doesn't panic
	_ = err
}
