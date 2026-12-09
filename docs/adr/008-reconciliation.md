# ADR 008: Flag mismatches, never auto-repair

Date: 2026-12-09
Status: accepted

## Context

Two independent signals describe a contract's executable: the
event stream (what changed, when) and the instance entry stream
(what is, now). They can disagree if an upgrade path we don't
decode exists, or if state drifts.

## Decision

- At ingest, instance entries align the current pointer (they are
  authoritative for *current state*).
- `doctor` reconciles watched contracts against live
  `getLedgerEntries` and **reports** mismatches with both values.
- No code path silently rewrites event history.

## Consequences

- A mismatch becomes an issue with a contract ID and ledger, not
  a corrupted or "fixed" timeline.
- The event table remains the single source for history;
  instance entries the single source for now.
