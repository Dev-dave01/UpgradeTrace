# ADR 001: SQLite as the first store

Date: 2026-12-09
Status: accepted

## Context

UpgradeTrace needs an append-only upgrade history, a wasm-blob
inventory, and derived adoption queries. Self-hosters are
individuals and small teams; an operator willing to run a Postgres
cluster is the exception, not the rule, at v0.1.

## Decision

Ship SQLite (pure-Go driver, WAL mode, single writer) as the
default and only store for M1–M5. All access goes through the
`store.Store` interface so a Postgres implementation (M6) is
additive, not a migration.

## Consequences

- Single-writer serialization is fine: the ingest loop is
  single-threaded by design.
- Adoption-graph queries (correlated NOT EXISTS subqueries) are
  fine at 10^6 rows; Postgres will be needed before 10^7.
- WASM hashes are stored as hex TEXT, not BLOBs, for debuggability;
  the cost (2x) is irrelevant at 64 bytes/row.
- `:memory:` databases give tests a full store with zero setup.
