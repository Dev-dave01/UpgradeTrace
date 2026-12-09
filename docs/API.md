# API reference (v1)

Base URL: `http://<host>:<LISTEN_ADDR>` (default `:8080`).

All responses are JSON. Errors: `{"error": "message"}` with 4xx/5xx.

## GET /v1/health

Operational status.

```json
{
  "network": "testnet",
  "latest_ingested_ledger": 123456,
  "network_latest_ledger": 123462,
  "ledgers_behind": 6,
  "backfill_running": false,
  "backfill_cursor_ledger": 0,
  "version": "0.1.0-pre"
}
```

## GET /v1/contracts/{contractId}/history

The contract's full timeline, oldest first, starting with the
deployment event (`is_deployment: true`, empty `old_wasm_hash`).

## GET /v1/contracts/{contractId}/current

Current executable, deployment ledger, last upgrade ledger.

## GET /v1/wasm/{wasmHash}

Blob metadata: size, `has_contractspec`, first-seen ledger,
decoded `exported_fns` (empty when the spec section is absent).

## GET /v1/wasm/{wasmHash}/adopters?as_of_ledger=N

Contracts running the hash now, or at ledger N (history is derived
from the append-only event table).

```json
{
  "wasm_hash": "ab…",
  "as_of_ledger": 0,
  "count": 2,
  "adopters": [
    {"contract_id": "CA…", "since_ledger": 100, "last_upgrade_id": 0}
  ]
}
```

## GET /v1/wasm/{wasmHash}/adopters/count-over-time

`(ledger, timestamp, count)` samples at every adoption change.

## GET /v1/upgrades/recent?within_ledgers=17280

Upgrades network-wide in the window, newest first (capped at 500).

## GET /v1/upgrades/{id}/diff

The interface diff for one upgrade. Computes on demand if the worker
hasn't reached it yet. When either side lacks a parsable
`contractspecv0`, the diff is returned with `available: false` and a
reason — never guessed.

## POST /v1/watchlist

```json
{
  "watch_type": "contract",        // or "wasm_hash"
  "watch_value": "CABC…",          // strkey, or 64-char wasm hash
  "webhook_url": "https://example.com/hook"
}
```

Returns `201` with the created entry and its `id`.

## GET /v1/watchlist

All entries.

## DELETE /v1/watchlist/{id}

`204` on success, `404` if unknown.
