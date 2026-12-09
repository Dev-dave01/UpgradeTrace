// Package store defines the persistence contract for UpgradeTrace.
// Implementations: sqlitestore (default), memstore (tests, single-
// command lookups without a database).
package store

import (
	"context"
	"errors"

	"github.com/upgrade-trace/upgradetrace/internal/ingest"
	"github.com/upgrade-trace/upgradetrace/internal/model"
)

// ErrNotFound is returned by getters for missing rows.
var ErrNotFound = errors.New("not found")

// Store is the full persistence surface.
type Store interface {
	// Close releases resources.
	Close() error

	// ApplyFacts persists one ledger's facts idempotently and
	// updates derived state (contract pointers, adoption).
	// Returns the number of upgrade events newly stored.
	ApplyFacts(ctx context.Context, f ingest.LedgerFacts) (int, error)

	// GetContract returns a contract's current row.
	GetContract(ctx context.Context, id model.ContractID) (model.Contract, error)
	// History returns a contract's upgrade timeline, oldest first,
	// including its initial deployment row.
	History(ctx context.Context, id model.ContractID) ([]model.UpgradeEvent, error)
	// GetUpgrade returns one upgrade event by ID.
	GetUpgrade(ctx context.Context, id int64) (model.UpgradeEvent, error)
	// UpgradesInLedger returns the events stored for one ledger.
	UpgradesInLedger(ctx context.Context, ledgerSeq int64) ([]model.UpgradeEvent, error)
	// RecentUpgrades returns upgrades in the last `withinLedgers`
	// ledgers, newest first.
	RecentUpgrades(ctx context.Context, withinLedgers int64) ([]model.UpgradeEvent, error)

	// GetWasmBlob returns one WASM blob's metadata.
	GetWasmBlob(ctx context.Context, hash model.WasmHash) (model.WasmBlob, error)
	// Adopters returns every contract currently (or historically,
	// when asOfLedger > 0) pointing at the hash.
	Adopters(ctx context.Context, hash model.WasmHash, asOfLedger int64) ([]model.Adopter, error)
	// AdoptionTimeline returns adopter counts per ledger in which
	// they changed.
	AdoptionTimeline(ctx context.Context, hash model.WasmHash) ([]CountPoint, error)

	// SaveInterfaceDiff stores the diff for an upgrade event.
	SaveInterfaceDiff(ctx context.Context, upgradeID int64, diff model.InterfaceDiff) error
	// UpgradesMissingDiff returns upgrade events whose diff has
	// not been computed yet (drives the diff worker).
	UpgradesMissingDiff(ctx context.Context, limit int) ([]model.UpgradeEvent, error)

	// Watchlist management.
	AddWatch(ctx context.Context, w model.Watch) (int64, error)
	RemoveWatch(ctx context.Context, id int64) error
	ListWatches(ctx context.Context) ([]model.Watch, error)

	// WatchMatches returns watch entries interested in an upgrade
	// (contract or wasm-hash watches).
	WatchMatches(ctx context.Context, ev model.UpgradeEvent) ([]model.Watch, error)

	// Cursors track ingestion progress.
	GetCursor(ctx context.Context, name string) (int64, error)
	SetCursor(ctx context.Context, name string, ledger int64) error

	// LatestLedger is the newest applied ledger (or 0).
	LatestLedger(ctx context.Context) (int64, error)

	// ContractsCount / WasmCount are health and stats helpers.
	ContractsCount(ctx context.Context) (int64, error)
	WasmCount(ctx context.Context) (int64, error)
}

// CountPoint is one (ledger, adopters) sample of the adoption
// timeline.
type CountPoint struct {
	Ledger    int64 `json:"ledger"`
	Timestamp int64 `json:"timestamp"`
	Count     int64 `json:"count"`
}
