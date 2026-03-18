package confirm

import (
	"bytes"
	"strings"
	"testing"
)

func TestAskWith(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		autoYes bool
		want    bool
	}{
		{"auto yes", "", true, true},
		{"y", "y\n", false, true},
		{"yes", "yes\n", false, true},
		{"YES", "YES\n", false, true},
		{"Yes", "Yes\n", false, true},
		{"y with spaces", "  y  \n", false, true},
		{"n", "n\n", false, false},
		{"no", "no\n", false, false},
		{"empty", "\n", false, false},
		{"maybe", "maybe\n", false, false},
		{"EOF", "", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := strings.NewReader(tt.input)
			out := &bytes.Buffer{}
			got := AskWith("Continue?", tt.autoYes, in, out)
			if got != tt.want {
				t.Errorf("AskWith() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAskWith_WritesPrompt(t *testing.T) {
	in := strings.NewReader("n\n")
	out := &bytes.Buffer{}
	AskWith("Delete this?", false, in, out)
	if !strings.Contains(out.String(), "Delete this?") {
		t.Errorf("prompt not written, got %q", out.String())
	}
	if !strings.Contains(out.String(), "[y/N]") {
		t.Errorf("y/N indicator not written, got %q", out.String())
	}
}

func TestAskWith_AutoYes_NoPrompt(t *testing.T) {
	in := strings.NewReader("")
	out := &bytes.Buffer{}
	AskWith("Continue?", true, in, out)
	if out.Len() != 0 {
		t.Errorf("auto-yes should not write prompt, got %q", out.String())
	}
}
