# ADR 010: One binary, two modes

Date: 2026-12-09
Status: accepted

## Context

UpgradeTrace needs a long-running process (ingest + API +
webhooks) and one-shot tools (history lookup, backfill, doctor).

## Decision

One binary. `upgradetrace serve` runs everything; the other
subcommands open the same store, do their work, and exit. All
commands share wiring through `internal/app` / `openAll`.

## Consequences

- No separate daemon/CLI split to package or version.
- One-shot commands must not run the ingest loop — they only
  read, except `ingest` and `backfill` which advance cursors.
- SQLite single-writer: a one-shot `backfill` while `serve` runs
  is safe (idempotent apply, separate cursors) but serializes
  writes via the busy timeout.
