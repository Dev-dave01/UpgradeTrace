package diff

import (
	"bytes"
	"testing"

	"github.com/stellar/go-stellar-sdk/xdr"

	"github.com/upgrade-trace/upgradetrace/internal/model"
)

func specEntry(name string, inputs []xdr.ScSpecFunctionInputV0, outputs []xdr.ScSpecTypeDef) xdr.ScSpecEntry {
	return xdr.ScSpecEntry{
		Kind: xdr.ScSpecEntryKindScSpecEntryFunctionV0,
		FunctionV0: &xdr.ScSpecFunctionV0{
			Name:    xdr.ScSymbol(name),
			Inputs:  inputs,
			Outputs: outputs,
		},
	}
}

func u32() xdr.ScSpecTypeDef {
	return xdr.ScSpecTypeDef{Type: xdr.ScSpecTypeScSpecTypeU32}
}

func sym() xdr.ScSpecTypeDef {
	return xdr.ScSpecTypeDef{Type: xdr.ScSpecTypeScSpecTypeSymbol}
}

func vecOf(inner xdr.ScSpecTypeDef) xdr.ScSpecTypeDef {
	return xdr.ScSpecTypeDef{
		Type: xdr.ScSpecTypeScSpecTypeVec,
		Vec:  &xdr.ScSpecTypeVec{ElementType: inner},
	}
}

func encodeEntry(e xdr.ScSpecEntry) []byte {
	var buf bytes.Buffer
	if _, err := xdr.Marshal(&buf, &e); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func buildSpecWasm(entries ...xdr.ScSpecEntry) []byte {
	var payload []byte
	for _, e := range entries {
		payload = append(payload, encodeEntry(e)...)
	}
	return buildWasm(SpecSectionName, string(payload))
}

func TestExtractSpec(t *testing.T) {
	add := specEntry("add", []xdr.ScSpecFunctionInputV0{
		{Name: "a", Type: u32()},
		{Name: "b", Type: u32()},
	}, []xdr.ScSpecTypeDef{u32()})
	get := specEntry("get", []xdr.ScSpecFunctionInputV0{
		{Name: "key", Type: sym()},
	}, []xdr.ScSpecTypeDef{vecOf(u32())})

	wasm := buildSpecWasm(add, get)
	fns, ok, reason := ExtractSpec(wasm)
	if !ok {
		t.Fatalf("not ok: %s", reason)
	}
	if len(fns) != 2 {
		t.Fatalf("fns: %+v", fns)
	}
	if fns[0].Name != "add" || len(fns[0].Inputs) != 2 || fns[0].Inputs[0].Type != "u32" {
		t.Fatalf("add: %+v", fns[0])
	}
	if fns[1].Outputs[0] != "Vec<u32>" {
		t.Fatalf("get outputs: %+v", fns[1].Outputs)
	}
}

func TestExtractSpecMissingSection(t *testing.T) {
	fns, ok, reason := ExtractSpec(buildWasm("other", "x"))
	if ok || fns != nil {
		t.Fatalf("expected unavailable, got %+v", fns)
	}
	if reason == "" {
		t.Fatal("expected a reason")
	}
}

func TestRenderType(t *testing.T) {
	cases := map[string]xdr.ScSpecTypeDef{
		"u32":      u32(),
		"Symbol":   sym(),
		"Vec<u32>": vecOf(u32()),
	}
	for want, td := range cases {
		if got := RenderType(td); got != want {
			t.Errorf("RenderType(%d) = %s, want %s", td.Type, got, want)
		}
	}
}

func TestCompare(t *testing.T) {
	oldSpec := []model.FunctionSpec{
		{Name: "add", Inputs: []model.Param{{Name: "a", Type: "u32"}, {Name: "b", Type: "u32"}}, Outputs: []string{"u32"}},
		{Name: "remove_me", Inputs: nil},
	}
	newSpec := []model.FunctionSpec{
		{Name: "add", Inputs: []model.Param{{Name: "a", Type: "u32"}, {Name: "b", Type: "i32"}}, Outputs: []string{"u32"}},
		{Name: "new_fn", Inputs: nil},
	}
	d := Compare(oldSpec, newSpec)
	if !d.Available {
		t.Fatal("diff should be available")
	}
	if len(d.Added) != 1 || d.Added[0].Name != "new_fn" {
		t.Fatalf("added: %+v", d.Added)
	}
	if len(d.Removed) != 1 || d.Removed[0].Name != "remove_me" {
		t.Fatalf("removed: %+v", d.Removed)
	}
	if len(d.Changed) != 1 || d.Changed[0].Name != "add" {
		t.Fatalf("changed: %+v", d.Changed)
	}
}

func TestMissingDiff(t *testing.T) {
	d := MissingDiff("no spec")
	if d.Available || d.UnavailableReason != "no spec" {
		t.Fatalf("d: %+v", d)
	}
}
