package xdrx

import (
	"encoding/hex"

	"github.com/stellar/go-stellar-sdk/xdr"

	"github.com/upgrade-trace/upgradetrace/internal/model"
)

// Legacy contract-type case numbers (Wasm=0, StellarAsset=1) from
// the pre-protocol-23 host encoding, kept for ledger replay.
const (
	executableCaseWasm         uint32 = 0
	executableCaseStellarAsset uint32 = 1
)

// ExecutableFromScVal decodes an old/new_executable event topic.
//
// The host encodes the ContractExecutable contract-type enum as a
// Soroban enum: an ScVal vec whose first element is the variant
// name as a Symbol and whose second element (when the variant has
// a payload) is the payload:
//
//	Wasm(BytesN<32>)   → vec [Symbol("Wasm"), ScvBytes(32)]
//	StellarAsset       → vec [Symbol("StellarAsset")]
//	ExternalRef{owner, tag} → vec [Symbol("ExternalRef"), ScvMap]
//
// Verified against live testnet executable_update events
// (Dec 2026) and rs-soroban-env's contract-type encoding.
// Decoding is defensive: unknown shapes become
// model.ExecutableUnknown, never an error, so a future variant
// still produces a recorded event.
func ExecutableFromScVal(v xdr.ScVal) (model.ExecutableRef, error) {
	if v.U32 != nil {
		return refFromLegacyCase(uint32(*v.U32)), nil
	}
	if v.Vec != nil && *v.Vec != nil {
		vec := *(*xdr.ScVec)(*v.Vec)
		if len(vec) >= 1 && vec[0].Sym != nil {
			return refFromVariant(vec), nil
		}
	}
	return model.ExecutableRef{Kind: model.ExecutableUnknown, Variant: "unrecognized"}, nil
}

// refFromVariant maps the vec [Symbol(variant), payload] encoding.
func refFromVariant(vec xdr.ScVec) model.ExecutableRef {
	switch string(*vec[0].Sym) {
	case "Wasm":
		if len(vec) < 2 || vec[1].Bytes == nil {
			return model.ExecutableRef{Kind: model.ExecutableUnknown, Variant: "wasm_without_hash"}
		}
		b := []byte(*vec[1].Bytes)
		if len(b) != 32 {
			return model.ExecutableRef{Kind: model.ExecutableUnknown, Variant: "wasm_bad_hash_length"}
		}
		return model.ExecutableRef{
			Kind: model.ExecutableWasm,
			Hash: model.WasmHash(hex.EncodeToString(b)),
		}
	case "StellarAsset":
		return model.ExecutableRef{Kind: model.ExecutableStellarAsset, Variant: "stellar_asset"}
	case "ExternalRef":
		ref := model.ExecutableRef{Kind: model.ExecutableExternalRef, Variant: "external_ref"}
		if len(vec) >= 2 && vec[1].Map != nil {
			m := *(*xdr.ScMap)(*vec[1].Map)
			for _, entry := range m {
				if entry.Key.Sym == nil {
					continue
				}
				switch string(*entry.Key.Sym) {
				case "owner":
					ref.Owner = scAddressString(entry.Val)
				case "tag":
					if entry.Val.Str != nil {
						ref.Tag = string(*entry.Val.Str)
					}
				}
			}
		}
		return ref
	default:
		return model.ExecutableRef{Kind: model.ExecutableUnknown, Variant: "future_variant"}
	}
}

// scAddressString renders an ScVal address (contract or account)
// as its string form.
func scAddressString(v xdr.ScVal) string {
	if v.Address == nil {
		return ""
	}
	addr := *v.Address
	if addr.Type == xdr.ScAddressTypeScAddressTypeContract && addr.ContractId != nil {
		return ContractIDString(*addr.ContractId)
	}
	return ""
}

// refFromLegacyCase maps the older numeric-case encoding
// (Wasm=0, StellarAsset=1) kept for replaying pre-protocol-23
// ledgers where the host emitted u32 cases.
func refFromLegacyCase(c uint32) model.ExecutableRef {
	switch c {
	case 0:
		return model.ExecutableRef{Kind: model.ExecutableUnknown, Variant: "wasm_without_hash"}
	case 1:
		return model.ExecutableRef{Kind: model.ExecutableStellarAsset, Variant: "stellar_asset"}
	default:
		return model.ExecutableRef{Kind: model.ExecutableUnknown, Variant: "legacy_unknown"}
	}
}

// ExecutableFromXDR decodes the on-ledger ContractExecutable union.
func ExecutableFromXDR(e xdr.ContractExecutable) model.ExecutableRef {
	switch e.Type {
	case xdr.ContractExecutableTypeContractExecutableWasm:
		if e.WasmHash == nil {
			return model.ExecutableRef{Kind: model.ExecutableUnknown, Variant: "wasm_nil"}
		}
		return model.ExecutableRef{
			Kind: model.ExecutableWasm,
			Hash: model.WasmHash(HashHex(*e.WasmHash)),
		}
	case xdr.ContractExecutableTypeContractExecutableStellarAsset:
		return model.ExecutableRef{Kind: model.ExecutableStellarAsset, Variant: "stellar_asset"}
	case xdr.ContractExecutableTypeContractExecutableExternalRef:
		ref := model.ExecutableRef{Kind: model.ExecutableExternalRef, Variant: "external_ref"}
		if e.ExternalRef != nil {
			if e.ExternalRef.ExecutableOwner.Type == xdr.ScAddressTypeScAddressTypeContract &&
				e.ExternalRef.ExecutableOwner.ContractId != nil {
				ref.Owner = ContractIDString(*e.ExternalRef.ExecutableOwner.ContractId)
			}
			ref.Tag = string(e.ExternalRef.Tag)
		}
		return ref
	}
	return model.ExecutableRef{Kind: model.ExecutableUnknown, Variant: "unknown_type"}
}

// HashHex renders a 32-byte hash as lowercase hex.
func HashHex(h xdr.Hash) string {
	return hex.EncodeToString(h[:])
}
