# namectl

A full-featured CLI for the [name.com](https://www.name.com) domain registrar API.

Built for both humans and AI coding agents — with table/JSON/YAML output, agent-mode auto-detection, and self-discoverable commands. Wraps the name.com [CORE v1 API](https://docs.name.com) with zero external API dependencies.

## Installation

With Go 1.27 or later (an older Go downloads the toolchain it needs):

```bash
go install github.com/nicolasacchi/namecomcli/cmd/namectl@latest
```

This puts `namectl` in `$(go env GOPATH)/bin`. There are no prebuilt binaries yet. To build from a clone, see [Building from Source](#building-from-source).

## Quick Start

```bash
# 1. Authenticate — prompts for username + API token
namectl auth login

# 2. Verify connectivity
namectl hello

# 3. List your domains
namectl domains list

# 4. Manage DNS
namectl dns list example.com
namectl dns create example.com --type A --host www --answer 1.2.3.4 --ttl 300
```

## Authentication

namectl uses HTTP Basic auth with your name.com username and API token (generate one at [name.com account settings](https://www.name.com/account/settings/api)).

### Interactive

```bash
namectl auth login          # prompts for username + token, validates, stores
namectl auth status         # show current auth info
namectl auth test           # test credentials against the API
namectl auth logout         # remove stored credentials
```

### Environment Variables (highest priority)

```bash
export NAMECOM_USERNAME=myuser
export NAMECOM_API_TOKEN=your-api-token
```

### Config File

Stored at `~/.config/namectl/config.yaml` (created by `auth login`):

```yaml
username: "myuser"
api_token: "your-api-token"
server: ""                    # empty = production
default_output: ""            # empty = table in a terminal, JSON when piped
```

### Sandbox

For testing against the name.com sandbox environment (`api.dev.name.com`):

```bash
namectl --sandbox domains list
# or
NAMECOM_SITE=sandbox namectl domains list
```

Note: sandbox requires a separate API token and typically a `-test` suffix on the username.

## Commands

### DNS Records

The most-used commands. Supports A, AAAA, ANAME, CNAME, MX, NS, SRV, TXT record types.

```bash
# List all records for a domain
namectl dns list example.com

# Filter by type
namectl dns list example.com --type A

# Get a specific record
namectl dns get example.com 12345

# Create records
namectl dns create example.com --type A --host www --answer 1.2.3.4 --ttl 300
namectl dns create example.com --type CNAME --host blog --answer blog.example.com --ttl 300
namectl dns create example.com --type MX --host @ --answer mail.example.com --ttl 300 --priority 10
namectl dns create example.com --type TXT --host @ --answer "v=spf1 include:_spf.google.com ~all" --ttl 300

# Update a record
namectl dns update example.com 12345 --answer 5.6.7.8

# Delete a record (asks for confirmation)
namectl dns delete example.com 12345
namectl dns delete example.com 12345 --yes    # skip confirmation
```

### Domains

```bash
# List all domains in your account
namectl domains list
namectl domains list --all            # auto-paginate through all pages

# Get full details for a domain
namectl domains get example.com

# Search for available domains by keyword
namectl domains search myproject
namectl domains search coffee --tlds com,net,org

# Check availability (up to 50 at once)
namectl domains check example.com example.net example.org

# Register a domain
namectl domains create example.com --years 1 --privacy --autorenew

# Renew
namectl domains renew example.com --years 1

# Lock / unlock (transfer protection)
namectl domains lock example.com
namectl domains unlock example.com

# Nameservers
namectl domains set-nameservers example.com --ns ns1.example.com --ns ns2.example.com

# Contacts: the given fields are set on all four contacts, the others keep their value
namectl domains set-contacts example.com --email ada@example.com

# Auto-renewal
namectl domains enable-autorenew example.com
namectl domains disable-autorenew example.com

# Get EPP auth code (for transferring out)
namectl domains get-auth-code example.com

# Whois privacy
namectl domains purchase-privacy example.com

# Delete (irreversible)
namectl domains delete example.com
```

### Transfers

```bash
namectl transfers list
namectl transfers get example.com
namectl transfers create example.com --auth-code ABC123 --privacy
namectl transfers cancel example.com
```

### Email Forwarding

```bash
namectl email-fwd list example.com
namectl email-fwd create example.com --from info --to me@gmail.com
namectl email-fwd update example.com info --to newemail@gmail.com
namectl email-fwd delete example.com info
```

### URL Forwarding

```bash
namectl url-fwd list example.com
namectl url-fwd create example.com --host www --forwards-to https://example.com --type redirect   # or 302, masked
namectl url-fwd update example.com www --forwards-to https://example.org   # only the given fields change
namectl url-fwd delete example.com www
```

### DNSSEC

```bash
namectl dnssec list example.com
namectl dnssec create example.com --key-tag 12345 --algorithm 13 --digest-type 2 --digest abc123
namectl dnssec delete example.com 67890
```

### Vanity Nameservers

```bash
namectl vanity-ns list example.com
namectl vanity-ns create example.com --hostname ns1.example.com --ip 1.2.3.4
namectl vanity-ns update example.com ns1.example.com --ip 5.6.7.8
namectl vanity-ns delete example.com ns1.example.com
```

### Webhooks

```bash
namectl webhooks list
namectl webhooks create --url https://example.com/hook --event domain.expiration,domain.transfer.status_change
namectl webhooks update 12345 --url https://example.com/new-hook   # only the given fields change
namectl webhooks delete 12345
```

### Other

```bash
namectl orders list                  # view order history
namectl orders get 12345             # order details
namectl refunds list                 # view refunds
namectl pricing list                 # TLD pricing table
namectl pricing get com              # pricing for a specific TLD
namectl account balance              # account credit balance
namectl contacts verify example.com  # trigger ICANN contact verification
```

## Output Formats

Every command supports `--output` / `-o`:

```bash
namectl domains list                 # table (default in terminal)
namectl domains list -o json         # JSON (default when piped)
namectl domains list -o yaml         # YAML
namectl domains list -o wide         # table with all columns
namectl domains list | jq .          # auto-switches to JSON when piped
```

The first of these that is set wins: `--output`, `NAMECTL_OUTPUT`, `default_output` in the config file. Agent mode ignores the last two and prints JSON. `auth login` of older versions saved `default_output: "json"`: remove that line to get tables in the terminal.

| Format | When to use |
|--------|-------------|
| `table` | Interactive use — clean, aligned columns |
| `json` | Scripting, piping to `jq`, programmatic access |
| `yaml` | Config-file-oriented workflows |
| `wide` | Like table but shows all fields (nameservers, create dates, etc.) |

### Long lists

A list command prints one page. If there are more results, a note on stderr says so (and the agent envelope has `"metadata": {"truncated": true}`). `--all` reads every page, for every list command. `dns list` with `--type` or `--host` always reads every page, unless you give `--page`.

## Agent Mode

namectl auto-detects when running inside an AI coding agent and switches to structured JSON optimized for machine consumption.

### How it works

Agent mode activates automatically when any of these env vars are set:

| Variable | Agent |
|----------|-------|
| `CLAUDECODE` / `CLAUDE_CODE` | Claude Code |
| `CURSOR` / `CURSOR_AGENT` | Cursor |
| `CODEX` / `OPENAI_CODEX` | OpenAI Codex |
| `AIDER` | Aider |
| `COPILOT_AGENT` / `GITHUB_COPILOT` | GitHub Copilot |
| `CONTINUE_AGENT` | Continue |
| `AMAZON_Q` | Amazon Q |
| `FORCE_AGENT_MODE` / `NAMECTL_AGENT_MODE` | Manual override |

Or force it: `namectl --agent domains list`

### Agent envelope

All agent-mode output is wrapped:

```json
{
  "success": true,
  "data": [{"domainName": "example.com", "expireDate": "2025-12-01", ...}],
  "hint": "Use 'namectl domains get example.com' for full details",
  "command": "namectl domains list"
}
```

On errors:

```json
{
  "success": false,
  "error": "api error (HTTP 401): Permission Denied"
}
```

### Changes need consent

Every command that asks for confirmation in a terminal needs `--yes` in agent mode. Without it nothing is sent, and namectl exits with code 6:

```json
{
  "success": false,
  "error": "not confirmed: Delete record 12345 from example.com?",
  "hint": "add --yes to approve it, or --dry-run to see the request without sending it"
}
```

`--dry-run` prints the method, path and body of a change and exits 0. Reads are still sent.

A request that creates something is not repeated after a server error, because the server may have applied it. Check before trying again.

## Global Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--output` | `-o` | Output format: `json`, `table`, `yaml`, `wide` |
| `--yes` | `-y` | Approve the change (required in agent mode) |
| `--sandbox` | | Use sandbox environment (`api.dev.name.com`) |
| `--site` | | Override API base URL |
| `--config` | | Config file path (default: `~/.config/namectl/config.yaml`) |
| `--verbose` | `-v` | Verbose logging |
| `--debug` | | Debug mode (shows HTTP request/response details) |
| `--dry-run` | | Print the request of a change without sending it |
| `--agent` | | Force agent mode |
| `--no-color` | | Disable colored output |
| `--all` | | Read all pages of a list |
| `--page` | | Page number for paginated results |
| `--per-page` | | Results per page, max 1000 (default: set by the API for each list; 1000 with `--all`) |

## Shell Completions

```bash
# Bash
source <(namectl completion bash)
# or persist:
namectl completion bash > /etc/bash_completion.d/namectl

# Zsh
source <(namectl completion zsh)
# or persist:
namectl completion zsh > "${fpath[1]}/_namectl"

# Fish
namectl completion fish | source
# or persist:
namectl completion fish > ~/.config/fish/completions/namectl.fish

# PowerShell
namectl completion powershell | Out-String | Invoke-Expression
```

## Building from Source

```bash
git clone https://github.com/nicolasacchi/namecomcli.git
cd namecomcli
make build       # builds ./namectl
make install     # go install
make test        # run tests
make lint        # golangci-lint
```

## License

MIT
