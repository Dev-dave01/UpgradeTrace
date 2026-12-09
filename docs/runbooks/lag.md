# Runbook: ingest lag

Symptom: `/v1/health` shows `ledgers_behind` growing.

1. `network_latest_ledger: 0` → RPC unreachable or rate-limited.
   Check `RPC_URL`, then `getLatestLedger` manually.
2. Constant nonzero lag, not growing → the tail is slower than the
   network (1 ledger / ~4s mainnet, ~5s testnet). Normal for a
   remote RPC; switch to a closer endpoint for catch-up.
3. Lag oscillating 0–2 → normal, no action.
4. `latest_ingested_ledger` frozen while network advances → a
   decode error is looping. Check logs for `decode meta`; a
   malformed ledger should be reported with its sequence number.

The cursor is per-ledger, so restarting never re-applies or skips
ledgers.
