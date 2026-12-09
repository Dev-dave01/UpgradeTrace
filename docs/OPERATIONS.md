# Operations runbook

## Cold start

```bash
cp .env.example .env
# edit NETWORK / RPC_URL / WATCH_CONTRACTS
docker compose up -d
curl -s localhost:8080/v1/health | jq
```

The first `serve` run starts from the network tip (history begins
there). To reconstruct history, run a `backfill` for the range you
care about, then let the live tail continue.

## Ingest lag

`/v1/health` reports `ledgers_behind`. Expected steady-state on
testnet: 0–2. If lag grows:

1. `upgradetrace doctor` — confirms the store matches live entries.
2. Check RPC reachability (`getLatestLedger` failing shows up as
   `network_latest_ledger: 0`).
3. The loop is single-threaded per ledger by design (ordering
   matters); throughput is bounded by `getLedger` latency. If you
   need faster catch-up, run `upgradetrace ingest` with the RPC
   endpoint closest to you, then restart `serve`.

## Reconciliation

`upgradetrace doctor` reads watched contracts' instance entries
via `getLedgerEntries` (200-key batches) and compares them to the
store. A mismatch means an upgrade path we don't decode, or state
drift — it is *flagged*, never auto-repaired. File an issue with
the contract ID and ledger.

## Watchlist hygiene

- Subscribers that return HTTP 410 are dropped permanently (the
  endpoint is gone).
- 5xx and network errors retry with exponential backoff up to
  `WEBHOOK_RETRIES` attempts, then give up for that event.
- Delivery failures are logged with the target URL; there is no
  dead-letter queue in v0.1 (M5 follow-up).

## Database

SQLite file at `DATABASE_URL` (default `upgradetrace.db`, WAL mode).
Back it up with the file closed or via SQLite's online backup. The
schema is created on first open; `schema.sql` is embedded in the
binary. Deleting the file starts fresh — the live tail will
re-catch-up, but backfilled history is lost.

## Logs and metrics

`LOG_LEVEL=debug` for extractor decisions. Process counters
(ledgers ingested, upgrades stored, diffs computed, webhook
failures) live in `internal/observ`; surfacing them as Prometheus
is M6.
