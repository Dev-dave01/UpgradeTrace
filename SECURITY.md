# Security policy

UpgradeTrace is a read-only indexer: it holds no secret keys, never signs transactions, and never submits anything to the network. Its attack surface is ingestion parsing, the REST API, and webhook delivery.

## Supported versions

Pre-alpha: only the latest `main` receives security fixes.

## Reporting a vulnerability

Please report privately to the maintainers (see the repository's security advisories / contact in the org profile) instead of opening a public issue. Include:

- the component (ingester, API, webhook delivery, WASM/spec parser)
- a minimal reproduction (ledger XDR, crafted WASM, or HTTP request)
- impact assessment

We aim to respond within a week and to credit reporters in the advisory.

## Hardening notes for operators

- Set `WEBHOOK_SECRET` so subscribers can authenticate deliveries.
- Bind `LISTEN_ADDR` to an interface you control; the API exposes no authentication in v0.1 (by design, for private deployments) — do not expose it to the public internet without a proxy.
- The webhook feed will POST to arbitrary subscriber URLs; only allow trusted users to create watchlist entries.
