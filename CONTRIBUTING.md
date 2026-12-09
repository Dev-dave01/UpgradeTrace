# Contributing to UpgradeTrace

Thanks for helping. This file covers setup, code style, and how to record XDR fixtures.

## Setup

```bash
git clone https://github.com/<org>/upgradetrace
cd upgradetrace
make build test
```

You need Go 1.23+. No cgo is required — the SQLite driver is pure Go.

## Code style

- Standard Go conventions; `gofmt` clean. Run `make lint` (requires golangci-lint, or just `go vet`).
- Package comments explain *why*, not *what*.
- Every new store method or extractor path needs a test. Synthetic ledger metadata is built with `internal/testutil` — see `internal/ingest/extract_test.go` for the pattern.
- Errors are wrapped with context (`fmt.Errorf("...: %w", err)`), never re-created with lost detail.
- No silent fallbacks: when data can't be decoded, record the reason (see `model.InterfaceDiff.UnavailableReason`).

## Recording new XDR fixtures

Real-ledger fixtures live under `testdata/` (planned). Until the collection script lands, tests build synthetic `LedgerCloseMeta` via `testutil.New(...).AddUpgradeEvent(...)`. When you add a fixture:

1. Copy the `xdr` field from a real `getLedger` response.
2. Save it as `testdata/ledgers/<seq>.xdr.b64`.
3. Write a test asserting what the extractor finds (upgrade events, code blobs, pointers).
4. Note the network and ledger in the file header comment.

## Commit and PR conventions

- One logical change per commit; imperative subject lines ("Add as_of_ledger to adopters endpoint").
- Branch from `main`, keep PRs focused on one issue, `Closes #<issue>` in the description.
- CI must pass: `go vet`, `go build ./...`, `go test ./...`.

## Stellar Wave on Drips

Wave issues are scoped in complexity tiers (Trivial 100 / Medium 150 / High 200 points). Apply in the Drips Wave app and **wait to be assigned** before starting work. Points are awarded when the issue closes.

Non-Wave contributions — bug reports, design feedback, docs — are always welcome.
