# ADR 005: Parse the spec at ingest, not at diff time

Date: 2026-12-09
Status: accepted

## Context

Interface diffs need both WASM versions' exported functions. Two
options: store the raw wasm blobs and parse lazily, or parse the
`contractspecv0` section when the ContractCode entry is first seen.

## Decision

Parse at ingest. `wasm_blobs.exported_fns` holds the decoded
function list; raw wasm bytes are *not* stored (blobs are often
100KB+; the spec section is what we need). The diff worker compares
stored function lists only.

## Consequences

- Storage stays proportional to contracts, not code size.
- Diffs never touch network or blobs.
- A stripped spec is recorded once (`has_contractspec = 0`,
  reason in `spec_parse_note`) and diffs degrade to "unavailable"
  with an explanation, never a guess.
- Re-parsing with a smarter decoder later requires a re-ingest of
  the affected blobs (acceptable; they're flagged).
