// Package model defines the core domain types shared by the ingester,
// store, API, and CLI. Values here are the canonical in-memory
// representation; the store layer owns persistence mapping.
package model

// WasmHash identifies a WASM blob by its 32-byte SHA-256 hash,
// rendered as lowercase hex (64 characters).
type WasmHash string

// ContractID is a strkey-encoded Stellar contract address ("C...").
type ContractID string

// ExecutableRef is a decoded ContractExecutable:
// a WASM hash, the classic-asset bridge ("stellar_asset"), or an
// ExternalRef (owner contract + storage tag) introduced by
// protocol 23's shared-wasm support.
type ExecutableRef struct {
	Kind ExecutableKind `json:"kind"`
	// Hash is set when Kind == ExecutableWasm.
	Hash WasmHash `json:"hash,omitempty"`
	// Variant names the non-WASM executable (e.g. "stellar_asset").
	Variant string `json:"variant,omitempty"`
	// Owner / Tag identify an ExternalRef executable.
	Owner string `json:"owner,omitempty"`
	Tag   string `json:"tag,omitempty"`
}

type ExecutableKind string

const (
	ExecutableWasm         ExecutableKind = "wasm"
	ExecutableStellarAsset ExecutableKind = "stellar_asset"
	ExecutableExternalRef  ExecutableKind = "external_ref"
	ExecutableUnknown      ExecutableKind = "unknown"
)

// Contract is the current-state row for one contract.
type Contract struct {
	ContractID      ContractID `json:"contract_id"`
	CurrentWasmHash WasmHash   `json:"current_wasm_hash"`
	DeployedLedger  int64      `json:"deployed_ledger"`
	// LastUpgradedLedger is 0 if the contract never upgraded.
	LastUpgradedLedger int64 `json:"last_upgraded_ledger"`
	// Executable is the full current executable, which may be a
	// non-WASM variant (wrapping a classic asset).
	Executable ExecutableRef `json:"executable"`
}

// WasmBlob is one distinct WASM blob ever observed on-chain.
type WasmBlob struct {
	WasmHash        WasmHash `json:"wasm_hash"`
	SizeBytes       int      `json:"size_bytes"`
	HasContractSpec bool     `json:"has_contractspec"`
	FirstSeenLedger int64    `json:"first_seen_ledger"`
	// ExportedFns is decoded from the contractspecv0 section;
	// empty when the section is absent or unparsable.
	ExportedFns []FunctionSpec `json:"exported_fns,omitempty"`
}

// FunctionSpec is one exported function signature from contractspecv0.
type FunctionSpec struct {
	Name    string   `json:"name"`
	Doc     string   `json:"doc,omitempty"`
	Inputs  []Param  `json:"inputs,omitempty"`
	Outputs []string `json:"outputs,omitempty"`
}

// Param is one named function input with its rendered type.
type Param struct {
	Name string `json:"name"`
	Type string `json:"type"`
}
