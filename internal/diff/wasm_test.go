package diff

import (
	"bytes"
	"testing"
)

// minimal valid wasm: magic+version, one custom section
// "hello" with data "world".
func buildWasm(name, data string) []byte {
	var buf bytes.Buffer
	buf.Write([]byte("\x00asm\x01\x00\x00\x00"))
	// custom section
	body := append([]byte{byte(len(name))}, []byte(name)...)
	body = append(body, []byte(data)...)
	buf.WriteByte(0) // section id: custom
	// LEB128 length of body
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

func TestParseWasmSections(t *testing.T) {
	secs, err := ParseWasmSections(buildWasm("hello", "world"))
	if err != nil {
		t.Fatal(err)
	}
	if len(secs) != 1 || secs[0].ID != 0 || secs[0].Name != "hello" {
		t.Fatalf("secs: %+v", secs)
	}
	if string(secs[0].Data) != "world" {
		t.Fatalf("data: %q", secs[0].Data)
	}
}

func TestParseWasmRejectsGarbage(t *testing.T) {
	if _, err := ParseWasmSections([]byte("notwasm")); err == nil {
		t.Fatal("expected error for missing magic")
	}
	if _, err := ParseWasmSections(nil); err == nil {
		t.Fatal("expected error for empty input")
	}
}

func TestCustomSectionNotFound(t *testing.T) {
	if _, err := CustomSection(buildWasm("hello", "world"), "other"); err == nil {
		t.Fatal("expected not-found error")
	}
	data, err := CustomSection(buildWasm("hello", "world"), "hello")
	if err != nil || string(data) != "world" {
		t.Fatalf("data=%q err=%v", data, err)
	}
}
