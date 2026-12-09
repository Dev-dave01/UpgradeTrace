# ADR 012: A real-ledger fixture in the repo

Date: 2026-12-09
Status: accepted

## Context

Synthetic ledger metas (testutil) pin the wire formats we know, but
only real ledgers catch drift — the ExternalRef executable
encoding, for instance, was discovered by decoding a live ledger.

## Decision

Ship one real captured ledger under
`testdata/fixtures/006141062.xdr.gz` (testnet, 345KB gzipped):
ledger 6141062 contains two live `executable_update` events. The
fixture test runs the full decode → extract → store pipeline and
asserts the recorded events (contract IDs, ExternalRef owner and
tag). A script (`scripts/fetch-fixture.sh`) captures a fresh ledger
when the fixture needs updating.

## Consequences

- The extractor is regression-tested against real network data.
- The fixture is testnet public data; no licensing concerns.
- Fixtures get stale across protocol changes — that's the point:
  the test failing means the extractor drifted.
