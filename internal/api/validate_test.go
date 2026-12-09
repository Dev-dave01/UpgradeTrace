package api

import (
	"net/http/httptest"
	"testing"

	"github.com/upgrade-trace/upgradetrace/internal/model"
)

func TestValidateWasmHash(t *testing.T) {
	w := httptest.NewRecorder()
	if validateWasmHash(w, "zz") {
		t.Fatal("bad hash passed validation")
	}
	if w.Code != 400 {
		t.Fatalf("code: %d", w.Code)
	}
	w = httptest.NewRecorder()
	if !validateWasmHash(w, model.WasmHash("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")) {
		t.Fatal("good hash rejected")
	}
}

func TestValidateContractID(t *testing.T) {
	w := httptest.NewRecorder()
	if validateContractID(w, model.ContractID("nope")) {
		t.Fatal("bad id passed")
	}
	if w.Code != 400 {
		t.Fatalf("code: %d", w.Code)
	}
}
