package agent

import "os"

// agentEnvVars maps environment variables to known AI coding agents.
var agentEnvVars = []struct {
	Env  string
	Name string
}{
	{"CLAUDECODE", "claude-code"},
	{"CLAUDE_CODE", "claude-code"},
	{"CURSOR_AGENT", "cursor"},
	{"CURSOR", "cursor"},
	{"CODEX", "codex"},
	{"OPENAI_CODEX", "codex"},
	{"AIDER", "aider"},
	{"GITHUB_COPILOT", "github-copilot"},
	{"COPILOT_AGENT", "github-copilot"},
	{"CONTINUE_AGENT", "continue"},
	{"AMAZON_Q", "amazon-q"},
	{"FORCE_AGENT_MODE", "agent"},
	{"NAMECTL_AGENT_MODE", "agent"},
}

// Detect checks whether the CLI is running inside an AI coding agent.
// Returns the agent name if detected, or empty string if not.
func Detect() string {
	for _, a := range agentEnvVars {
		v := os.Getenv(a.Env)
		if v == "1" || v == "true" || v == "TRUE" {
			return a.Name
		}
	}
	return ""
}

// IsAgentMode returns true if an AI coding agent is detected.
func IsAgentMode() bool {
	return Detect() != ""
}
