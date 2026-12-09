package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/upgrade-trace/upgradetrace/internal/model"
	"github.com/upgrade-trace/upgradetrace/internal/store"
)

// AddWatch registers a watchlist subscription and returns its ID.
func (s *Store) AddWatch(ctx context.Context, w model.Watch) (int64, error) {
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO watchlist (watch_type, watch_value, webhook_url) VALUES (?, ?, ?)`,
		string(w.WatchType), w.WatchValue, w.WebhookURL)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// RemoveWatch deletes a watchlist entry.
func (s *Store) RemoveWatch(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM watchlist WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	return nil
}

// ListWatches returns all watchlist entries.
func (s *Store) ListWatches(ctx context.Context) ([]model.Watch, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, watch_type, watch_value, webhook_url FROM watchlist ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Watch
	for rows.Next() {
		var w model.Watch
		var t string
		if err := rows.Scan(&w.ID, &t, &w.WatchValue, &w.WebhookURL); err != nil {
			return nil, err
		}
		w.WatchType = model.WatchType(t)
		out = append(out, w)
	}
	return out, rows.Err()
}

// WatchMatches returns watches interested in an upgrade event:
// contract watches on the upgrading contract, and wasm-hash watches
// on the new (or old) hash.
func (s *Store) WatchMatches(ctx context.Context, ev model.UpgradeEvent) ([]model.Watch, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, watch_type, watch_value, webhook_url FROM watchlist
		WHERE (watch_type = 'contract' AND watch_value = ?)
		   OR (watch_type = 'wasm_hash' AND watch_value IN (?, ?))`,
		string(ev.ContractID), string(ev.NewWasmHash), string(ev.OldWasmHash))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Watch
	for rows.Next() {
		var w model.Watch
		var t string
		if err := rows.Scan(&w.ID, &t, &w.WatchValue, &w.WebhookURL); err != nil {
			return nil, err
		}
		w.WatchType = model.WatchType(t)
		out = append(out, w)
	}
	return out, rows.Err()
}

// GetCursor returns a named ingestion cursor, or 0.
func (s *Store) GetCursor(ctx context.Context, name string) (int64, error) {
	var v int64
	err := s.db.QueryRowContext(ctx, `SELECT ledger FROM cursors WHERE name = ?`, name).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return v, err
}

// SetCursor persists a named ingestion cursor.
func (s *Store) SetCursor(ctx context.Context, name string, ledger int64) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO cursors (name, ledger) VALUES (?, ?)
		ON CONFLICT(name) DO UPDATE SET ledger = excluded.ledger`, name, ledger)
	return err
}
