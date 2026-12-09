# How-to: get notified when a contract upgrades

## Webhook

```bash
upgradetrace watch CABC…XYZ --webhook https://example.com/hook
```

or via the API:

```bash
curl -X POST localhost:8080/v1/watchlist \
  -H 'Content-Type: application/json' \
  -d '{"watch_type":"contract","watch_value":"CABC…XYZ","webhook_url":"https://example.com/hook"}'
```

Each notification is a POST with an HMAC-SHA256 signature header
(`X-UpgradeTrace-Signature: sha256=<hex>`), body:

```json
{
  "type": "upgrade",
  "contract_id": "CABC…XYZ",
  "old_wasm_hash": "…",
  "new_wasm_hash": "…",
  "ledger": 123456,
  "tx_hash": "…",
  "diff_url": "http://localhost:8080/v1/upgrades/42/diff"
}
```

A receiver example (signature verification included) is in
[`examples/watch.sh`](../../examples/watch.sh).

## Watching a wasm hash instead

`watch_type: "wasm_hash"` fires `new_adopter` when a contract that
wasn't running your hash adopts it — the "my audited code is
spreading" alert.

## Polling

If you can't receive webhooks: poll
`GET /v1/contracts/{id}/history` and diff the `id` of the last
event, or `GET /v1/upgrades/recent` for everything.
