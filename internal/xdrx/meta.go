// Package xdrx contains helpers for decoding the pieces of Stellar
// ledger metadata UpgradeTrace cares about: contract executables,
// executable_update system events, contract-code ledger entries, and
// contract instance pointers.
package xdrx

import (
	"encoding/base64"
	"fmt"

	"github.com/stellar/go-stellar-sdk/xdr"
)

// DecodeLedgerCloseMeta decodes a base64 XDR blob (as returned by
// getLedgers or stored in a SEP-54 data lake) into a LedgerCloseMeta.
func DecodeLedgerCloseMeta(b64 string) (xdr.LedgerCloseMeta, error) {
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return xdr.LedgerCloseMeta{}, fmt.Errorf("base64 decode: %w", err)
	}
	var meta xdr.LedgerCloseMeta
	if err := xdr.SafeUnmarshal(raw, &meta); err != nil {
		return xdr.LedgerCloseMeta{}, fmt.Errorf("xdr decode: %w", err)
	}
	return meta, nil
}

// MetaHeader returns the ledger header for any meta version.
func MetaHeader(meta xdr.LedgerCloseMeta) (xdr.LedgerHeader, error) {
	switch meta.V {
	case 0:
		if meta.V0 == nil {
			return xdr.LedgerHeader{}, fmt.Errorf("meta V0 arm is nil")
		}
		return meta.V0.LedgerHeader.Header, nil
	case 1:
		if meta.V1 == nil {
			return xdr.LedgerHeader{}, fmt.Errorf("meta V1 arm is nil")
		}
		return meta.V1.LedgerHeader.Header, nil
	case 2:
		if meta.V2 == nil {
			return xdr.LedgerHeader{}, fmt.Errorf("meta V2 arm is nil")
		}
		return meta.V2.LedgerHeader.Header, nil
	}
	return xdr.LedgerHeader{}, fmt.Errorf("unsupported LedgerCloseMeta version %d", meta.V)
}

// MetaLedgerSeq returns the sequence number of the closed ledger.
func MetaLedgerSeq(meta xdr.LedgerCloseMeta) (uint32, error) {
	h, err := MetaHeader(meta)
	if err != nil {
		return 0, err
	}
	return uint32(h.LedgerSeq), nil
}

// MetaCloseTime returns the ledger close time as a unix timestamp.
func MetaCloseTime(meta xdr.LedgerCloseMeta) (int64, error) {
	h, err := MetaHeader(meta)
	if err != nil {
		return 0, err
	}
	return int64(h.ScpValue.CloseTime), nil
}

// EncodeBase64 is used by tests to build fixtures.
func EncodeBase64(v interface{}) (string, error) {
	return xdr.MarshalBase64(v)
}

// EncodeLedgerEntryBase64 renders any XDR-encodable value as base64
// (used when building getLedgerEntries keys).
func EncodeLedgerEntryBase64(v interface{}) (string, error) {
	return xdr.MarshalBase64(v)
}
