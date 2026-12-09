# ADR 011: An in-memory store implementation

Date: 2026-12-09
Status: accepted

## Context

Tests (and some CLI lookups) need a store without touching a
database file; `:memory:` SQLite covers tests, but the interface
needs a second implementation to prove it isn't SQLite-shaped.

## Decision

`internal/store/mem` implements the full `store.Store` contract on
plain maps, mirroring SQLite's apply semantics (deployments before
events, idempotent by the same key).

## Consequences

- Interface-drift shows up at compile time in a second place.
- Future hosted/lightweight modes have a template.
- The mem store is a testing aid, not a product: data is lost on
  exit, and adoption queries are O(events) scans.
