# elocode CLI

Ask a person: push a focused code block to EloCode straight from your terminal.
To mask code for an AI, use `elocode-mask` instead (see the [main README](../README.md)).
The selected lines are **anonymized** (secrets redacted, identifiers masked)
before submission, then routed to expert reviewers by language and Elo.

## Build

```bash
cd cli
go build -o elocode .
```

This produces an `elocode` binary (cross-platform Go, no runtime deps).

## Usage

```bash
# Authenticate (token stored in ~/.elocode/config.json)
elocode login --email you@example.com          # prompts for password
# or, for scripts:
ELOCODE_PASSWORD=… elocode login -e you@example.com -p "$ELOCODE_PASSWORD"

# Preview the anonymized version without submitting
elocode push payments.go --lines 5-11 --dry-run

# Names that may be yours but stay readable are listed, and you are asked before
# they are shared (--yes skips the question). Hide or keep names:
elocode push payments.go --hide acme,chargeCustomer --keep github.com/acme/tool

# Push a code block as a challenge (difficulty is assessed automatically)
elocode push payments.go \
  --lines 5-11 \
  --title "DB charge connection leak" \
  --bounty 120 \
  --tags billing,sql,leak

# Push a whole file and wait for a solution. With --apply, the solution you accept
# in the web app is written to the file; the original is kept as payments.go.bak.
elocode fix payments.go --bounty 100 --apply

# Browse open challenges
elocode list --lang go

# Who am I / sign out
elocode whoami
elocode logout
```

## Configuration

`elocode` reads `~/.elocode/config.json` and these environment overrides:

| Variable           | Default                      | Purpose                          |
| ------------------ | ---------------------------- | -------------------------------- |
| `ELOCODE_API`      | `http://localhost:8080/api`  | Backend API base URL             |
| `ELOCODE_WEB`      | `http://localhost:5173`      | Web app base (for printed links) |
| `ELOCODE_PASSWORD` | —                            | Password for non-interactive login |

Registration is web-only — create an account in the dashboard, then `elocode login`.
