# Runbook: cold start for a watched contract set

Goal: full upgrade history for a known set of contracts.

1. Pick the earliest `WATCH_CONTRACTS` deployment ledger L minus a
   buffer (say 1000).
2. `upgradetrace backfill L-1000 <now>` — replays the range;
   instance entries seed each contract's deployment row.
3. `upgradetrace serve` — the live tail takes over.
4. Verify: `upgradetrace history <C>` starts with an
   `is_deployment` row, and `/v1/health` shows
   `ledgers_behind <= 2`.

Failure modes: data-lake gaps (logged, walk continues); RPC
retention on the very oldest ledgers (irrelevant — backfill reads
the lake, not RPC events).
