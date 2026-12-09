package ingest

import (
	"github.com/stellar/go-stellar-sdk/xdr"

	"github.com/upgrade-trace/upgradetrace/internal/xdrx"
)

// txMeta extracts the per-transaction result metas across
// LedgerCloseMeta versions, normalized to (tx hash, apply meta).
type txResult struct {
	TxHash xdr.Hash
	Meta   xdr.TransactionMeta
}

func txResults(meta xdr.LedgerCloseMeta) []txResult {
	switch meta.V {
	case 0:
		out := make([]txResult, 0, len(meta.V0.TxProcessing))
		for _, t := range meta.V0.TxProcessing {
			out = append(out, txResult{t.Result.TransactionHash, t.TxApplyProcessing})
		}
		return out
	case 1:
		out := make([]txResult, 0, len(meta.V1.TxProcessing))
		for _, t := range meta.V1.TxProcessing {
			out = append(out, txResult{t.Result.TransactionHash, t.TxApplyProcessing})
		}
		return out
	case 2:
		out := make([]txResult, 0, len(meta.V2.TxProcessing))
		for _, t := range meta.V2.TxProcessing {
			out = append(out, txResult{t.Result.TransactionHash, t.TxApplyProcessing})
		}
		return out
	}
	return nil
}

// txEnvelopes returns the transaction envelopes of the closed tx set
// across meta versions.
func txEnvelopes(meta xdr.LedgerCloseMeta) []xdr.TransactionEnvelope {
	switch meta.V {
	case 0:
		return meta.V0.TxSet.Txs
	case 1, 2:
		var gs xdr.GeneralizedTransactionSet
		if meta.V == 1 {
			gs = meta.V1.TxSet
		} else {
			gs = meta.V2.TxSet
		}
		if gs.V1TxSet == nil {
			return nil
		}
		var out []xdr.TransactionEnvelope
		for _, phase := range gs.V1TxSet.Phases {
			if phase.V0Components == nil {
				continue
			}
			for _, comp := range *phase.V0Components {
				if comp.TxsMaybeDiscountedFee == nil {
					continue
				}
				out = append(out, comp.TxsMaybeDiscountedFee.Txs...)
			}
		}
		return out
	}
	return nil
}

// eventsFromTxMeta collects all contract events (system, contract,
// and diagnostic) attached to one transaction's meta.
func eventsFromTxMeta(tm xdr.TransactionMeta) (contract []xdr.ContractEvent, diagnostic []xdr.DiagnosticEvent) {
	switch tm.V {
	case 3:
		if tm.V3 != nil && tm.V3.SorobanMeta != nil {
			contract = append(contract, tm.V3.SorobanMeta.Events...)
			diagnostic = append(diagnostic, tm.V3.SorobanMeta.DiagnosticEvents...)
		}
	case 4:
		if tm.V4 != nil {
			for _, op := range tm.V4.Operations {
				contract = append(contract, op.Events...)
			}
			for _, te := range tm.V4.Events {
				contract = append(contract, te.Event)
			}
			diagnostic = append(diagnostic, tm.V4.DiagnosticEvents...)
		}
	}
	return
}

// changesFromTxMeta collects all ledger entry changes produced by a
// transaction.
func changesFromTxMeta(tm xdr.TransactionMeta) []xdr.LedgerEntryChange {
	var out []xdr.LedgerEntryChange
	appendChanges := func(cs xdr.LedgerEntryChanges) {
		out = append(out, cs...)
	}
	switch tm.V {
	case 1:
		if tm.V1 != nil {
			appendChanges(tm.V1.TxChanges)
			for _, op := range tm.V1.Operations {
				appendChanges(op.Changes)
			}
		}
	case 2:
		if tm.V2 != nil {
			appendChanges(tm.V2.TxChangesBefore)
			for _, op := range tm.V2.Operations {
				appendChanges(op.Changes)
			}
			appendChanges(tm.V2.TxChangesAfter)
		}
	case 3:
		if tm.V3 != nil {
			appendChanges(tm.V3.TxChangesBefore)
			for _, op := range tm.V3.Operations {
				appendChanges(op.Changes)
			}
			appendChanges(tm.V3.TxChangesAfter)
		}
	case 4:
		if tm.V4 != nil {
			appendChanges(tm.V4.TxChangesBefore)
			for _, op := range tm.V4.Operations {
				appendChanges(op.Changes)
			}
			appendChanges(tm.V4.TxChangesAfter)
		}
	}
	return out
}

// hashString renders a transaction hash as hex.
func hashString(h xdr.Hash) string {
	return xdrx.HashHex(h)
}
