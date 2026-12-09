package testutil

import (
	"bytes"
)

// MinimalWasm returns the smallest plausible wasm: header plus a
// custom "contractenvmetav0" section. Used for blob size/dedup
// tests; spec-bearing wams are built per-test in the diff package.
func MinimalWasm() []byte {
	return buildMinimalWasm("contractenvmetav0", "test")
}

func buildMinimalWasm(name, data string) []byte {
	var buf bytes.Buffer
	buf.Write([]byte("\x00asm\x01\x00\x00\x00"))
	body := append([]byte{byte(len(name))}, []byte(name)...)
	body = append(body, []byte(data)...)
	buf.WriteByte(0)
	n := len(body)
	for {
		b := byte(n & 0x7f)
		n >>= 7
		if n != 0 {
			buf.WriteByte(b | 0x80)
		} else {
			buf.WriteByte(b)
			break
		}
	}
	buf.Write(body)
	return buf.Bytes()
}
