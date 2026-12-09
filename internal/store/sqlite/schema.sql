-- UpgradeTrace v0.1 schema
-- One row per distinct WASM blob ever observed.
CREATE TABLE IF NOT EXISTS wasm_blobs (
  wasm_hash         TEXT PRIMARY KEY,
  size_bytes        INTEGER NOT NULL,
  has_contractspec  INTEGER NOT NULL DEFAULT 0,
  spec_parse_note   TEXT NOT NULL DEFAULT '',
  first_seen_ledger INTEGER NOT NULL,
  exported_fns      TEXT NOT NULL DEFAULT '[]'
);

-- One row per contract, tracking its current executable.
CREATE TABLE IF NOT EXISTS contracts (
  contract_id          TEXT PRIMARY KEY,
  exec_kind            TEXT NOT NULL,
  exec_variant         TEXT NOT NULL DEFAULT '',
  current_wasm_hash    TEXT NOT NULL,
  deployed_ledger      INTEGER NOT NULL,
  last_upgraded_ledger INTEGER NOT NULL DEFAULT 0
);

-- Append-only upgrade history. The initial deployment is stored as
-- a row with is_deployment=1 and old_wasm_hash=''.
CREATE TABLE IF NOT EXISTS upgrade_events (
  id              INTEGER PRIMARY KEY AUTOINCREMENT,
  contract_id     TEXT NOT NULL,
  ledger_seq      INTEGER NOT NULL,
  close_time      INTEGER NOT NULL,
  tx_hash         TEXT NOT NULL,
  old_wasm_hash   TEXT NOT NULL DEFAULT '',
  new_wasm_hash   TEXT NOT NULL,
  old_exec_json   TEXT NOT NULL DEFAULT '{}',
  new_exec_json   TEXT NOT NULL,
  is_deployment    INTEGER NOT NULL DEFAULT 0,
  interface_diff  TEXT,
  UNIQUE(contract_id, ledger_seq, tx_hash, new_wasm_hash)
);
CREATE INDEX IF NOT EXISTS idx_upgrades_new      ON upgrade_events (new_wasm_hash, ledger_seq);
CREATE INDEX IF NOT EXISTS idx_upgrades_contract ON upgrade_events (contract_id, ledger_seq);
CREATE INDEX IF NOT EXISTS idx_upgrades_undiffed ON upgrade_events (id) WHERE interface_diff IS NULL;

-- Watchlist for the webhook feed.
CREATE TABLE IF NOT EXISTS watchlist (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  watch_type  TEXT NOT NULL CHECK (watch_type IN ('contract','wasm_hash')),
  watch_value TEXT NOT NULL,
  webhook_url TEXT NOT NULL,
  created_at  INTEGER NOT NULL DEFAULT (strftime('%s','now'))
);

-- Resumable ingestion cursors.
CREATE TABLE IF NOT EXISTS cursors (
  name   TEXT PRIMARY KEY,
  ledger INTEGER NOT NULL
);

-- Miscellaneous key/value state (latest ledger, backfill flags).
CREATE TABLE IF NOT EXISTS state (
  key   TEXT PRIMARY KEY,
  value TEXT NOT NULL
);
