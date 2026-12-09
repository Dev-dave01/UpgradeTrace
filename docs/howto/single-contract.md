# How-to: track one contract's upgrade history

You care about contract `CABC…XYZ` and nothing else.

1. Set `WATCH_CONTRACTS=CABC…XYZ` (storage stays tiny: one
   contract's rows).
2. `upgradetrace serve` (or Docker; see the other howtos).
3. Optionally backfill from before its deployment:
   `upgradetrace backfill <deployLedger-1000> <now>`.
4. Read the timeline:

   ```bash
   upgradetrace history CABC…XYZ
   curl -s localhost:8080/v1/contracts/CABC…XYZ/current | jq
   ```

5. Get notified — see [detect-upgrades](detect-upgrades.md).

With `WATCH_CONTRACTS` set, the adoption graph still works for any
wasm hash your watched contract has run: other contracts are only
indexed if they appear in ledgers you ingest, so "who else runs
this" is complete only in network-wide mode. Check
[BACKFILL](../BACKFILL.md) for the trade-offs.
