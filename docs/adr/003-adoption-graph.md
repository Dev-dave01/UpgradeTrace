# ADR 003: Adoption as a query, not a table

Date: 2026-12-09
Status: accepted

## Context

"Who runs this WASM" needs both a current answer and a historical
one (`as_of_ledger`). Maintaining a materialized adoption table
would double the write path and create reconciliation states.

## Decision

Derive adoption from the append-only `upgrade_events` table:

- Current adopters: `contracts.current_wasm_hash` (kept aligned by
  the ingester, authoritative via instance entries).
- Historical: a contract runs hash H at ledger T iff its latest
  executable move at or before T landed on H.

## Consequences

- The write path stays append-only; no table maintenance.
- Historical queries use correlated subqueries — acceptable on
  SQLite at current scale, indexed for Postgres later.
- A move away-and-back within the window is handled by "latest
  move" semantics, which matches reality.
