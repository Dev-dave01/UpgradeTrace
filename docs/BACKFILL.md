# Backfill

Backfill replays `LedgerCloseMeta` for a ledger range from a data
lake, so a contract's history exists before you started watching.

## Sources

- **SEP-54 public bucket** (S3, no auth): set
  `DATASTORE_TYPE=S3` and
  `DATASTORE_PATH=aws-public-blockchain/v1.1/stellar/ledgers/testnet`.
  The HTTP lake fetches `<seq>.xdr.gz` out of the 1000-ledger
  buckets. Bucket *listing* (for gap detection) is M2 follow-up;
  today the walk is sequential and missing files are logged as gaps.
- **Local directory**: files named `<seq>.xdr.gz` (raw XDR,
  gzipped). Useful for offline replay, tests, and air-gapped
  environments.

## Usage

```bash
upgradetrace backfill 500000 501000
```

The walk is resumable: the `backfill` cursor advances every ledger,
and re-running resumes where it stopped. Each applied ledger runs
the same extractor + apply path as the live tail, so a backfilled
ledger and a live-ingested ledger are indistinguishable afterwards.

## Deployment-ledger discovery

A contract's *first* WASM comes from:

1. `CREATE_CONTRACT` host functions in envelopes (computed IDs: the
   SHA-256 of the `ContractIdPreimage`), and
2. the first sighting of its instance entry during the replay.

For a backfill that starts after a contract was deployed, neither
source reaches the original deployment — the same open question every
Soroban indexer has. Until a deployment-ledger lookup is added
(Hubble/RPC search), start backfills from before the contracts you
care about were created.

## Storage cost

Each replayed ledger with Soroban activity adds rows for every new
wasm blob and instance entry, even with `WATCH_CONTRACTS` empty.
For a full-network backfill on mainnet expect the database to grow
with the number of distinct contracts, not ledgers (empty ledgers
cost nothing but a cursor bump).
