// Package service wires the ingester, store, diff worker, and
// webhook feed into the long-running components (ingest loop, API
// process, CLI one-shots).
package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/upgrade-trace/upgradetrace/internal/config"
	"github.com/upgrade-trace/upgradetrace/internal/ingest"
	"github.com/upgrade-trace/upgradetrace/internal/model"
	"github.com/upgrade-trace/upgradetrace/internal/rpc"
	"github.com/upgrade-trace/upgradetrace/internal/store"
)

// Service owns the running components.
type Service struct {
	Cfg   config.Config
	Store store.Store
	RPC   *rpc.Client
	Log   *slog.Logger

	Notifiers []Notifier
	Lake      LedgerSource
}

// Notifier receives newly stored upgrade events for watch delivery.
type Notifier interface {
	NotifyUpgrade(ctx context.Context, ev model.UpgradeEvent) error
}

// LedgerSource yields ledger close metadata for backfill.
type LedgerSource interface {
	// LedgerMeta returns base64 LedgerCloseMeta for a sequence
	// number, or ErrNoLedger if outside availability.
	LedgerMeta(ctx context.Context, seq uint32) (string, error)
}

// RunIngest is the live-tail loop: fetch new ledgers from the RPC,
// extract facts, apply them, run the diff worker, and fire
// notifications. Runs until ctx is cancelled.
func (s *Service) RunIngest(ctx context.Context) error {
	for {
		if err := s.ingestOnce(ctx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			s.Log.Error("ingest pass failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(s.pollInterval()):
		}
	}
}

func (s *Service) pollInterval() time.Duration {
	if s.Cfg.Network == config.NetworkTestnet {
		return 5 * time.Second
	}
	return 2 * time.Second
}

// RunIngestPass catches up from the stored cursor to the network
// tip once. Returns nil when already caught up.
func (s *Service) RunIngestPass(ctx context.Context) error {
	return s.ingestOnce(ctx)
}

// ingestOnce catches up from the stored cursor to the network tip.
func (s *Service) ingestOnce(ctx context.Context) error {
	cursor, err := s.Store.GetCursor(ctx, "live")
	if err != nil {
		return fmt.Errorf("read cursor: %w", err)
	}
	latest, err := s.RPC.GetLatestLedger(ctx)
	if err != nil {
		return fmt.Errorf("latest ledger: %w", err)
	}
	target := uint32(latest)
	// Fresh installs start near the tip: getLedgers' retention
	// window is limited and pre-Soroban history has no upgrades.
	// Full history comes from backfill, not the tail.
	const freshStartGap = 100
	if cursor == 0 {
		if target > freshStartGap {
			cursor = int64(target - freshStartGap)
			if err := s.Store.SetCursor(ctx, "live", cursor); err != nil {
				return err
			}
		}
	}
	if cursor >= int64(target) {
		return nil
	}
	start := uint32(cursor) + 1
	for seq := start; seq <= target; seq++ {
		res, err := s.RPC.GetLedger(ctx, seq)
		if err != nil {
			return fmt.Errorf("getLedger %d: %w", seq, err)
		}
		meta, err := decodeMeta(res.XDR)
		if err != nil {
			return fmt.Errorf("decode meta %d: %w", seq, err)
		}
		facts := ingest.ExtractFacts(meta)
		if n, err := s.applyFacts(ctx, facts); err != nil {
			return fmt.Errorf("apply ledger %d: %w", seq, err)
		} else if n > 0 {
			s.Log.Info("stored upgrades", "ledger", seq, "count", n)
		}
		if err := s.Store.SetCursor(ctx, "live", int64(seq)); err != nil {
			return fmt.Errorf("advance cursor: %w", err)
		}
	}
	return nil
}

// BehindLedgers reports how far the store trails the network tip.
func (s *Service) BehindLedgers(ctx context.Context) (int64, error) {
	latest, err := s.RPC.GetLatestLedger(ctx)
	if err != nil {
		return 0, err
	}
	stored, err := s.Store.LatestLedger(ctx)
	if err != nil {
		return 0, err
	}
	return int64(latest) - stored, nil
}
