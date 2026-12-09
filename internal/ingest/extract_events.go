package ingest

import (
	"github.com/stellar/go-stellar-sdk/xdr"

	"github.com/upgrade-trace/upgradetrace/internal/model"
	"github.com/upgrade-trace/upgradetrace/internal/xdrx"
)

// upgradeTopic is the first topic of the host's executable_update
// system event.
const upgradeTopic = "executable_update"

// ExtractFacts walks one LedgerCloseMeta and collects every fact
// UpgradeTrace tracks: executable_update events, contract-code
// entries, instance pointers, and first deployments.
//
// The extractor never returns an error for unrecognized shapes —
// unknown executables become model.ExecutableUnknown — because a
// partial read of a real ledger is worth more than a failed ledger.
func ExtractFacts(meta xdr.LedgerCloseMeta) LedgerFacts {
	var f LedgerFacts
	f.LedgerSeq, _ = xdrx.MetaLedgerSeq(meta)
	f.CloseTime, _ = xdrx.MetaCloseTime(meta)

	for _, tr := range txResults(meta) {
		txHash := hashString(tr.TxHash)
		f.TxCount++
		contractEvents, diagnostics := eventsFromTxMeta(tr.Meta)
		for _, ev := range contractEvents {
			f.observeContractEvent(txHash, ev)
		}
		for _, de := range diagnostics {
			f.observeContractEvent(txHash, de.Event)
		}
		for _, ch := range changesFromTxMeta(tr.Meta) {
			f.observeChange(ch)
		}
	}

	for _, env := range txEnvelopes(meta) {
		f.observeEnvelope(env)
	}
	return f
}

// observeContractEvent records an executable_update system event,
// attributed to the invoking contract.
func (f *LedgerFacts) observeContractEvent(txHash string, ev xdr.ContractEvent) {
	if ev.Type != xdr.ContractEventTypeSystem {
		return
	}
	body := ev.Body.V0
	if body == nil || len(body.Topics) < 3 {
		return
	}
	if !isSymbol(body.Topics[0], upgradeTopic) {
		return
	}
	if ev.ContractId == nil {
		// System events always carry the contract id; skip if absent.
		return
	}
	oldExec, _ := xdrx.ExecutableFromScVal(body.Topics[1])
	newExec, err := xdrx.ExecutableFromScVal(body.Topics[2])
	if err != nil {
		return
	}
	f.Upgrades = append(f.Upgrades, model.UpgradeEvent{
		ContractID:      model.ContractID(xdrx.ContractIDString(*ev.ContractId)),
		LedgerSeq:       int64(f.LedgerSeq),
		LedgerCloseUnix: f.CloseTime,
		TxHash:          txHash,
		OldExecutable:   oldExec,
		NewExecutable:   newExec,
		OldWasmHash:     oldExec.Hash,
		NewWasmHash:     newExec.Hash,
	})
}

func isSymbol(v xdr.ScVal, s string) bool {
	return v.Type == xdr.ScValTypeScvSymbol && v.Sym != nil && string(*v.Sym) == s
}
