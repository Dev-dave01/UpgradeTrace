package xdrx

import "encoding/hex"

// HexDecode decodes hex into dst. It errors on odd length or
// malformed input.
func HexDecode(s string, dst []byte) error {
	raw, err := hex.DecodeString(s)
	if err != nil {
		return err
	}
	copy(dst, raw)
	return nil
}
