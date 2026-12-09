package service

import (
	"context"
	"fmt"

	"github.com/stellar/go-stellar-sdk/xdr"

	"github.com/upgrade-trace/upgradetrace/internal/diff"
	"github.com/upgrade-trace/upgradetrace/internal/ingest"
	"github.com/upgrade-trace/upgradetrace/internal/model"
	"github.com/upgrade-trace/upgradetrace/internal/xdrx"
)

// decodeMeta is a thin alias keeping the xdr import local.
func decodeMeta(b64 string) (xdr.LedgerCloseMeta, error) {
	return xdrx.DecodeLedgerCloseMeta(b64)
}

// applyFacts applies a ledger's facts, computes interface diffs for
// anything newly stored, and fires watch notifications.
func (s *Service) applyFacts(ctx context.Context, f ingest.LedgerFacts) (int, error) {
	n, err := s.Store.ApplyFacts(ctx, f)
	if err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, nil
	}
	events, err := s.Store.UpgradesInLedger(ctx, int64(f.LedgerSeq))
	if err != nil {
		return n, fmt.Errorf("load stored events: %w", err)
	}
	for _, ev := range events {
		for _, nt := range s.Notifiers {
			if err := nt.NotifyUpgrade(ctx, ev); err != nil {
				s.Log.Error("notify failed", "upgrade", ev.ID, "err", err)
			}
		}
	}
	if s.Cfg.DiffWorkerEnabled {
		if err := s.RunDiffWorker(ctx); err != nil {
			s.Log.Error("diff worker failed", "err", err)
		}
	}
	return n, nil
}

// RunDiffWorker drains the backlog of upgrades without an interface
// diff. It exits when the backlog is empty.
func (s *Service) RunDiffWorker(ctx context.Context) error {
	for {
		pending, err := s.Store.UpgradesMissingDiff(ctx, 50)
		if err != nil {
			return err
		}
		if len(pending) == 0 {
			return nil
		}
		for _, ev := range pending {
			d := s.computeDiff(ctx, ev)
			if err := s.Store.SaveInterfaceDiff(ctx, ev.ID, d); err != nil {
				return err
			}
		}
	}
}

// ComputeDiff builds the interface diff for one upgrade event from
// the stored exported functions of both sides. It never guesses:
// when either side has no parsable spec it records why.
func (s *Service) ComputeDiff(ctx context.Context, ev model.UpgradeEvent) (d model.InterfaceDiff) {
	return s.computeDiff(ctx, ev)
}

func (s *Service) computeDiff(ctx context.Context, ev model.UpgradeEvent) (d model.InterfaceDiff) {
	oldBlob, err := s.Store.GetWasmBlob(ctx, ev.OldWasmHash)
	if err != nil {
		return diff.MissingDiff(fmt.Sprintf("old wasm %s not indexed: %v", ev.OldWasmHash, err))
	}
	newBlob, err := s.Store.GetWasmBlob(ctx, ev.NewWasmHash)
	if err != nil {
		return diff.MissingDiff(fmt.Sprintf("new wasm %s not indexed: %v", ev.NewWasmHash, err))
	}
	if !oldBlob.HasContractSpec {
		return diff.MissingDiff("old wasm has no contractspecv0 section")
	}
	if !newBlob.HasContractSpec {
		return diff.MissingDiff("new wasm has no contractspecv0 section")
	}
	return diff.Compare(oldBlob.ExportedFns, newBlob.ExportedFns)
}
