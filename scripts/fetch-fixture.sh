#!/usr/bin/env bash
# Capture a fresh real-ledger fixture for the regression test
# (see docs/adr/012). Picks a ledger containing an
# executable_update system event via getEvents, writes
# testdata/fixtures/00<seq>.xdr.gz, and updates the manifest.
set -euo pipefail

RPC=${RPC_URL:-https://soroban-testnet.stellar.org}
OUT=internal/testutil/fixtures

LATEST=$(curl -s -X POST "$RPC" -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"getLatestLedger","params":{}}' \
  | python3 -c 'import json,sys; print(json.load(sys.stdin)["result"]["sequence"])')
START=$((LATEST - 2000))

LEDGER=$(curl -s -X POST "$RPC" -H 'Content-Type: application/json' \
  -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"getEvents\",\"params\":{\"startLedger\":$START,\"endLedger\":$LATEST,\"filters\":[{\"type\":\"system\"}],\"limit\":1}}" \
  | python3 -c 'import json,sys; print(json.load(sys.stdin)["result"]["events"][0]["ledger"])')
echo "capturing ledger $LEDGER"

curl -s -X POST "$RPC" -H 'Content-Type: application/json' \
  -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"getLedgers\",\"params\":{\"startLedger\":$LEDGER,\"limit\":1}}" \
| LEDGER=$LEDGER OUT=$OUT python3 - <<'PY'
import base64, gzip, json, os, sys
env = os.environ
d = json.load(sys.stdin)
meta = base64.b64decode(d["result"]["ledgers"][0]["metadataXdr"])
path = f"{env['OUT']}/{int(env['LEDGER']):09d}.xdr.gz"
with gzip.open(path, "wb") as f:
    f.write(meta)
print("wrote", path)
PY
echo "update internal/testutil/fixture_test.go if the ledger's events changed"
