#!/usr/bin/env bash
# Build a local data lake from an RPC endpoint: fetch a ledger
# range and store raw XDR, gzipped, in the LocalLake layout
# (<seq>.xdr.gz, 9-digit zero-padded). Then:
#   DATASTORE_TYPE=LOCAL DATASTORE_PATH=<dir> upgradetrace backfill <from> <to>
set -euo pipefail

RPC=${RPC_URL:-https://soroban-testnet.stellar.org}
FROM=${1:?usage: dev-lake.sh <from> <to> [outdir]}
TO=${2:?<to>}
OUT=${3:-lake}

mkdir -p "$OUT"
seq=$FROM
while [ "$seq" -le "$TO" ]; do
  curl -s -X POST "$RPC" -H 'Content-Type: application/json' \
    -d "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"getLedgers\",\"params\":{\"startLedger\":$seq,\"limit\":1}}" \
  | python3 - "$seq" "$OUT" <<'PY'
import base64, gzip, json, sys
seq, out = sys.argv[1], sys.argv[2]
d = json.load(sys.stdin)
meta = base64.b64decode(d["result"]["ledgers"][0]["metadataXdr"])
with gzip.open(f"{out}/{int(seq):09d}.xdr.gz", "wb") as f:
    f.write(meta)
PY
  seq=$((seq + 1))
done
echo "wrote $(ls "$OUT" | wc -l) ledgers to $OUT"
