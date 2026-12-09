package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/upgrade-trace/upgradetrace/internal/model"
	"github.com/upgrade-trace/upgradetrace/internal/store"
)

// GetContract returns a contract's current row.
func (s *Store) GetContract(ctx context.Context, id model.ContractID) (model.Contract, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT contract_id, exec_kind, exec_variant, current_wasm_hash, deployed_ledger, last_upgraded_ledger
		FROM contracts WHERE contract_id = ?`, string(id))
	var c model.Contract
	var kind, variant, wasm string
	if err := row.Scan(&c.ContractID, &kind, &variant, &wasm, &c.DeployedLedger, &c.LastUpgradedLedger); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c, store.ErrNotFound
		}
		return c, err
	}
	c.CurrentWasmHash = model.WasmHash(wasm)
	c.Executable = model.ExecutableRef{Kind: model.ExecutableKind(kind), Hash: c.CurrentWasmHash, Variant: variant}
	return c, nil
}

// History returns a contract's upgrade timeline, oldest first.
func (s *Store) History(ctx context.Context, id model.ContractID) ([]model.UpgradeEvent, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, contract_id, ledger_seq, close_time, tx_hash, old_wasm_hash, new_wasm_hash,
		       old_exec_json, new_exec_json, is_deployment, interface_diff
		FROM upgrade_events WHERE contract_id = ? ORDER BY ledger_seq ASC, id ASC`, string(id))
	if err != nil {
		return nil, err
	}
	return scanUpgrades(rows)
}

// GetUpgrade returns one upgrade event by ID.
func (s *Store) GetUpgrade(ctx context.Context, id int64) (model.UpgradeEvent, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, contract_id, ledger_seq, close_time, tx_hash, old_wasm_hash, new_wasm_hash,
		       old_exec_json, new_exec_json, is_deployment, interface_diff
		FROM upgrade_events WHERE id = ?`, id)
	if err != nil {
		return model.UpgradeEvent{}, err
	}
	events, err := scanUpgrades(rows)
	if err != nil {
		return model.UpgradeEvent{}, err
	}
	if len(events) == 0 {
		return model.UpgradeEvent{}, store.ErrNotFound
	}
	return events[0], nil
}

// UpgradesInLedger returns the events stored for one ledger.
func (s *Store) UpgradesInLedger(ctx context.Context, ledgerSeq int64) ([]model.UpgradeEvent, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, contract_id, ledger_seq, close_time, tx_hash, old_wasm_hash, new_wasm_hash,
		       old_exec_json, new_exec_json, is_deployment, interface_diff
		FROM upgrade_events WHERE ledger_seq = ? ORDER BY id ASC`, ledgerSeq)
	if err != nil {
		return nil, err
	}
	return scanUpgrades(rows)
}

// RecentUpgrades returns upgrades in the last `withinLedgers`
// ledgers, newest first.
func (s *Store) RecentUpgrades(ctx context.Context, withinLedgers int64) ([]model.UpgradeEvent, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, contract_id, ledger_seq, close_time, tx_hash, old_wasm_hash, new_wasm_hash,
		       old_exec_json, new_exec_json, is_deployment, interface_diff
		FROM upgrade_events
		WHERE ledger_seq >= (SELECT COALESCE(MAX(ledger_seq), 0) FROM upgrade_events) - ?
		ORDER BY ledger_seq DESC, id DESC LIMIT 500`, withinLedgers)
	if err != nil {
		return nil, err
	}
	return scanUpgrades(rows)
}

// GetWasmBlob returns one WASM blob's metadata.
func (s *Store) GetWasmBlob(ctx context.Context, hash model.WasmHash) (model.WasmBlob, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT wasm_hash, size_bytes, has_contractspec, first_seen_ledger, exported_fns
		FROM wasm_blobs WHERE wasm_hash = ?`, string(hash))
	var b model.WasmBlob
	var specInt int
	var fnsJSON string
	if err := row.Scan(&b.WasmHash, &b.SizeBytes, &specInt, &b.FirstSeenLedger, &fnsJSON); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return b, store.ErrNotFound
		}
		return b, err
	}
	b.HasContractSpec = specInt == 1
	_ = json.Unmarshal([]byte(fnsJSON), &b.ExportedFns)
	return b, nil
}

// SaveInterfaceDiff stores the computed diff for an upgrade event.
func (s *Store) SaveInterfaceDiff(ctx context.Context, upgradeID int64, d model.InterfaceDiff) error {
	raw, err := json.Marshal(d)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
		UPDATE upgrade_events SET interface_diff = ? WHERE id = ?`, string(raw), upgradeID)
	return err
}

// UpgradesMissingDiff returns upgrades whose diff has not been
// computed. Deployments (no old side) are skipped: their "diff" is
// the full function list, computed on demand.
func (s *Store) UpgradesMissingDiff(ctx context.Context, limit int) ([]model.UpgradeEvent, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, contract_id, ledger_seq, close_time, tx_hash, old_wasm_hash, new_wasm_hash,
		       old_exec_json, new_exec_json, is_deployment, interface_diff
		FROM upgrade_events
		WHERE interface_diff IS NULL AND is_deployment = 0 AND old_wasm_hash <> ''
		ORDER BY ledger_seq ASC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	return scanUpgrades(rows)
}

func scanUpgrades(rows *sql.Rows) ([]model.UpgradeEvent, error) {
	defer rows.Close()
	var out []model.UpgradeEvent
	for rows.Next() {
		var ev model.UpgradeEvent
		var oldWasm, newWasm, oldExec, newExec, diffJSON sql.NullString
		var isDeploy int
		if err := rows.Scan(&ev.ID, &ev.ContractID, &ev.LedgerSeq, &ev.LedgerCloseUnix, &ev.TxHash,
			&oldWasm, &newWasm, &oldExec, &newExec, &isDeploy, &diffJSON); err != nil {
			return nil, err
		}
		ev.OldWasmHash = model.WasmHash(oldWasm.String)
		ev.NewWasmHash = model.WasmHash(newWasm.String)
		ev.IsDeployment = isDeploy == 1
		_ = json.Unmarshal([]byte(oldExec.String), &ev.OldExecutable)
		_ = json.Unmarshal([]byte(newExec.String), &ev.NewExecutable)
		if diffJSON.Valid && diffJSON.String != "" {
			var d model.InterfaceDiff
			if json.Unmarshal([]byte(diffJSON.String), &d) == nil {
				ev.InterfaceDiff = &d
			}
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}

// LatestLedger returns the newest applied ledger.
func (s *Store) LatestLedger(ctx context.Context) (int64, error) {
	var v string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM state WHERE key = 'latest_ledger'`).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(v, 10, 64)
}

// ContractsCount returns the number of tracked contracts.
func (s *Store) ContractsCount(ctx context.Context) (int64, error) {
	var n int64
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM contracts`).Scan(&n)
	return n, err
}

// WasmCount returns the number of distinct WASM blobs.
func (s *Store) WasmCount(ctx context.Context) (int64, error) {
	var n int64
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM wasm_blobs`).Scan(&n)
	return n, err
}
