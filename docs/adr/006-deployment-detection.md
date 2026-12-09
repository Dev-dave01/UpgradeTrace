# ADR 006: First deployments come from three signals

Date: 2026-12-09
Status: accepted

## Context

A contract's first WASM has no preceding `executable_update`
event, so the history timeline needs other sources for the
deployment row.

## Decision

Accept all three, in priority order, all recorded with
`is_deployment = 1`:

1. `CREATE_CONTRACT`/`CREATE_CONTRACT_V2` host functions in tx
   envelopes (computed ID = SHA-256 of the preimage).
2. The first sighting of a contract's instance entry (backfill or
   live), with the entry's executable.
3. Nothing — if a backfill starts post-deployment, the timeline
   simply begins at the first observed upgrade, and the gap is
   visible (it starts with a non-deployment row).

## Consequences

- The deployment signal is never fabricated; a gap is honest.
- Contract-from-contract deployments (ID = preimage hash of the
   (contract, salt)) are covered by the same hash rule.
- Deployment rows participate in adoption history, so a hash's
   first adopter is its first deployer.
