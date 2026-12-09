package sqlite

import (
	"context"

	"github.com/upgrade-trace/upgradetrace/internal/model"
	"github.com/upgrade-trace/upgradetrace/internal/store"
)

// Adopters returns every contract pointing at the hash, either
// now (asOfLedger == 0) or at a historical ledger.
//
// The query works off the append-only event table: a contract runs
// the hash at time T if its latest executable move at or before T
// landed on the hash. For "now" we shortcut to the contracts table,
// which the ingester keeps aligned with the instance-entry stream.
func (s *Store) Adopters(ctx context.Context, hash model.WasmHash, asOfLedger int64) ([]model.Adopter, error) {
	if asOfLedger == 0 {
		rows, err := s.db.QueryContext(ctx, `
			SELECT c.contract_id,
			       CASE WHEN c.last_upgraded_ledger > 0 THEN c.last_upgraded_ledger ELSE c.deployed_ledger END
			FROM contracts c
			WHERE c.current_wasm_hash = ?
			ORDER BY c.contract_id`, string(hash))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var out []model.Adopter
		for rows.Next() {
			var a model.Adopter
			if err := rows.Scan(&a.ContractID, &a.SinceLedger); err != nil {
				return nil, err
			}
			out = append(out, a)
		}
		return out, rows.Err()
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT e.contract_id, e.ledger_seq, e.id
		FROM upgrade_events e
		WHERE e.new_wasm_hash = ? AND e.ledger_seq <= ?
		  AND e.new_wasm_hash <> ''
		  AND NOT EXISTS (
			SELECT 1 FROM upgrade_events later
			WHERE later.contract_id = e.contract_id
			  AND later.ledger_seq > e.ledger_seq
			  AND later.ledger_seq <= ?
			  AND later.new_wasm_hash <> e.new_wasm_hash
		  )
		ORDER BY e.contract_id`, string(hash), asOfLedger, asOfLedger)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Adopter
	for rows.Next() {
		var a model.Adopter
		if err := rows.Scan(&a.ContractID, &a.SinceLedger, &a.LastUpgradeID); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// AdoptionTimeline returns (ledger, count) samples: each ledger in
// which the set of contracts running the hash changed, with the
// resulting count. It is the data behind
// /wasm/{hash}/adopters/count-over-time.
func (s *Store) AdoptionTimeline(ctx context.Context, hash model.WasmHash) ([]store.CountPoint, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT e.ledger_seq, e.close_time,
		       (SELECT COUNT(*) FROM upgrade_events in_
		        WHERE in_.new_wasm_hash = ? AND in_.ledger_seq <= e.ledger_seq
		          AND NOT EXISTS (SELECT 1 FROM upgrade_events mid
		                          WHERE mid.contract_id = in_.contract_id
		                            AND mid.ledger_seq > in_.ledger_seq
		                            AND mid.ledger_seq <= e.ledger_seq
		                            AND mid.new_wasm_hash <> in_.new_wasm_hash)) AS cnt
		FROM upgrade_events e
		WHERE e.new_wasm_hash = ?
		ORDER BY e.ledger_seq ASC`, string(hash), string(hash))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []store.CountPoint
	for rows.Next() {
		var p store.CountPoint
		if err := rows.Scan(&p.Ledger, &p.Timestamp, &p.Count); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
