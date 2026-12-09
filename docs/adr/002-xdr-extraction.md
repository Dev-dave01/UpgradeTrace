# ADR 002: Extract from LedgerCloseMeta, decode defensively

Date: 2026-12-09
Status: accepted

## Context

Upgrade history can be derived from events, from entry changes, or
from both. Protocol versions moved contract events twice (V3:
SorobanTransactionMeta; V4: per-operation events), and the
executable topic encoding is a host-internal contract-type enum.

## Decision

- Treat `LedgerCloseMeta` (via RPC `getLedger` or a data lake) as
  the single primary source; `getEvents` is a cross-check only
  because of its bounded retention.
- Decode `executable_update` topics defensively: the topics are
  contract-type enums — `vec [Symbol("Wasm"), bytes]`,
  `[Symbol("StellarAsset")]`, or
  `[Symbol("ExternalRef"), map{owner, tag}]` (verified against
  live testnet events). Known shapes map to wasm hashes, the asset
  variant, or the external ref's owner/tag; anything else becomes
  `ExecutableUnknown`, still recorded as an event. A partial read
  of a real ledger beats a failed ledger.
- Support both tx-meta V3 and V4 event placements; ignore V0/V1/V2
  tx-meta shapes (they predate Soroban).

## Consequences

- New executable variants surface as `unknown` rows (and later,
  `doctor` mismatches) instead of breaking ingestion.
- The `testutil` builders encode the *host's* actual encodings
  (verified against rs-soroban-env), so fixtures can't drift from
  the wire format unnoticed.
