package ingest

import (
	"github.com/stellar/go-stellar-sdk/xdr"

	"github.com/upgrade-trace/upgradetrace/internal/model"
	"github.com/upgrade-trace/upgradetrace/internal/xdrx"
)

// observeChange classifies one ledger entry change.
//
//   - CONTRACT_CODE created/updated entries become blob facts
//     (carrying the full wasm bytes for spec parsing).
//   - CONTRACT_CODE removals drop the hash from live bookkeeping.
//   - CONTRACT_DATA instance entries become instance pointers, which
//     the reconciler compares against the event-derived history.
func (f *LedgerFacts) observeChange(ch xdr.LedgerEntryChange) {
	entry := firstEntry(ch)
	if entry != nil {
		switch entry.Data.Type {
		case xdr.LedgerEntryTypeContractCode:
			if ce := entry.Data.ContractCode; ce != nil {
				f.observeCodeEntry(*ce)
			}
		case xdr.LedgerEntryTypeContractData:
			if ip, ok := instancePointer(entry.Data.ContractData); ok {
				f.InstancePointers = append(f.InstancePointers, ip)
			}
		}
		return
	}
	if ch.Type == xdr.LedgerEntryChangeTypeLedgerEntryRemoved && ch.Removed != nil {
		if ch.Removed.Type == xdr.LedgerEntryTypeContractCode && ch.Removed.ContractCode != nil {
			f.observeCodeRemoval(ch.Removed.ContractCode.Hash)
		}
	}
}

func firstEntry(ch xdr.LedgerEntryChange) *xdr.LedgerEntry {
	switch ch.Type {
	case xdr.LedgerEntryChangeTypeLedgerEntryCreated:
		return ch.Created
	case xdr.LedgerEntryChangeTypeLedgerEntryUpdated:
		return ch.Updated
	case xdr.LedgerEntryChangeTypeLedgerEntryState:
		return ch.State
	case xdr.LedgerEntryChangeTypeLedgerEntryRestored:
		return ch.Restored
	}
	return nil
}

func (f *LedgerFacts) observeCodeEntry(code xdr.ContractCodeEntry) {
	f.CodeBlobs = append(f.CodeBlobs, CodeBlobFact{
		Hash: model.WasmHash(xdrx.HashHex(code.Hash)),
		Code: code.Code,
	})
}

func (f *LedgerFacts) observeCodeRemoval(h xdr.Hash) {
	f.CodeRemovals = append(f.CodeRemovals, model.WasmHash(xdrx.HashHex(h)))
}

// instancePointer extracts (contractID, executable) from a
// contract-data instance entry. Returns ok=false for non-instance
// entries.
func instancePointer(cd *xdr.ContractDataEntry) (InstancePointer, bool) {
	if cd == nil || cd.Key.Type != xdr.ScValTypeScvLedgerKeyContractInstance {
		return InstancePointer{}, false
	}
	if cd.Val.Type != xdr.ScValTypeScvContractInstance || cd.Val.Instance == nil {
		return InstancePointer{}, false
	}
	if cd.Contract.Type != xdr.ScAddressTypeScAddressTypeContract || cd.Contract.ContractId == nil {
		return InstancePointer{}, false
	}
	return InstancePointer{
		ContractID: model.ContractID(xdrx.ContractIDString(*cd.Contract.ContractId)),
		Executable: xdrx.ExecutableFromXDR(cd.Val.Instance.Executable),
	}, true
}

// TotalCodeBytes sums the raw size of the wasm blobs observed in
// this ledger — a rough ingestion-cost metric.
func (f *LedgerFacts) TotalCodeBytes() int {
	n := 0
	for _, b := range f.CodeBlobs {
		n += len(b.Code)
	}
	return n
}
