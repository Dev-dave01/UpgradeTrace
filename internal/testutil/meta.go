// Package testutil builds synthetic Stellar ledger metadata for
// extractor and store tests, without needing a network or captured
// fixtures. Shapes mirror real testnet upgrade ledgers; golden
// fixtures from mainnet are a follow-up (see CONTRIBUTING.md).
package testutil

import (
	"encoding/hex"

	"github.com/stellar/go-stellar-sdk/strkey"
	"github.com/stellar/go-stellar-sdk/xdr"
)

// Builder assembles one LedgerCloseMeta incrementally.
type Builder struct {
	Seq       uint32
	CloseTime uint64
	Events    []xdr.ContractEvent
	Changes   []xdr.LedgerEntryChange
}

func New(ledgerSeq uint32, closeTime uint64) *Builder {
	return &Builder{Seq: ledgerSeq, CloseTime: closeTime}
}

// parseContractID decodes a "C..." strkey to its 32-byte form.
// (Local copy to avoid an import cycle with xdrx.)
func parseContractID(s string) (xdr.ContractId, bool) {
	var id xdr.ContractId
	raw, err := strkey.Decode(strkey.VersionByteContract, s)
	if err != nil || len(raw) != 32 {
		return id, false
	}
	copy(id[:], raw)
	return id, true
}

// AddUpgradeEvent records an executable_update system event for a
// contract, mirroring the host's encoding (see xdrx for the
// contract-type case numbers).
func (b *Builder) AddUpgradeEvent(contractID string, oldHash, newHash string) *Builder {
	cid, _ := parseContractID(contractID)
	b.Events = append(b.Events, xdr.ContractEvent{
		Type:       xdr.ContractEventTypeSystem,
		ContractId: &cid,
		Body: xdr.ContractEventBody{
			V0: &xdr.ContractEventV0{
				Topics: []xdr.ScVal{
					Symbol("executable_update"),
					WasmScVal(oldHash),
					WasmScVal(newHash),
				},
				Data: xdr.ScVal{Type: xdr.ScValTypeScvVoid},
			},
		},
	})
	return b
}

// AddCodeEntry records a created ContractCode entry change.
func (b *Builder) AddCodeEntry(hash string, code []byte) *Builder {
	h := Hash(hash)
	b.Changes = append(b.Changes, xdr.LedgerEntryChange{
		Type: xdr.LedgerEntryChangeTypeLedgerEntryCreated,
		Created: &xdr.LedgerEntry{
			Data: xdr.LedgerEntryData{
				Type: xdr.LedgerEntryTypeContractCode,
				ContractCode: &xdr.ContractCodeEntry{
					Hash: h,
					Code: code,
				},
			},
		},
	})
	return b
}

// AddInstanceEntry records a contract instance entry change with the
// given wasm executable.
func (b *Builder) AddInstanceEntry(contractID string, wasmHash string) *Builder {
	cid, _ := parseContractID(contractID)
	exec := xdr.ContractExecutable{
		Type:     xdr.ContractExecutableTypeContractExecutableWasm,
		WasmHash: hashPtr(wasmHash),
	}
	b.Changes = append(b.Changes, xdr.LedgerEntryChange{
		Type: xdr.LedgerEntryChangeTypeLedgerEntryCreated,
		Created: &xdr.LedgerEntry{
			Data: xdr.LedgerEntryData{
				Type: xdr.LedgerEntryTypeContractData,
				ContractData: &xdr.ContractDataEntry{
					Contract: xdr.ScAddress{
						Type:       xdr.ScAddressTypeScAddressTypeContract,
						ContractId: &cid,
					},
					Key:        xdr.ScVal{Type: xdr.ScValTypeScvLedgerKeyContractInstance},
					Durability: xdr.ContractDataDurabilityPersistent,
					Val: xdr.ScVal{
						Type:     xdr.ScValTypeScvContractInstance,
						Instance: &xdr.ScContractInstance{Executable: exec},
					},
				},
			},
		},
	})
	return b
}

// Meta assembles the LedgerCloseMeta (V1 shape, tx meta V3).
func (b *Builder) Meta() xdr.LedgerCloseMeta {
	var txHash xdr.Hash
	copy(txHash[:], []byte("testtxhash-testtxhash-testtxhas"))

	changes := append([]xdr.LedgerEntryChange{}, b.Changes...)
	metaV3 := &xdr.TransactionMetaV3{
		TxChangesBefore: changes,
	}
	if len(b.Events) > 0 {
		metaV3.SorobanMeta = &xdr.SorobanTransactionMeta{
			Events:      b.Events,
			ReturnValue: xdr.ScVal{Type: xdr.ScValTypeScvVoid},
		}
	}
	txMeta := xdr.TransactionMeta{V: 3, V3: metaV3}

	return xdr.LedgerCloseMeta{
		V: 1,
		V1: &xdr.LedgerCloseMetaV1{
			LedgerHeader: xdr.LedgerHeaderHistoryEntry{
				Header: xdr.LedgerHeader{
					LedgerSeq: xdr.Uint32(b.Seq),
					ScpValue:  xdr.StellarValue{CloseTime: xdr.TimePoint(b.CloseTime)},
				},
			},
			TxSet: xdr.GeneralizedTransactionSet{
				V:       1,
				V1TxSet: &xdr.TransactionSetV1{},
			},
			TxProcessing: []xdr.TransactionResultMeta{
				{
					Result: xdr.TransactionResultPair{
						TransactionHash: txHash,
						Result: xdr.TransactionResult{Result: xdr.TransactionResultResult{
							Code:    xdr.TransactionResultCodeTxSuccess,
							Results: &[]xdr.OperationResult{},
						}},
					},
					TxApplyProcessing: txMeta,
				},
			},
		},
	}
}

// AddExternalRefUpgradeEvent records an executable_update whose
// executables are ExternalRef (protocol 23 shared-wasm).
func (b *Builder) AddExternalRefUpgradeEvent(contractID, oldOwner, oldTag, newOwner, newTag string) *Builder {
	cid, _ := parseContractID(contractID)
	b.Events = append(b.Events, xdr.ContractEvent{
		Type:       xdr.ContractEventTypeSystem,
		ContractId: &cid,
		Body: xdr.ContractEventBody{
			V0: &xdr.ContractEventV0{
				Topics: []xdr.ScVal{
					Symbol("executable_update"),
					ExternalRefScVal(oldOwner, oldTag),
					ExternalRefScVal(newOwner, newTag),
				},
				Data: xdr.ScVal{Type: xdr.ScValTypeScvVoid},
			},
		},
	})
	return b
}

// helpers -------------------------------------------------------------

// Symbol builds an ScVal symbol.
func Symbol(s string) xdr.ScVal {
	sym := xdr.ScSymbol(s)
	return xdr.ScVal{Type: xdr.ScValTypeScvSymbol, Sym: &sym}
}

// WasmScVal encodes a wasm-hash executable the way the host does:
// vec [Symbol("Wasm"), bytes32] — the contract-type enum encoding.
func WasmScVal(hashHex string) xdr.ScVal {
	h := Hash(hashHex)
	sym := xdr.ScSymbol("Wasm")
	bts := xdr.ScBytes(h[:])
	vec := xdr.ScVec([]xdr.ScVal{
		{Type: xdr.ScValTypeScvSymbol, Sym: &sym},
		{Type: xdr.ScValTypeScvBytes, Bytes: &bts},
	})
	vecPtr := &vec
	return xdr.ScVal{Type: xdr.ScValTypeScvVec, Vec: &vecPtr}
}

// ExternalRefScVal encodes an ExternalRef executable: vec
// [Symbol("ExternalRef"), map{owner: Address, tag: String}].
func ExternalRefScVal(ownerContractID string, tag string) xdr.ScVal {
	cid, _ := parseContractID(ownerContractID)
	sym := xdr.ScSymbol("ExternalRef")
	keyOwner := xdr.ScSymbol("owner")
	keyTag := xdr.ScSymbol("tag")
	ownerVal := xdr.ScVal{
		Type: xdr.ScValTypeScvAddress,
		Address: &xdr.ScAddress{
			Type:       xdr.ScAddressTypeScAddressTypeContract,
			ContractId: &cid,
		},
	}
	tagStr := xdr.ScString(tag)
	tagVal := xdr.ScVal{Type: xdr.ScValTypeScvString, Str: &tagStr}
	m := xdr.ScMap([]xdr.ScMapEntry{
		{Key: xdr.ScVal{Type: xdr.ScValTypeScvSymbol, Sym: &keyOwner}, Val: ownerVal},
		{Key: xdr.ScVal{Type: xdr.ScValTypeScvSymbol, Sym: &keyTag}, Val: tagVal},
	})
	mPtr := &m
	payload := xdr.ScVal{Type: xdr.ScValTypeScvMap, Map: &mPtr}
	vec := xdr.ScVec([]xdr.ScVal{
		{Type: xdr.ScValTypeScvSymbol, Sym: &sym},
		payload,
	})
	vecPtr := &vec
	return xdr.ScVal{Type: xdr.ScValTypeScvVec, Vec: &vecPtr}
}

// StellarAssetScVal encodes the stellar-asset executable
// (unit variant: vec [Symbol("StellarAsset")]).
func StellarAssetScVal() xdr.ScVal {
	sym := xdr.ScSymbol("StellarAsset")
	vec := xdr.ScVec([]xdr.ScVal{{Type: xdr.ScValTypeScvSymbol, Sym: &sym}})
	vecPtr := &vec
	return xdr.ScVal{Type: xdr.ScValTypeScvVec, Vec: &vecPtr}
}

// Hash decodes a 32-byte hash from hex.
func Hash(hashHex string) xdr.Hash {
	var h xdr.Hash
	raw, _ := hex.DecodeString(hashHex)
	copy(h[:], raw)
	return h
}

func hashPtr(hashHex string) *xdr.Hash {
	h := Hash(hashHex)
	return &h
}

// Wasm1 / Wasm2 / Wasm3 are stable fake hashes for tests.
const (
	Wasm1 = "1111111111111111111111111111111111111111111111111111111111111111"
	Wasm2 = "2222222222222222222222222222222222222222222222222222222222222222"
	Wasm3 = "3333333333333333333333333333333333333333333333333333333333333333"
)
