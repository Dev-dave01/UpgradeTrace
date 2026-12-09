# Interface diffing

## What the diff is

A **structural** comparison of two WASM versions' exported function
signatures: functions added, removed, or changed (name kept,
signature different). It is computed from the
`contractspecv0` custom section that `soroban-sdk` emits by default.

## What it is not

It is not a semantic diff. A function with the same name and
signature can have entirely different behavior after an upgrade.
UpgradeTrace never guesses at semantics from bytecode.

## The contractspecv0 section

- Lives in the wasm as custom section id 0, name `contractspecv0`.
- Contents are **concatenated XDR-encoded `SCSpecEntry` values with
  no framing** — no length prefixes, no outer vector. The reader
  decodes entries until the payload is exhausted. (Verified against
  `rs-soroban-sdk`'s spec writer, Dec 2026.)
- Only `SC_SPEC_ENTRY_FUNCTION_V0` entries map to functions; UDT
  entries are skipped (their names may appear as parameter types).

## Rendering

`diff.RenderType` renders `ScSpecTypeDef` unions into compact
strings: `u32`, `Symbol`, `Vec<Map<String, u128>>`,
`Option<Address>`, user-defined types by name.

## Unavailable diffs

If either side's section is stripped or unparsable, the stored diff
is `available: false` with a reason (e.g. "old wasm has no
contractspecv0 section"), plus the size/hash delta. The diff worker
never blocks on unavailable sides.

## When diffs are computed

- Eagerly, after each ingested ledger that stored new upgrades
  (`DIFF_WORKER_ENABLED=true`).
- Lazily, on `GET /v1/upgrades/{id}/diff` if the worker hasn't
  reached the event yet.

Both paths write through `store.SaveInterfaceDiff`, so results are
computed at most once.
