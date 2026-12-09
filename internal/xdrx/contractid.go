package xdrx

import (
	"fmt"

	"github.com/stellar/go-stellar-sdk/strkey"
	"github.com/stellar/go-stellar-sdk/xdr"
)

// ContractIDString renders a contract ID hash as its "C..." strkey.
func ContractIDString(id xdr.ContractId) string {
	s, err := strkey.Encode(strkey.VersionByteContract, id[:])
	if err != nil {
		// A 32-byte buffer always encodes; this is unreachable.
		return ""
	}
	return s
}

// ParseContractID parses a "C..." strkey back into a 32-byte ID.
func ParseContractID(s string) (xdr.ContractId, error) {
	raw, err := strkey.Decode(strkey.VersionByteContract, s)
	if err != nil {
		return xdr.ContractId{}, fmt.Errorf("invalid contract id %q: %w", s, err)
	}
	if len(raw) != 32 {
		return xdr.ContractId{}, fmt.Errorf("contract id %q decoded to %d bytes, want 32", s, len(raw))
	}
	var id xdr.ContractId
	copy(id[:], raw)
	return id, nil
}

