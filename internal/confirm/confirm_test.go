package confirm

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestRequire(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		yes         bool
		interactive bool
		approved    bool
	}{
		{"--yes", "", true, true, true},
		{"--yes without a terminal", "", true, false, true},
		{"y", "y\n", false, true, true},
		{"YES", "YES\n", false, true, true},
		{"y with spaces", "  y  \n", false, true, true},
		{"n", "n\n", false, true, false},
		{"empty", "\n", false, true, false},
		{"maybe", "maybe\n", false, true, false},
		{"EOF", "", false, true, false},
		{"not interactive ignores stdin", "y\n", false, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := &bytes.Buffer{}
			err := requireWith("Delete this?", tt.yes, tt.interactive, strings.NewReader(tt.input), out)
			if tt.approved != (err == nil) {
				t.Fatalf("err = %v, want approved = %v", err, tt.approved)
			}
			var refused *RefusedError
			if err != nil && !errors.As(err, &refused) {
				t.Errorf("err = %T, want *RefusedError", err)
			}
			prompted := strings.Contains(out.String(), "Delete this? [y/N]")
			if want := tt.interactive && !tt.yes; prompted != want {
				t.Errorf("prompted = %v, want %v", prompted, want)
			}
		})
	}
}
