// Package diff reads the contractspecv0 custom section out of
// Soroban WASM blobs and computes structural interface diffs
// between two versions of a contract.
package diff

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// ErrNoSpec is returned when a WASM has no contractspecv0 section.
var ErrNoSpec = errors.New("no contractspecv0 custom section")

// Section is one parsed WASM section.
type Section struct {
	ID   byte
	Name string
	Data []byte
}

// ParseWasmSections walks a WASM binary and returns every section.
// It validates the header and section framing only — it does not
// validate section contents.
func ParseWasmSections(wasm []byte) ([]Section, error) {
	if len(wasm) < 8 {
		return nil, fmt.Errorf("wasm too short: %d bytes", len(wasm))
	}
	if string(wasm[:4]) != "\x00asm" {
		return nil, errors.New("missing wasm magic")
	}
	if binary.LittleEndian.Uint32(wasm[4:8]) != 1 {
		return nil, errors.New("unsupported wasm version")
	}
	var out []Section
	pos := 8
	for pos < len(wasm) {
		id := wasm[pos]
		pos++
		size, n, err := readULEB(wasm, pos)
		if err != nil {
			return nil, err
		}
		pos += n
		if pos+int(size) > len(wasm) {
			return nil, fmt.Errorf("section %d overruns file", id)
		}
		body := wasm[pos : pos+int(size)]
		sec := Section{ID: id, Data: body}
		if id == 0 { // custom section: name is length-prefixed UTF-8
			nameLen, n, err := readULEB(body, 0)
			if err == nil && n+int(nameLen) <= len(body) {
				sec.Name = string(body[n : n+int(nameLen)])
				sec.Data = body[n+int(nameLen):]
			}
		}
		out = append(out, sec)
		pos += int(size)
	}
	return out, nil
}

// CustomSection returns the named custom section, or
// ErrNoSpec-style not-found error.
func CustomSection(wasm []byte, name string) ([]byte, error) {
	secs, err := ParseWasmSections(wasm)
	if err != nil {
		return nil, err
	}
	for _, s := range secs {
		if s.ID == 0 && s.Name == name {
			return s.Data, nil
		}
	}
	return nil, fmt.Errorf("custom section %q not found", name)
}

func readULEB(b []byte, pos int) (uint64, int, error) {
	var result uint64
	var shift uint
	for i := 0; pos+i < len(b) && i < 5; i++ {
		byte := b[pos+i]
		result |= uint64(byte&0x7f) << shift
		if byte&0x80 == 0 {
			return result, i + 1, nil
		}
		shift += 7
	}
	return 0, 0, errors.New("bad ULEB128")
}
