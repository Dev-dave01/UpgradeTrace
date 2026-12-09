# How-to: run network-wide (every contract, every wasm)

`WATCH_CONTRACTS=` (empty) indexes everything:

- every instance entry seeds a contract row,
- every executable_update becomes an event,
- every CONTRACT_CODE entry becomes a wasm blob (with its parsed
  spec).

Costs (measured on testnet, Dec 2026): roughly one contract row and
one event per deployment, one blob row per new wasm. Mainnet's
million-plus contracts mean a database in the low gigabytes and a
backfill measured in days — plan `WATCH_CONTRACTS` unless you truly
need the full adoption graph (`/v1/wasm/{hash}/adopters`).

Recommended settings for network-wide mode:

```env
WATCH_CONTRACTS=
DIFF_WORKER_ENABLED=true      # diffs for every upgrade network-wide
LOG_LEVEL=info                 # debug will drown you
```

The live tail alone is cheap; it's the backfill that scales with
history. Start the tail first, then backfill in chunks and let the
resumable cursor chew through it.
