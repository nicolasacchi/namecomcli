package client

import (
	"errors"
	"fmt"
	"testing"
)

func TestAPIError_Error(t *testing.T) {
	tests := []struct {
		name string
		err  APIError
		want string
	}{
		{
			"basic",
			APIError{StatusCode: 401, Message: "Unauthorized"},
			"api error (HTTP 401): Unauthorized",
		},
		{
			"with details",
			APIError{StatusCode: 400, Message: "Bad Request", Details: "missing field"},
			"api error (HTTP 400): Bad Request — missing field",
		},
		{
			"server error",
			APIError{StatusCode: 500, Message: "Internal Server Error"},
			"api error (HTTP 500): Internal Server Error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.err.Error()
			if got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAPIError_Hint(t *testing.T) {
	tests := []struct {
		name string
		err  APIError
		want string
	}{
		{"401", APIError{StatusCode: 401}, "check credentials with: namectl auth test"},
		{"403 2FA", APIError{StatusCode: 403, Message: "Two-Step Verification required"}, "disable 2FA for API access or enable API access with 2FA in account settings"},
		{"403 generic", APIError{StatusCode: 403, Message: "Permission Denied"}, "permission denied — verify your API token has the required permissions"},
		{"404", APIError{StatusCode: 404}, "resource not found — if using sandbox, the domain must be registered there first"},
		{"429", APIError{StatusCode: 429}, "rate limited — namectl will retry automatically"},
		{"500", APIError{StatusCode: 500}, "server error — try again in a moment"},
		{"502", APIError{StatusCode: 502}, "server error — try again in a moment"},
		{"400 no hint", APIError{StatusCode: 400}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.err.Hint()
			if got != tt.want {
				t.Errorf("Hint() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAPIError_ExitCode(t *testing.T) {
	tests := []struct {
		status   int
		wantCode int
	}{
		{401, 3},
		{403, 3},
		{400, 1},
		{404, 1},
		{422, 1},
		{429, 1},
		{500, 2},
		{502, 2},
		{503, 2},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("HTTP_%d", tt.status), func(t *testing.T) {
			err := &APIError{StatusCode: tt.status}
			if got := err.ExitCode(); got != tt.wantCode {
				t.Errorf("ExitCode() = %d, want %d", got, tt.wantCode)
			}
		})
	}
}

func TestIsNotFound(t *testing.T) {
	if !IsNotFound(&APIError{StatusCode: 404}) {
		t.Error("IsNotFound(404) = false, want true")
	}
	if IsNotFound(&APIError{StatusCode: 400}) {
		t.Error("IsNotFound(400) = true, want false")
	}
	if IsNotFound(errors.New("plain error")) {
		t.Error("IsNotFound(plain error) = true, want false")
	}
}

func TestIsRateLimited(t *testing.T) {
	if !IsRateLimited(&APIError{StatusCode: 429}) {
		t.Error("IsRateLimited(429) = false, want true")
	}
	if IsRateLimited(&APIError{StatusCode: 400}) {
		t.Error("IsRateLimited(400) = true, want false")
	}
}

func TestIsAuthError(t *testing.T) {
	if !IsAuthError(&APIError{StatusCode: 401}) {
		t.Error("IsAuthError(401) = false, want true")
	}
	if !IsAuthError(&APIError{StatusCode: 403}) {
		t.Error("IsAuthError(403) = false, want true")
	}
	if IsAuthError(&APIError{StatusCode: 404}) {
		t.Error("IsAuthError(404) = true, want false")
	}
}

func TestContainsAny(t *testing.T) {
	tests := []struct {
		s       string
		substrs []string
		want    bool
	}{
		{"Two-Step Verification", []string{"Two-Step"}, true},
		{"Two-Step Verification", []string{"2FA", "Two-Step"}, true},
		{"Permission Denied", []string{"Two-Step", "2FA"}, false},
		{"", []string{"x"}, false},
		{"abc", []string{""}, true},
	}

	for _, tt := range tests {
		got := containsAny(tt.s, tt.substrs...)
		if got != tt.want {
			t.Errorf("containsAny(%q, %v) = %v, want %v", tt.s, tt.substrs, got, tt.want)
		}
	}
}
