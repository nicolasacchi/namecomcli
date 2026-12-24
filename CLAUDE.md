# CLAUDE.md — namectl

## Project

`namectl` is a Go CLI for the name.com domain registrar CORE v1 API. Module: `github.com/nicolasacchi/namecomcli`. Binary: `namectl`.

## Build & Test

```bash
make build          # go build with ldflags
make test           # go test ./...
make lint           # golangci-lint
make vet            # go vet
```

## Architecture

- `cmd/namectl/` — `main`: prints errors, sets the exit code
- `cmd/` — cobra commands, one file per command group
- `internal/client/` — CORE v1 HTTP client, types, pagination, errors
- `internal/config/` — viper config, XDG paths
- `internal/output/` — json/table/yaml formatters, agent envelope
- `internal/agent/` — agent mode detection
- `internal/confirm/` — y/N confirmation prompts

## Key Patterns

- No globals except cobra root — `App` struct holds dependencies
- All API calls use `context.Context`
- Errors wrap with `fmt.Errorf("context: %w", err)`
- `slog` for structured logging
- Agent mode auto-detects via env vars (CLAUDECODE, CURSOR, etc.)
- Changes go through `App.confirm`: only `--yes` or an interactive "y" approves them, agent mode never does
- List commands go through `listPages`: it handles `--all` and says when a page is not the whole list
- An update sends only the fields the user gave; `set-contacts` reads the contacts first, because the API replaces them whole
- `--dry-run` is enforced in `internal/client` (`do`), not per command; a new read-only POST goes in `readOnlyPosts`

## API

- Base: `https://api.name.com/core/v1/`
- Sandbox: `https://api.dev.name.com/core/v1/`
- Auth: HTTP Basic (username:token)
- Colons in paths (e.g., `/domains:checkAvailability`) must NOT be URL-encoded
