package api

import (
	"net/http"

	"github.com/upgrade-trace/upgradetrace/internal/model"
)

// validateWasmHash rejects malformed wasm hashes before they hit
// the store. A hash is 64 lowercase hex characters.
func validateWasmHash(w http.ResponseWriter, hash model.WasmHash) bool {
	if !model.WasmHash(hash).IsValid() {
		writeError(w, http.StatusBadRequest, "wasm hash must be 64 lowercase hex characters")
		return false
	}
	return true
}

// validateContractID rejects malformed contract strkeys (C + 55
// base32 chars).
func validateContractID(w http.ResponseWriter, id model.ContractID) bool {
	if !model.ContractID(id).IsValid() {
		writeError(w, http.StatusBadRequest, "contract id must be a valid C... strkey")
		return false
	}
	return true
}
