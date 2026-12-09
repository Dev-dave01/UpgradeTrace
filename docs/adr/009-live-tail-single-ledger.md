# ADR 009: Live tail fetches one ledger at a time

Date: 2026-12-09
Status: accepted

## Context

`getLedgers` returns up to 200 ledgers per call; fetching windows
looks 200x more efficient than one-by-one.

## Decision

Fetch one ledger per request in the live tail.

## Consequences

- Per-ledger ordering is strict: apply, then advance the cursor —
  a crash never skips or double-applies.
- Backpressure is natural: the loop can't outrun the store.
- Batched windowing is a pure optimization later (same extractor,
  same apply path per ledger); measured RPC latency (~0.3s/ledger
  against testnet public RPC) keeps up with a 4-5s close interval.
- The diff worker and webhook dispatch run per ingested ledger, so
  notification latency is bounded by the close interval plus one
  fetch.
