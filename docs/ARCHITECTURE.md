# Architecture

## Process model

One binary, `upgradetrace`, runs as either a long-lived server
(`serve`: ingest loop + REST API + webhook dispatch) or one-shot
commands (`history`, `adopters`, `diff`, `ingest`, `backfill`,
`doctor`). All commands share the same wiring in `internal/app`.

## Package layout

```
cmd/upgradetrace    CLI entrypoints (run, query, ops, env)
internal/app        top-level wiring (server process)
internal/config     environment-driven configuration
internal/model      domain types: Contract, WasmBlob, UpgradeEvent, Watch
internal/xdrx       ledger-meta decoding helpers (executables, strkeys, meta)
internal/ingest     LedgerCloseMeta → LedgerFacts extraction
internal/rpc        minimal Stellar JSON-RPC client
internal/service    ingest loop, backfill, reconciliation, diff worker
internal/store      store interface + SQLite and in-memory implementations
internal/diff       contractspecv0 parsing and interface diffing
internal/webhook    signed, retrying webhook delivery
internal/api        REST API
internal/observ     counters and logging
internal/testutil   synthetic ledger-meta builders for tests
```

## Data flow, one ledger

1. `rpc.Client.GetLedger(seq)` returns base64 `LedgerCloseMeta`.
2. `xdrx.DecodeLedgerCloseMeta` decodes it.
3. `ingest.ExtractFacts` walks transaction metas (V3/V4 event
   placement), entry changes, and envelopes, producing:
   - `Upgrades` from `executable_update` system events
   - `CodeBlobs` from CONTRACT_CODE created/updated entries
   - `InstancePointers` from contract instance entries
   - `Deployments` from CREATE_CONTRACT host functions
4. `store.ApplyFacts` applies them transactionally, idempotent by
   the `(contract, ledger, tx, new_wasm)` unique key.
5. New events trigger watchlist matches and webhook delivery, then
   the diff worker drains the backlog.

## Key invariants

- **Append-only history.** `upgrade_events` is never rewritten;
   contract state is derived and re-derivable.
- **Instance entries are authoritative.** If the pointer stream
   disagrees with the event stream, `doctor` flags it; nothing is
   silently overwritten at ingest time except pointer alignment
   (which is the entry's own value).
- **Unknown shapes are recorded, not guessed.** Non-wasm or future
   executable variants decode to `ExecutableUnknown` with a variant
   hint.

## Event placement across protocol versions

- tx meta V3: events in `SorobanTransactionMeta.Events` +
  `DiagnosticEvents`
- tx meta V4: per-operation `OperationMetaV2.Events`, transaction
  events, and diagnostic events

The extractor handles both; fixtures for V0 meta (pre-protocol-31)
are future work and not relevant to Soroban contracts.
