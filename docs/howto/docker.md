# How-to: run UpgradeTrace under Docker

```bash
cp .env.example .env      # edit NETWORK / RPC_URL / WEBHOOK_SECRET
docker compose up -d
curl -s localhost:8080/v1/health | jq
```

The compose service:

- builds from the repo `Dockerfile` (static binary, distroless-ish
  alpine runtime, non-root user 10001)
- stores the SQLite database in a named volume `data`
- health-checks `GET /v1/health` every 30s

To run a backfill in the same container:

```bash
docker compose exec upgradetrace upgradetrace backfill 600000 601000
```

Upgrades: `docker compose pull` (once images are published) or
`docker compose up -d --build`.
