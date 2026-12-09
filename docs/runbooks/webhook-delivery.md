# Runbook: webhook delivery

Symptom: subscriber missed a notification.

1. Check logs for `webhook delivery failed` with the URL.
2. Was the response 410/404? The endpoint is permanently dropped;
   re-create the watch if it should exist.
3. Timeouts? `WEBHOOK_RETRIES` (default 5) already retried with
   1s/2s/4s/8s backoff. Receivers must answer within 10s.
4. Signature rejected? Both sides must use the same
   `WEBHOOK_SECRET`; the header is `X-UpgradeTrace-Signature:
   sha256=<hex>` over the raw body.
5. No delivery attempted? The watch didn't match: contract watches
   match the upgrading contract; wasm-hash watches match the new or
   old hash of an upgrade.

There is no replay in v0.1 — the event is still queryable via the
API, only the push was lost.
