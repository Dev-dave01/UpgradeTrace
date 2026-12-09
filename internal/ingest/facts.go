// Package ingest reads Stellar ledger metadata (live via RPC, or
// backfilled from a SEP-54 data lake) and turns it into LedgerFacts
// that the store applies.
package ingest

import (
	"github.com/upgrade-trace/upgradetrace/internal/model"
)

// LedgerFacts is everything UpgradeTrace learned from one closed
// ledger. The store applies these idempotently.
type LedgerFacts struct {
	LedgerSeq uint32
	CloseTime int64
	TxCount   int

	// Upgrades are executable_update system events, attributed to
	// the invoking contract.
	Upgrades []model.UpgradeEvent

	// CodeBlobs are newly seen (or re-written) ContractCode entries.
	CodeBlobs []CodeBlobFact

	// CodeRemovals are hashes of removed ContractCode entries.
	CodeRemovals []model.WasmHash

	// InstancePointers are contract-data instance entries observed
	// in this ledger's changes, used as a confirmation signal.
	InstancePointers []InstancePointer

	// Deployments are first-time contract creations observed via
	// CREATE_CONTRACT host functions.
	Deployments []DeploymentFact
}

// CodeBlobFact is one ContractCode ledger entry observed in a ledger.
type CodeBlobFact struct {
	Hash model.WasmHash
	Code []byte
}

// InstancePointer is a contract instance's current executable, read
// from its ledger entry.
type InstancePointer struct {
	ContractID model.ContractID
	Executable model.ExecutableRef
}

// DeploymentFact is a contract created in this ledger.
type DeploymentFact struct {
	ContractID model.ContractID
	Executable model.ExecutableRef
	TxHash     string
}

// Empty reports whether the ledger contained nothing UpgradeTrace
// tracks. Such ledgers still advance the cursor.
func (f *LedgerFacts) Empty() bool {
	return len(f.Upgrades) == 0 &&
		len(f.CodeBlobs) == 0 &&
		len(f.CodeRemovals) == 0 &&
		len(f.InstancePointers) == 0 &&
		len(f.Deployments) == 0
}

// HasUpgrades reports whether any executable_update event was
// observed in this ledger.
func (f *LedgerFacts) HasUpgrades() bool { return len(f.Upgrades) > 0 }

// PointerCount reports how many contract instance entries were
// observed.
func (f *LedgerFacts) PointerCount() int { return len(f.InstancePointers) }
