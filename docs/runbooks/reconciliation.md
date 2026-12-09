# Runbook: reconciliation (doctor)

Symptom: suspected drift, or a periodic integrity check.

1. `upgradetrace doctor` — reconciles every *watched* contract's
   instance entry against the store via `getLedgerEntries`
   (200-key batches).
2. Read the result: `Matches` should equal `Checked`. `Stale`
   rows print both values (stored vs live) in the log.
3. A stale row means an upgrade path we don't decode (non-standard
   delegation, a future executable variant) — **do not** hand-edit
   the database; file an issue with the contract ID and ledger.

The check is read-only by construction; it can never itself cause
drift.
