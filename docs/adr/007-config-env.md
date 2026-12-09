# ADR 007: Environment-only configuration

Date: 2026-12-09
Status: accepted

## Context

UpgradeTrace runs as a binary, under docker compose, and as a CLI
in CI. It must not require a config file to start.

## Decision

All configuration comes from environment variables with safe
defaults (`internal/config`). A `.env` file is read *if present*
and never overrides the real environment, so compose secrets win.

## Consequences

- `docker compose` users set values in the compose file; binary
  users get testnet defaults that work out of the box.
- No config schema, no reload, no file parsing surface to audit.
- `WATCH_CONTRACTS=` (empty) means network-wide — the expensive
  default is explicit, never accidental.
