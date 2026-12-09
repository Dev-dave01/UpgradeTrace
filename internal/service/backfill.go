package service

import (
	"context"
	"fmt"

	"github.com/upgrade-trace/upgradetrace/internal/ingest"
)

// BackfillLedger applies one ledger pulled from the configured data
// lake. Returns the number of upgrade events stored.
func (s *Service) BackfillLedger(ctx context.Context, seq uint32) (int, error) {
	if s.Lake == nil {
		return 0, fmt.Errorf("no data lake configured (DATASTORE_*)")
	}
	b64, err := s.Lake.LedgerMeta(ctx, seq)
	if err != nil {
		return 0, err
	}
	meta, err := decodeMeta(b64)
	if err != nil {
		return 0, fmt.Errorf("decode ledger %d: %w", seq, err)
	}
	facts := ingest.ExtractFacts(meta)
	return s.applyFacts(ctx, facts)
}

// RunBackfill walks ledgers from..to (inclusive, ascending) via the
// data lake, persisting the backfill cursor every ledger so the
// walk is resumable. It runs until the range is done or ctx is
// cancelled.
func (s *Service) RunBackfill(ctx context.Context, from, to uint32) error {
	cursor, err := s.Store.GetCursor(ctx, "backfill")
	if err != nil {
		return err
	}
	if int64(from) <= cursor && cursor > 0 {
		from = uint32(cursor) + 1
	}
	for seq := from; seq <= to; seq++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, err := s.BackfillLedger(ctx, seq); err != nil {
			if err == ErrNoLedger {
				s.Log.Warn("data lake gap", "ledger", seq)
			} else {
				return fmt.Errorf("backfill ledger %d: %w", seq, err)
			}
		}
		if err := s.Store.SetCursor(ctx, "backfill", int64(seq)); err != nil {
			return err
		}
		if seq%1000 == 0 {
			s.Log.Info("backfill progress", "ledger", seq)
		}
	}
	return nil
}
