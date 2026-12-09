#!/usr/bin/env bash
# Example: watch a contract for upgrades and print notifications.
# Listens on a local HTTP server, registers a watch, and tails the
# contract. Requires a running `upgradetrace serve` instance.

set -euo pipefail

BASE=${BASE:-http://localhost:8080}
CONTRACT=${1:?usage: watch.sh <contractId>}

HOOK_PORT=${HOOK_PORT:-18099}

# Minimal receiver that verifies the signature if WEBHOOK_SECRET is set.
recv() {
  python3 - "$HOOK_PORT" <<'PY'
import http.server, json, sys, os, hmac, hashlib
port = int(sys.argv[1])
secret = os.environ.get("WEBHOOK_SECRET", "").encode()
class H(http.server.BaseHTTPRequestHandler):
    def do_POST(self):
        body = self.rfile.read(int(self.headers["Content-Length"]))
        sig = self.headers.get("X-UpgradeTrace-Signature", "")
        if secret:
            expect = "sha256=" + hmac.new(secret, body, hashlib.sha256).hexdigest()
            if not hmac.compare_digest(expect, sig):
                print("BAD SIGNATURE"); self.send_response(400); self.end_headers(); return
        print(json.dumps(json.loads(body), indent=2))
        self.send_response(200); self.end_headers()
    def log_message(self, *a): pass
http.server.HTTPServer(("127.0.0.1", port), H).serve_forever()
PY
}

recv & RECV_PID=$!
trap 'kill $RECV_PID 2>/dev/null || true' EXIT
sleep 1

curl -s -X POST "$BASE/v1/watchlist" \
  -H 'Content-Type: application/json' \
  -d "{\"watch_type\":\"contract\",\"watch_value\":\"$CONTRACT\",\"webhook_url\":\"http://127.0.0.1:$HOOK_PORT/hook\"}"
echo

echo "listening on http://127.0.0.1:$HOOK_PORT/hook — waiting for upgrades…"
wait $RECV_PID
