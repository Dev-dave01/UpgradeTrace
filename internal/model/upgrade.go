package model

// UpgradeEvent is one recorded executable swap for a contract.
// A first deployment is represented with OldWasmHash == "" and
// IsDeployment == true, so the history timeline has a row for the
// initial WASM too.
type UpgradeEvent struct {
	ID              int64         `json:"id"`
	ContractID      ContractID    `json:"contract_id"`
	LedgerSeq       int64         `json:"ledger_seq"`
	LedgerCloseUnix int64         `json:"ledger_close_unix"`
	TxHash          string        `json:"tx_hash"`
	OldWasmHash     WasmHash      `json:"old_wasm_hash,omitempty"`
	NewWasmHash     WasmHash      `json:"new_wasm_hash"`
	NewExecutable   ExecutableRef `json:"new_executable"`
	OldExecutable   ExecutableRef `json:"old_executable"`
	IsDeployment    bool          `json:"is_deployment"`
	// InterfaceDiff is computed asynchronously by the diff worker;
	// nil until then.
	InterfaceDiff *InterfaceDiff `json:"interface_diff,omitempty"`
}

// InterfaceDiff is the structural diff between two WASM interfaces.
type InterfaceDiff struct {
	// Available is false when either side lacks a parsable
	// contractspecv0 section. In that case no function comparison
	// was possible.
	Available bool `json:"available"`
	// UnavailableReason explains why no diff could be produced.
	UnavailableReason string            `json:"unavailable_reason,omitempty"`
	Added             []FunctionSpec    `json:"added,omitempty"`
	Removed           []FunctionSpec    `json:"removed,omitempty"`
	Changed           []SignatureChange `json:"changed,omitempty"`
}

// SignatureChange is a function whose signature (inputs or outputs)
// differs between the two WASM versions.
type SignatureChange struct {
	Name string       `json:"name"`
	Old  FunctionSpec `json:"old"`
	New  FunctionSpec `json:"new"`
}

// Adopter is a contract currently (or at a point in time) running a
// given WASM hash.
type Adopter struct {
	ContractID  ContractID `json:"contract_id"`
	SinceLedger int64      `json:"since_ledger"`
	// LastUpgradeID points at the upgrade event that moved this
	// contract onto the hash; 0 for the initial deployment.
	LastUpgradeID int64 `json:"last_upgrade_id"`
}

// Health is the operational status payload for /v1/health.
type Health struct {
	Network              string `json:"network"`
	LatestIngestedLedger int64  `json:"latest_ingested_ledger"`
	NetworkLatestLedger  int64  `json:"network_latest_ledger"`
	LedgersBehind        int64  `json:"ledgers_behind"`
	BackfillRunning      bool   `json:"backfill_running"`
	BackfillTargetLedger int64  `json:"backfill_target_ledger"`
	BackfillCursorLedger int64  `json:"backfill_cursor_ledger"`
	Version              string `json:"version"`
}
