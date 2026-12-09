package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/upgrade-trace/upgradetrace/internal/diff"
	"github.com/upgrade-trace/upgradetrace/internal/ingest"
	"github.com/upgrade-trace/upgradetrace/internal/model"
)

// ApplyFacts persists one ledger's facts in a single transaction and
// updates derived contract state. It is idempotent: re-applying a
// ledger is a no-op.
func (s *Store) ApplyFacts(ctx context.Context, f ingest.LedgerFacts) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	inserted := 0

	for _, blob := range f.CodeBlobs {
		if err := s.upsertWasm(ctx, tx, blob, f.LedgerSeq); err != nil {
			return 0, fmt.Errorf("wasm %s: %w", blob.Hash, err)
		}
	}

	for _, d := range f.Deployments {
		if d.Executable.Kind != model.ExecutableWasm {
			continue
		}
		n, err := s.recordEvent(ctx, tx, model.UpgradeEvent{
			ContractID:      d.ContractID,
			LedgerSeq:       int64(f.LedgerSeq),
			LedgerCloseUnix: f.CloseTime,
			TxHash:          d.TxHash,
			NewWasmHash:     d.Executable.Hash,
			NewExecutable:   d.Executable,
			IsDeployment:    true,
		})
		if err != nil {
			return 0, err
		}
		inserted += n
		if err := s.upsertContract(ctx, tx, d.ContractID, d.Executable, int64(f.LedgerSeq)); err != nil {
			return 0, err
		}
	}

	// Instance pointers run before events: an instance entry for a
	// contract we have never seen is a first deployment, recorded
	// with is_deployment=1 so the history timeline starts at the
	// initial WASM.
	for _, ip := range f.InstancePointers {
		created, err := s.upsertContractIfAbsent(ctx, tx, ip.ContractID, ip.Executable, int64(f.LedgerSeq))
		if err != nil {
			return 0, err
		}
		if created && ip.Executable.Kind == model.ExecutableWasm {
			n, err := s.recordEvent(ctx, tx, model.UpgradeEvent{
				ContractID:      ip.ContractID,
				LedgerSeq:       int64(f.LedgerSeq),
				LedgerCloseUnix: f.CloseTime,
				NewWasmHash:     ip.Executable.Hash,
				NewExecutable:   ip.Executable,
				IsDeployment:    true,
			})
			if err != nil {
				return 0, err
			}
			inserted += n
		}
	}

	for _, u := range f.Upgrades {
		if u.ContractID == "" {
			continue
		}
		// Non-WASM executable swaps (e.g. wrapped classic assets)
		// are recorded as events; the contract's wasm pointer only
		// moves when the new executable is a wasm hash.
		n, err := s.recordEvent(ctx, tx, u)
		if err != nil {
			return 0, err
		}
		inserted += n
		if u.NewWasmHash != "" {
			if err := s.upsertContract(ctx, tx, u.ContractID, u.NewExecutable, int64(f.LedgerSeq)); err != nil {
				return 0, err
			}
		}
	}

	// After events, align: instance entries are authoritative for
	// the current executable.
	for _, ip := range f.InstancePointers {
		if ip.Executable.Kind != model.ExecutableWasm {
			continue
		}
		if err := s.alignContract(ctx, tx, ip.ContractID, ip.Executable, int64(f.LedgerSeq)); err != nil {
			return 0, err
		}
	}

	if err := s.setLatestLedger(ctx, tx, int64(f.LedgerSeq)); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return inserted, nil
}

func (s *Store) upsertWasm(ctx context.Context, tx *sql.Tx, blob ingest.CodeBlobFact, ledger uint32) error {
	fns, ok, reason := diff.ExtractSpec(blob.Code)
	fnsJSON, err := json.Marshal(fns)
	if err != nil {
		fnsJSON, ok = []byte("[]"), false
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO wasm_blobs (wasm_hash, size_bytes, has_contractspec, spec_parse_note, first_seen_ledger, exported_fns)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(wasm_hash) DO NOTHING`,
		string(blob.Hash), len(blob.Code), b2i(ok), reason, ledger, string(fnsJSON))
	return err
}

// recordEvent inserts an upgrade event unless an identical row
// (same contract, ledger, tx, new hash) already exists.
func (s *Store) recordEvent(ctx context.Context, tx *sql.Tx, ev model.UpgradeEvent) (int, error) {
	oldExec, _ := json.Marshal(ev.OldExecutable)
	newExec, _ := json.Marshal(ev.NewExecutable)
	res, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO upgrade_events
			(contract_id, ledger_seq, close_time, tx_hash, old_wasm_hash, new_wasm_hash, old_exec_json, new_exec_json, is_deployment)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		string(ev.ContractID), ev.LedgerSeq, ev.LedgerCloseUnix, ev.TxHash,
		string(ev.OldWasmHash), string(ev.NewWasmHash),
		string(oldExec), string(newExec), b2i(ev.IsDeployment))
	if err != nil {
		return 0, fmt.Errorf("insert upgrade event for %s: %w", ev.ContractID, err)
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

func (s *Store) upsertContract(ctx context.Context, tx *sql.Tx, id model.ContractID, exec model.ExecutableRef, ledger int64) error {
	wasm := string(exec.Hash)
	if exec.Kind != model.ExecutableWasm {
		wasm = ""
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO contracts (contract_id, exec_kind, exec_variant, current_wasm_hash, deployed_ledger, last_upgraded_ledger)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(contract_id) DO UPDATE SET
			exec_kind = excluded.exec_kind,
			exec_variant = excluded.exec_variant,
			current_wasm_hash = excluded.current_wasm_hash,
			last_upgraded_ledger = excluded.last_upgraded_ledger`,
		string(id), string(exec.Kind), exec.Variant, wasm, ledger, ledger)
	return err
}

func (s *Store) upsertContractIfAbsent(ctx context.Context, tx *sql.Tx, id model.ContractID, exec model.ExecutableRef, ledger int64) (bool, error) {
	wasm := string(exec.Hash)
	if exec.Kind != model.ExecutableWasm {
		wasm = ""
	}
	res, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO contracts (contract_id, exec_kind, exec_variant, current_wasm_hash, deployed_ledger, last_upgraded_ledger)
		VALUES (?, ?, ?, ?, ?, 0)`,
		string(id), string(exec.Kind), exec.Variant, wasm, ledger)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// alignContract forces a contract's current executable to the
// instance-entry value. Called only from the instance-pointer
// stream, which is authoritative when it disagrees with events.
func (s *Store) alignContract(ctx context.Context, tx *sql.Tx, id model.ContractID, exec model.ExecutableRef, ledger int64) error {
	_, err := tx.ExecContext(ctx, `
		UPDATE contracts SET exec_kind = ?, exec_variant = ?, current_wasm_hash = ?
		WHERE contract_id = ? AND current_wasm_hash <> ?`,
		string(exec.Kind), exec.Variant, string(exec.Hash), string(id), string(exec.Hash))
	return err
}

func (s *Store) setLatestLedger(ctx context.Context, tx *sql.Tx, ledger int64) error {
	_, err := tx.ExecContext(ctx, `
		INSERT INTO state (key, value) VALUES ('latest_ledger', ?)
		ON CONFLICT(key) DO UPDATE SET value = MAX(CAST(value AS INTEGER), excluded.value)`,
		fmt.Sprintf("%d", ledger))
	return err
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}
