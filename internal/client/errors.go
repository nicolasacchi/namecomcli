package client

import (
	"errors"
	"fmt"
)

// APIError represents an error returned by the name.com API.
type APIError struct {
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
	Details    string `json:"details,omitempty"`
	URL        string `json:"url,omitempty"`

	// MaybeApplied is set when the server failed on a change that was not retried.
	MaybeApplied bool `json:"-"`
}

func (e *APIError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("api error (HTTP %d): %s — %s", e.StatusCode, e.Message, e.Details)
	}
	return fmt.Sprintf("api error (HTTP %d): %s", e.StatusCode, e.Message)
}

// Hint returns an agent-friendly suggestion for common errors.
func (e *APIError) Hint() string {
	switch {
	case e.StatusCode == 401:
		return "check credentials with: namectl auth test"
	case e.StatusCode == 403 && containsAny(e.Message, "Two-Step", "two-step", "2FA"):
		return "disable 2FA for API access or enable API access with 2FA in account settings"
	case e.StatusCode == 403:
		return "permission denied — verify your API token has the required permissions"
	case e.StatusCode == 404:
		return "resource not found — if using sandbox, the domain must be registered there first"
	case e.StatusCode == 429:
		return "rate limited — namectl will retry automatically"
	case e.MaybeApplied:
		return "server error — the change may have been applied: check before trying again"
	case e.StatusCode >= 500:
		return "server error — try again in a moment"
	default:
		return ""
	}
}

// ExitCode returns the appropriate CLI exit code for this error.
func (e *APIError) ExitCode() int {
	switch {
	case e.StatusCode == 401 || e.StatusCode == 403:
		return 3
	case e.StatusCode >= 400 && e.StatusCode < 500:
		return 1
	case e.StatusCode >= 500:
		return 2
	default:
		return 1
	}
}

// IsNotFound returns true if the error is a 404.
func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == 404
}

// IsRateLimited returns true if the error is a 429.
func IsRateLimited(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == 429
}

// IsAuthError returns true if the error is a 401 or 403.
func IsAuthError(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && (apiErr.StatusCode == 401 || apiErr.StatusCode == 403)
}

func containsAny(s string, substrs ...string) bool {
	for _, sub := range substrs {
		if len(s) >= len(sub) {
			for i := 0; i <= len(s)-len(sub); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
		}
	}
	return false
}
