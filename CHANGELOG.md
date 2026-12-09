# Changelog

All notable changes to UpgradeTrace. Format per Keep a Changelog;
versioning semantic until 1.0.

## [0.1.0-pre] — unreleased

### Added
- Ledger-meta extraction: `executable_update` system events,
  CONTRACT_CODE entry changes, instance pointers, CREATE_CONTRACT
  deployments (tx-meta V3 and V4 event placements).
- SQLite store (append-only history, idempotent apply) and an
  in-memory store for tests.
- Live-tail ingest loop over RPC `getLedger` with resumable
  cursors.
- Data-lake backfill (SEP-54 HTTP bucket or local `.xdr.gz`
  directory), resumable.
- REST API: health, history, current, wasm, adopters (with
  `as_of_ledger`), adoption timeline, recent upgrades, upgrade
  diff, watchlist CRUD.
- Interface diffing from `contractspecv0` sections, structural
  added/removed/changed output with honest unavailable-reasons.
- Webhook feed: HMAC-signed payloads, exponential-backoff retries,
  permanent-drop on 410.
- Reconciliation (`doctor`) against `getLedgerEntries`.
- CLI: serve, ingest, backfill, history, current, adopters, diff,
  watch, unwatch, doctor, version.
- Docs: architecture, API, backfill, diffing, operations, 8 ADRs.
