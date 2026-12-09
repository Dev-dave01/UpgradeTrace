# UpgradeTrace

**A self-hostable upgrade history and shared-code graph for Soroban contracts — every WASM swap, who else runs the same code, and what changed in the interface.**

UpgradeTrace indexes Stellar ledger metadata to answer questions Stellar RPC cannot: *"What is this contract's full upgrade history?"*, *"Which other contracts currently run this exact WASM?"*, and *"What functions did the last upgrade add, remove, or change?"* It exposes the answer through a REST API, a CLI, and a webhook feed, so users, auditors, and integrators stop finding out about a silent contract upgrade after the fact.

> **Status: pre-alpha.** `v0.1.0-pre` implements the M0–M2 core: XDR extraction, SQLite storage, live-tail ingest, data-lake backfill, the REST API, interface diffing, and watchlist webhooks. Items marked _(planned)_ are roadmap work.

---

## Table of contents

- [The problem](#the-problem)
- [What UpgradeTrace does](#what-upgradetrace-does)
- [How it works](#how-it-works)
- [Data model](#data-model)
- [Getting started](#getting-started)
- [API](#api)
- [CLI](#cli)
- [Webhook feed](#webhook-feed)
- [Configuration](#configuration)
- [Network facts the design depends on](#network-facts-the-design-depends-on)
- [Known limitations](#known-limitations)
- [Roadmap](#roadmap)
- [Contributing](#contributing)
- [Security](#security)
- [License](#license)

---

## The problem

Soroban contracts are mutable by default. A contract can replace its own WASM bytecode at any time via the deployer's `update_current_contract` (aliased `update_current_contract_wasm` in some SDK versions), which swaps the contract instance's `ContractExecutable` to point at a different, already-uploaded WASM hash. The address never changes, so from the outside a contract can look completely stable while its code underneath has been replaced.

The host emits a `SYSTEM` event on every swap — topics `["executable_update", old_executable, new_executable]` — so the change is technically observable on-chain. In practice three gaps make that observability hard to use:

1. **No endpoint lists a contract's upgrade history.** `getEvents` can return `executable_update` events, but only within RPC's event retention window. A contract deployed a year ago and upgraded before you started watching has a history RPC will not hand you.
2. **No endpoint answers "who else runs this code."** Factory-deployed clones, proxy-style vaults, and token forks are common on Soroban. Knowing that five vault contracts currently point at the same WASM hash requires crawling every contract instance.
3. **An upgrade event tells you *that* the code changed, not *what* changed.** Deciding whether an upgrade is routine or alarming means pulling both WASM blobs and comparing them by hand.

## What UpgradeTrace does

UpgradeTrace reads ledger close metadata and builds a continuously updated picture of:

- every `executable_update` system event: contract, old WASM hash, new WASM hash, ledger, tx hash, timestamp
- every `ContractCode` ledger entry: hash, size, and every contract instance currently referencing it
- a derived **adoption graph**: for any WASM hash, which contract IDs point at it right now, and when each one started
- a best-effort **interface diff** between the old and new WASM of an upgrade: exported functions added, removed, or changed in signature, read from each WASM's `contractspecv0` custom section where present

UpgradeTrace is **read-only**. It never holds keys, signs, or submits transactions, and it does not evaluate whether an upgrade is "safe" — it surfaces what changed and lets the subscriber decide.

## How it works

```
 Ledger data lake           Stellar RPC
 (SEP-54 / local)           getLedger (live tail)
 backfill from              getLedgerEntries (reconcile)
  └── LedgerCloseMeta (XDR) ─┘
            │
            ▼
        Ingester (internal/ingest)
        - scan system events for executable_update
        - track ContractCode entry changes
        - track instance-entry executable pointers
        - detect first deployments (CREATE_CONTRACT)
            │
            ▼
        Store (SQLite, internal/store/sqlite)
        contracts · wasm_blobs · upgrade_events · watchlist
            │
   ┌────────┼──────────────────┐
   ▼        ▼                  ▼
 REST API   CLI            Webhook feed
 (internal/api)  (cmd/upgradetrace)  (internal/webhook)
                  │
                  ▼
            Diff worker (internal/diff)
            - contractspecv0 parsing
            - added/removed/changed functions
```

- **Live tail**: `getLedger` per ledger from the stored cursor, decoding full `LedgerCloseMeta`.
- **Backfill**: `upgradetrace backfill <from> <to>` replays a ledger range from a SEP-54 data lake (public AWS bucket, or a local directory of `.xdr.gz` files).
- **Reconciliation**: `upgradetrace doctor` re-reads watched contracts' instance entries via `getLedgerEntries` and flags mismatches rather than silently overwriting.

## Data model

See [`internal/store/sqlite/schema.sql`](internal/store/sqlite/schema.sql). The initial deployment is stored as an upgrade event with `is_deployment = 1`, so every contract's timeline starts at its first WASM.

## Getting started

Requirements: Go 1.23+ (or Docker), access to a Stellar RPC endpoint.

```bash
git clone https://github.com/<org>/upgradetrace
cd upgradetrace
cp .env.example .env      # set NETWORK, RPC_URL, DATASTORE_*
make build
./upgradetrace ingest                     # catch-up pass against RPC
./upgradetrace history <CONTRACT_ID>
```

With Docker:

```bash
docker compose up -d
curl -s localhost:8080/v1/health
```

## API

```
GET /v1/health
GET /v1/contracts/{contractId}/history
GET /v1/contracts/{contractId}/current
GET /v1/wasm/{wasmHash}
GET /v1/wasm/{wasmHash}/adopters?as_of_ledger=N
GET /v1/wasm/{wasmHash}/adopters/count-over-time
GET /v1/upgrades/recent?within_ledgers=N
GET /v1/upgrades/{id}/diff
POST /v1/watchlist     { watch_type, watch_value, webhook_url }
GET  /v1/watchlist
DELETE /v1/watchlist/{id}
```

Full reference: [`docs/API.md`](docs/API.md) and [`api/openapi.yaml`](api/openapi.yaml).

## CLI

```bash
upgradetrace history CABC...XYZ
upgradetrace current CABC...XYZ
upgradetrace adopters <wasm_hash_hex> [as_of_ledger]
upgradetrace diff CABC...XYZ --last
upgradetrace watch CABC...XYZ --webhook https://example.com/hook
upgradetrace backfill <from> <to>
upgradetrace doctor
```

## Webhook feed

Watchlist entries fire a signed `POST` on matching events:

```json
{
  "type": "upgrade",
  "contract_id": "CABC...XYZ",
  "old_wasm_hash": "…",
  "new_wasm_hash": "…",
  "ledger": 123456,
  "tx_hash": "…",
  "diff_url": "https://.../v1/upgrades/987/diff"
}
```

Deliveries carry `X-UpgradeTrace-Signature: sha256=<hmac>` over the raw body, keyed by `WEBHOOK_SECRET`. A `wasm_hash` watch instead fires `new_adopter` when a contract not previously running that hash adopts it. Retries use exponential backoff; HTTP 410 removes the endpoint permanently.

## Configuration

| Variable | Description | Example |
|---|---|---|
| `NETWORK` | `mainnet` \| `testnet` \| `futurenet` | `testnet` |
| `RPC_URL` | Stellar RPC endpoint | `https://soroban-testnet.stellar.org` |
| `DATASTORE_TYPE` | `S3` to enable data-lake backfill | `S3` |
| `DATASTORE_PATH` | Data lake path | `aws-public-blockchain/v1.1/stellar/ledgers/testnet` |
| `DATABASE_URL` | `sqlite:<path>` | `sqlite:upgradetrace.db` |
| `WATCH_CONTRACTS` | Comma-separated contract IDs; empty = every contract | `CABC...` |
| `DIFF_WORKER_ENABLED` | Interface diffing on ingest | `true` |
| `LISTEN_ADDR` | REST API bind | `:8080` |
| `WEBHOOK_SECRET` | HMAC key for webhook signatures | random hex |
| `WEBHOOK_RETRIES` | Max delivery attempts | `5` |
| `LOG_LEVEL` | `debug` \| `info` \| `warn` \| `error` | `info` |

## Network facts the design depends on

| Fact | Value / behaviour | Checked |
|---|---|---|
| Upgrade entry point | `env.deployer().update_current_contract(...)` swaps the instance's `ContractExecutable` | Dec 2026 |
| Upgrade event | `SYSTEM` event, `topics = ["executable_update", old_executable, new_executable]`, `data = []` | Dec 2026 |
| Executable topic encoding | Contract-type enum: `Wasm` → ScVal vec `[Symbol("Wasm"), bytes]`; `StellarAsset` → `[Symbol("StellarAsset")]`; `ExternalRef` → `[Symbol("ExternalRef"), map{owner, tag}]` (verified against live testnet executable_update events) | Dec 2026 |
| WASM must pre-exist | The new WASM hash must already be uploaded before an upgrade references it | Dec 2026 |
| `contractspecv0` | Custom WASM section emitted by `soroban-sdk` by default; contents are concatenated XDR `SCSpecEntry` values with no framing | Dec 2026 |
| `getLedgerEntries` batch limit | 200 keys per request | Dec 2026 |
| RPC retention | Bounded; treated as untrustworthy for anything but the live tail | Dec 2026 |

## Known limitations

1. **Non-standard upgrade paths.** Contracts implementing their own storage-based delegation are invisible to UpgradeTrace (v1 scope).
2. **The diff is structural, not semantic.** Same signature can mean different behavior.
3. **Backfill deployment-ledger discovery** still needs a starting ledger; the instance-pointer stream seeds contracts seen during a backfill window.
4. **ExternalRef executables.** Protocol 23 lets contracts point at shared WASM by `(owner, tag)` instead of a wasm hash. UpgradeTrace records those upgrades (owner and tag are stored), but does not yet resolve *which* wasm the owner's tag currently points to — resolving the indirection is v0.2 work. `doctor` flags them rather than guessing.
5. **Network-wide adoption mode** (empty `WATCH_CONTRACTS`) tracks every instance pointer — storage grows with the network.

## Roadmap

| Milestone | Scope | Status |
|---|---|---|
| M0 Foundations | XDR fixtures, event decoding, tests | done |
| M1 Single-contract history | Ingester, SQLite store, `history`/`watch`, reconciliation | done |
| M2 Backfill | Data-lake replay, resumable cursors, deployment detection | done |
| M3 Adoption graph & API | REST API, `/wasm/{hash}/adopters` | done (SQLite) |
| M4 Interface diffing | `contractspecv0` parsing, structural diff | done |
| M5 Webhooks & watchlists | Delivery, retries, signatures | done |
| M6 Scale | Postgres store, Prometheus metrics, Helm | planned |

## Contributing

Issues are scoped for the Stellar Wave on Drips — see [`CONTRIBUTING.md`](CONTRIBUTING.md). Non-Wave contributions are always welcome.

## Security

Read-only by design; no keys are handled. Report vulnerabilities privately as described in [`SECURITY.md`](SECURITY.md).

## License

Apache-2.0. See [`LICENSE`](LICENSE).
