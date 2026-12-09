package model

import "regexp"

var (
	wasmHashRe = regexp.MustCompile(`^[0-9a-f]{64}$`)
	contractRe = regexp.MustCompile(`^C[A-Z2-7]{55}$`)
	txHashRe   = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// IsValid reports whether the hash is 64 lowercase hex chars.
func (h WasmHash) IsValid() bool { return wasmHashRe.MatchString(string(h)) }

// IsZero reports whether the hash is unset.
func (h WasmHash) IsZero() bool { return h == "" }

// IsValid reports whether the ID is a plausible C-strkey.
func (c ContractID) IsValid() bool { return contractRe.MatchString(string(c)) }

// IsValidTxHash reports whether s is a 64-hex transaction hash.
func IsValidTxHash(s string) bool { return txHashRe.MatchString(s) }

// IsWasmSwap reports whether the event actually moved a wasm
// pointer (deployments and external-ref swaps are not wasm swaps).
func (e UpgradeEvent) IsWasmSwap() bool {
	return e.NewWasmHash != "" && !e.IsDeployment
}
