package model

import "testing"

func TestWasmHashValidation(t *testing.T) {
	if WasmHash("ab").IsZero() {
		t.Fatal("short hash is not zero-length but is not valid either; IsZero only means unset")
	}
	if !WasmHash("").IsZero() {
		t.Fatal("empty hash must be zero")
	}
	if WasmHash("ABC").IsValid() {
		t.Fatal("uppercase must not validate")
	}
	if !WasmHash("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef").IsValid() {
		t.Fatal("valid hash rejected")
	}
	if WasmHash("z123").IsValid() {
		t.Fatal("non-hex rejected")
	}
}

func TestContractIDValidation(t *testing.T) {
	if ContractID("CABC").IsValid() {
		t.Fatal("short id must not validate")
	}
	long := "C" + repeat("ABCDEFGHJKLMNPQRSTUVWXYZ234567", 55)
	if !ContractID(long).IsValid() {
		t.Fatalf("valid-looking strkey rejected (len %d)", len(long))
	}
	if ContractID("A" + repeat("ABCDEFGHJKLMNPQRSTUVWXYZ234567", 55)).IsValid() {
		t.Fatal("must start with C")
	}
}

func repeat(s string, n int) string {
	out := ""
	for len(out) < n {
		out += s
	}
	return out[:n]
}

func TestUpgradeEventPredicates(t *testing.T) {
	deploy := UpgradeEvent{IsDeployment: true, NewWasmHash: "x"}
	if deploy.IsWasmSwap() {
		t.Fatal("deployment is not a wasm swap")
	}
	swap := UpgradeEvent{OldWasmHash: "a", NewWasmHash: "b"}
	if !swap.IsWasmSwap() {
		t.Fatal("a→b should be a swap")
	}
}
