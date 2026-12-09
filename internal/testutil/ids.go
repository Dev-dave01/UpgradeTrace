package testutil

import (
	"github.com/stellar/go-stellar-sdk/strkey"
	"github.com/stellar/go-stellar-sdk/xdr"
)

// ContractID builds a deterministic "C..." strkey from a seed byte,
// so tests don't hard-code addresses.
func ContractID(seed byte) string {
	var b [32]byte
	for i := range b {
		b[i] = seed + byte(i)
	}
	s, err := strkey.Encode(strkey.VersionByteContract, b[:])
	if err != nil {
		return ""
	}
	return s
}

// ContractID32 decodes a strkey back to its 32-byte form.
func ContractID32(id string) xdr.ContractId {
	var out xdr.ContractId
	raw, err := strkey.Decode(strkey.VersionByteContract, id)
	if err == nil && len(raw) == 32 {
		copy(out[:], raw)
	}
	return out
}

// ContractIDs builds n distinct contract IDs.
func ContractIDs(n int) []string {
	out := make([]string, n)
	for i := 0; i < n; i++ {
		out[i] = ContractID(byte(i + 1))
	}
	return out
}
