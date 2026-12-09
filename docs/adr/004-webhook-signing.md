# ADR 004: HMAC-signed webhook deliveries

Date: 2026-12-09
Status: accepted

## Context

Watchlist subscribers need to trust that a notification came from
their UpgradeTrace instance and wasn't tampered with in transit.

## Decision

Every delivery carries
`X-UpgradeTrace-Signature: sha256=<hex>` — an HMAC-SHA256 of the raw
request body under the instance's `WEBHOOK_SECRET`. Receivers
verify with constant-time comparison before trusting the payload.

Retry policy: exponential backoff (1s, 2s, 4s, …) up to
`WEBHOOK_RETRIES`; HTTP 410 and 404 are permanent (no retry).

## Consequences

- Simple, proven pattern (Stripe-style).
- Secret is per-instance; multi-tenant secrets per watch are a
  follow-up if the hosted variant ever exists.
- Delivery failures are logged, never retried past the cap; a
  dead-letter queue is M5 follow-up.
