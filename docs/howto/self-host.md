# How-to: self-host UpgradeTrace (binary, no Docker)

1. Build:

   ```bash
   make build
   ```

2. Configure (defaults target testnet and need nothing):

   ```bash
   cp .env.example .env   # optional; env vars win over the file
   ```

3. Run:

   ```bash
   ./upgradetrace serve
   ```

4. Check:

   ```bash
   curl -s localhost:8080/v1/health
   ```

The SQLite database lands at `DATABASE_URL` (default
`upgradetrace.db` in the working directory). Back it up like any
file; see [OPERATIONS](../OPERATIONS.md).

For mainnet, set `NETWORK=mainnet` and a mainnet `RPC_URL`, and
decide whether you want `WATCH_CONTRACTS` (recommended) or
network-wide tracking (much heavier).

For history older than your first run, see [BACKFILL](../BACKFILL.md).
