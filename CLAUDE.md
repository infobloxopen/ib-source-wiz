# ibcq-source-wiz — Claude Code Instructions

## Critical Rules

### Wiz API Safety (NON-NEGOTIABLE)
**ALL Wiz API interactions MUST be READ-ONLY. No mutations allowed.**

- **NEVER** use GraphQL `mutation` operations against Wiz (no `createReport`, `updateReport`, `deleteReport`, etc.)
- **NEVER** write code that creates, updates, or deletes any Wiz resource
- **NEVER** call any Wiz API endpoint that modifies state (POST/PUT/DELETE to non-GraphQL endpoints)
- All GraphQL operations MUST be `query` only
- Agent verification / testing MUST NOT mutate Wiz state
- If a feature requires mutations, it must be explicitly discussed and approved first
- Code review: any PR introducing a `mutation` keyword in GraphQL strings must be rejected

### Token Safety (NON-NEGOTIABLE)
- **NEVER** store tokens, secrets, client IDs, or client secrets in this repository
- **NEVER** commit `.env` files, `auth.json`, or any credential files
- Pre-commit hooks enforce token detection — do not bypass them
- For local development, read credentials from `~/.wiz/auth.json` (outside the repo)
- For CI/CD, use environment variables or GitHub secrets only

### Commit Messages
**NEVER add any AI/LLM attribution to commit messages.** No `Co-Authored-By: Claude`, no `Generated with Claude Code`, nothing referencing any AI tool. Commit messages should only describe the change.

### Build
```bash
go build ./...
go test ./...
make build        # build binary
make docker-build # build Docker image locally
make test         # run tests
```

## Project Overview
CloudQuery source plugin for Wiz. Syncs Wiz inventory, vulnerability findings, and vulnerability definitions into CloudQuery destinations (PostgreSQL, etc.).

## Architecture
- `main.go` — entrypoint, serves the plugin via CloudQuery SDK
- `plugin/` — plugin registration and table list
- `client/` — Wiz API client, auth, spec parsing
- `resources/` — table definitions and resolvers (one file per table)
- `internal/wiz/` — GraphQL query builders and response types (READ-ONLY queries only)

## Key Dependencies
- `github.com/cloudquery/plugin-sdk/v4` — CloudQuery plugin SDK
- `github.com/hasura/go-graphql-client` — GraphQL client
- `github.com/rs/zerolog` — structured logging
