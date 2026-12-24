package agent

import (
	"os"
	"testing"
)

// The tests may run inside an agent.
func TestMain(m *testing.M) {
	for _, e := range agentEnvVars {
		_ = os.Unsetenv(e.Env)
	}
	os.Exit(m.Run())
}

func TestDetect(t *testing.T) {
	tests := []struct {
		name     string
		env      string
		value    string
		wantName string
	}{
		{"CLAUDECODE=1", "CLAUDECODE", "1", "claude-code"},
		{"CLAUDE_CODE=1", "CLAUDE_CODE", "1", "claude-code"},
		{"CURSOR=1", "CURSOR", "1", "cursor"},
		{"CURSOR_AGENT=true", "CURSOR_AGENT", "true", "cursor"},
		{"CODEX=TRUE", "CODEX", "TRUE", "codex"},
		{"OPENAI_CODEX=1", "OPENAI_CODEX", "1", "codex"},
		{"AIDER=1", "AIDER", "1", "aider"},
		{"GITHUB_COPILOT=1", "GITHUB_COPILOT", "1", "github-copilot"},
		{"COPILOT_AGENT=1", "COPILOT_AGENT", "1", "github-copilot"},
		{"CONTINUE_AGENT=1", "CONTINUE_AGENT", "1", "continue"},
		{"AMAZON_Q=1", "AMAZON_Q", "1", "amazon-q"},
		{"FORCE_AGENT_MODE=1", "FORCE_AGENT_MODE", "1", "agent"},
		{"NAMECTL_AGENT_MODE=true", "NAMECTL_AGENT_MODE", "true", "agent"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(tt.env, tt.value)
			got := Detect()
			if got != tt.wantName {
				t.Errorf("Detect() = %q, want %q", got, tt.wantName)
			}
		})
	}
}

func TestDetect_NotTriggered(t *testing.T) {
	tests := []struct {
		name  string
		env   string
		value string
	}{
		{"empty value", "CLAUDE_CODE", ""},
		{"zero", "CLAUDE_CODE", "0"},
		{"false", "CURSOR", "false"},
		{"random", "CODEX", "yes"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(tt.env, tt.value)
			got := Detect()
			if got != "" {
				t.Errorf("Detect() = %q, want empty string", got)
			}
		})
	}
}

func TestDetect_NoEnvVars(t *testing.T) {
	got := Detect()
	if got != "" {
		t.Errorf("Detect() with no env vars = %q, want empty string", got)
	}
}

func TestIsAgentMode(t *testing.T) {
	if IsAgentMode() {
		t.Error("IsAgentMode() = true with no env vars, want false")
	}

	t.Setenv("CLAUDE_CODE", "1")
	if !IsAgentMode() {
		t.Error("IsAgentMode() = false with CLAUDE_CODE=1, want true")
	}
}
