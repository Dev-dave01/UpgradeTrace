package service

import (
	"context"
	"fmt"

	"github.com/stellar/go-stellar-sdk/xdr"

	"github.com/upgrade-trace/upgradetrace/internal/model"
	"github.com/upgrade-trace/upgradetrace/internal/xdrx"
)

// ReconcileResult reports one reconciliation pass.
type ReconcileResult struct {
	Checked int
	Matches int
	Stale   int
	Unknown int
}

// Reconcile spot-checks tracked contracts against live ledger
// entries via getLedgerEntries. The stored executable must equal
// the on-chain ContractExecutable; a mismatch is *flagged*, never
// silently overwritten, because it most likely means an upgrade
// path UpgradeTrace does not yet decode.
func (s *Service) Reconcile(ctx context.Context, contractIDs []model.ContractID) (ReconcileResult, error) {
	var res ReconcileResult
	const batch = 200
	for i := 0; i < len(contractIDs); i += batch {
		end := i + batch
		if end > len(contractIDs) {
			end = len(contractIDs)
		}
		keys := make([]string, 0, end-i)
		for _, id := range contractIDs[i:end] {
			key, err := instanceLedgerKey(id)
			if err != nil {
				res.Unknown++
				continue
			}
			keys = append(keys, key)
		}
		entries, err := s.RPC.GetLedgerEntries(ctx, keys)
		if err != nil {
			return res, fmt.Errorf("getLedgerEntries: %w", err)
		}
		for j, id := range contractIDs[i:end] {
			res.Checked++
			if j >= len(entries.Entries) {
				res.Stale++
				continue
			}
			entry, err := decodeLedgerEntry(entries.Entries[j].XDR)
			if err != nil {
				res.Unknown++
				continue
			}
			cd := entry.Data.ContractData
			if cd == nil || cd.Val.Instance == nil {
				res.Unknown++
				continue
			}
			live := xdrx.ExecutableFromXDR(cd.Val.Instance.Executable)
			stored, err := s.Store.GetContract(ctx, id)
			if err != nil {
				res.Unknown++
				continue
			}
			if sameExecutable(stored.Executable, live) {
				res.Matches++
			} else {
				res.Stale++
				s.Log.Warn("reconciliation mismatch",
					"contract", id,
					"stored", stored.Executable,
					"live", live)
			}
		}
	}
	return res, nil
}

func sameExecutable(a, b model.ExecutableRef) bool {
	return a.Kind == b.Kind && a.Hash == b.Hash && a.Variant == b.Variant
}

// instanceLedgerKey builds the base64 LedgerKey XDR for a
// contract's instance entry.
func instanceLedgerKey(id model.ContractID) (string, error) {
	cid, err := xdrx.ParseContractID(string(id))
	if err != nil {
		return "", err
	}
	addr := xdr.ScAddress{Type: xdr.ScAddressTypeScAddressTypeContract, ContractId: &cid}
	var key = xdr.LedgerKey{
		Type: xdr.LedgerEntryTypeContractData,
		ContractData: &xdr.LedgerKeyContractData{
			Contract:   addr,
			Key:        xdr.ScVal{Type: xdr.ScValTypeScvLedgerKeyContractInstance},
			Durability: xdr.ContractDataDurabilityPersistent,
		},
	}
	return xdr.MarshalBase64(&key)
}

// decodeLedgerEntry decodes a base64 LedgerEntry.
func decodeLedgerEntry(b64 string) (xdr.LedgerEntry, error) {
	var entry xdr.LedgerEntry
	if err := xdr.SafeUnmarshalBase64(b64, &entry); err != nil {
		return entry, err
	}
	return entry, nil
}
