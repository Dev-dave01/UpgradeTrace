# Runbook: backfill

Goal: (re)construct history for a ledger range.

1. Confirm the data lake is configured (`DATASTORE_TYPE=S3`,
   `DATASTORE_PATH` set) or a local directory of `<seq>.xdr.gz`
   files.
2. `upgradetrace backfill <from> <to>` — resumable; check the
   `backfill` cursor in `/v1/health` for progress.
3. Gaps are logged (`data lake gap`) and skipped; the walk
   continues past them.

Watch out:

- Backfilling *while* `serve` is running is safe: both paths go
  through the same idempotent apply, and cursors are separate
  (`live` vs `backfill`).
- A contract deployed before `from` won't have a deployment row;
  its history starts at the first upgrade inside the range. See
  ADR 006.
- Storage grows with distinct contracts/wasms in the range, not
  with ledgers.
