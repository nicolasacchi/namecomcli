# namectl — AI Agent Reference

namectl is a CLI for the name.com domain registrar API. When it detects an AI agent environment, it outputs structured JSON with an envelope containing `success`, `data`, `error`, `hint`, and `command` fields.

## Agent Mode

Automatically enabled when these env vars are set: `CLAUDECODE`, `CLAUDE_CODE`, `CURSOR`, `CODEX`, `AIDER`, `COPILOT_AGENT`, `CONTINUE_AGENT`, `FORCE_AGENT_MODE`, `NAMECTL_AGENT_MODE`. Or force with `--agent` flag.

In agent mode:
- All output is JSON with envelope
- Changes are never approved for you: pass `--yes` after the user has agreed. Without it nothing is sent and the exit code is 6
- `--dry-run` prints the request of a change without sending it
- Hints in responses guide next actions
- Colors are disabled
- Errors use the envelope too, on stdout, and the exit code is not 0
- A list prints one page. `"metadata": {"truncated": true}` means there is more: repeat with `--all`

## Authentication

```bash
# Set credentials via env vars (preferred for agents)
export NAMECOM_USERNAME=myuser
export NAMECOM_API_TOKEN=xxxx

# Or interactive login (stores in ~/.config/namectl/config.yaml)
namectl auth login

# Test auth
namectl auth test

# Use sandbox
namectl --sandbox <command>
```

## Commands

### DNS Records

```bash
# List all records
namectl dns list <domain>

# List filtered by type
namectl dns list <domain> --type A

# Get specific record
namectl dns get <domain> <id>

# Create record
namectl dns create <domain> --type A --host www --answer 1.2.3.4 --ttl 300
namectl dns create <domain> --type CNAME --host blog --answer blog.example.com --ttl 300
namectl dns create <domain> --type TXT --host @ --answer "v=spf1 ..." --ttl 300
namectl dns create <domain> --type MX --host @ --answer mail.example.com --ttl 300 --priority 10

# Update record
namectl dns update <domain> <id> --answer 5.6.7.8

# Delete record
namectl dns delete <domain> <id>
```

Record types: A, AAAA, ANAME, CNAME, MX, NS, SRV, TXT

### Domains

```bash
# List all domains
namectl domains list --all

# Get domain details
namectl domains get <domain>

# Search for available domains
namectl domains search <keyword>
namectl domains search <keyword> --tlds com,net,org

# Check availability (max 50)
namectl domains check <domain1> [domain2...]

# Register domain
namectl domains create <domain> --years 1 [--privacy] [--autorenew]

# Renew domain
namectl domains renew <domain> --years 1

# Lock/unlock
namectl domains lock <domain>
namectl domains unlock <domain>

# Set nameservers
namectl domains set-nameservers <domain> --ns ns1.example.com --ns ns2.example.com

# Change contacts (all four; fields that are not given keep their value)
namectl domains set-contacts <domain> --email ada@example.com

# Enable/disable auto-renewal
namectl domains enable-autorenew <domain>
namectl domains disable-autorenew <domain>

# Get EPP auth code (for transfers out)
namectl domains get-auth-code <domain>

# Purchase whois privacy
namectl domains purchase-privacy <domain>

# Delete domain
namectl domains delete <domain>
```

### Transfers

```bash
namectl transfers list
namectl transfers get <domain>
namectl transfers create <domain> --auth-code ABC123 [--privacy]
namectl transfers cancel <domain>
```

### Email Forwarding

```bash
namectl email-fwd list <domain>
namectl email-fwd get <domain> <email-box>
namectl email-fwd create <domain> --from info --to user@gmail.com
namectl email-fwd update <domain> <email-box> --to newemail@gmail.com
namectl email-fwd delete <domain> <email-box>
```

### URL Forwarding

```bash
namectl url-fwd list <domain>
namectl url-fwd get <domain> <host>
namectl url-fwd create <domain> --host www --forwards-to https://example.com --type redirect
namectl url-fwd update <domain> <host> --forwards-to https://new.example.com
namectl url-fwd delete <domain> <host>
```

### DNSSEC

```bash
namectl dnssec list <domain>
namectl dnssec get <domain> <id>
namectl dnssec create <domain> --key-tag 12345 --algorithm 13 --digest-type 2 --digest abc123
namectl dnssec delete <domain> <id>
```

### Vanity Nameservers

```bash
namectl vanity-ns list <domain>
namectl vanity-ns get <domain> <hostname>
namectl vanity-ns create <domain> --hostname ns1.example.com --ip 1.2.3.4
namectl vanity-ns update <domain> <hostname> --ip 5.6.7.8
namectl vanity-ns delete <domain> <hostname>
```

### Webhooks

```bash
namectl webhooks list
namectl webhooks get <id>
namectl webhooks create --url https://example.com/webhook --event domain.expiration,domain.transfer.status_change
namectl webhooks update <id> --url https://new.example.com/webhook
namectl webhooks delete <id>
```

### Orders & Refunds

```bash
namectl orders list
namectl orders get <id>
namectl refunds list
namectl refunds get <id>
```

### Pricing

```bash
namectl pricing list
namectl pricing get <tld>
```

### Account

```bash
namectl account balance
```

### Contacts

```bash
namectl contacts verify <domain>
```

### Utility

```bash
namectl hello          # Test connectivity
namectl version        # Print version
namectl auth test      # Test authentication
namectl auth status    # Show auth status
```

## Common Workflows

### Register domain and set up DNS

```bash
namectl domains create example.com --years 1 --privacy
namectl dns create example.com --type A --host @ --answer 1.2.3.4 --ttl 300
namectl dns create example.com --type A --host www --answer 1.2.3.4 --ttl 300
namectl dns create example.com --type MX --host @ --answer mail.example.com --ttl 300 --priority 10
```

### Bulk DNS setup

```bash
namectl dns create example.com --type A --host @ --answer 76.76.21.21 --ttl 300
namectl dns create example.com --type CNAME --host www --answer cname.vercel-dns.com --ttl 300
namectl dns create example.com --type TXT --host @ --answer "v=spf1 include:_spf.google.com ~all" --ttl 300
```

### Transfer domain in

```bash
namectl transfers create example.com --auth-code ABC123DEF
namectl transfers list
```

## Error Handling

Agent mode errors include actionable hints:

```json
{
  "success": false,
  "error": "api error (HTTP 401): Permission Denied",
  "hint": "Check credentials with: namectl auth test",
  "command": "namectl domains list"
}
```

Common error → hint mappings:
- 401 → "Check credentials with: namectl auth test"
- 404 on sandbox → "Domain must be registered in sandbox first"
- 429 → "Rate limited, the CLI will auto-retry"

## Environment Variables

| Variable | Description |
|----------|-------------|
| `NAMECOM_USERNAME` | API username (highest priority) |
| `NAMECOM_API_TOKEN` | API token (highest priority) |
| `NAMECOM_SITE` | API server URL or "sandbox" |
| `NAMECTL_OUTPUT` | Default output format |
| `NAMECTL_AGENT_MODE` | Force agent mode |
