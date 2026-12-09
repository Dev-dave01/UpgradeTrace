package mem

import (
	"context"
	"testing"

	"github.com/upgrade-trace/upgradetrace/internal/ingest"
	"github.com/upgrade-trace/upgradetrace/internal/model"
	"github.com/upgrade-trace/upgradetrace/internal/testutil"
)

func TestMemStoreApplyAndHistory(t *testing.T) {
	s := Open()
	contract := testutil.ContractID(41)
	b1 := testutil.New(500, 1700000000)
	b1.AddCodeEntry(testutil.Wasm1, testutil.MinimalWasm())
	b1.AddInstanceEntry(contract, testutil.Wasm1)
	if n, _ := s.ApplyFacts(context.Background(), ingest.ExtractFacts(b1.Meta())); n != 1 {
		t.Fatalf("deploy: %d", n)
	}
	b2 := testutil.New(505, 1700000500)
	b2.AddCodeEntry(testutil.Wasm2, testutil.MinimalWasm())
	b2.AddUpgradeEvent(contract, testutil.Wasm1, testutil.Wasm2)
	if n, _ := s.ApplyFacts(context.Background(), ingest.ExtractFacts(b2.Meta())); n != 1 {
		t.Fatalf("upgrade: %d", n)
	}
	// Idempotency.
	if n, _ := s.ApplyFacts(context.Background(), ingest.ExtractFacts(b2.Meta())); n != 0 {
		t.Fatalf("replay: %d", n)
	}

	hist, _ := s.History(context.Background(), model.ContractID(contract))
	if len(hist) != 2 || !hist[0].IsDeployment {
		t.Fatalf("history: %+v", hist)
	}
	adopters, _ := s.Adopters(context.Background(), model.WasmHash(testutil.Wasm2), 0)
	if len(adopters) != 1 || string(adopters[0].ContractID) != contract {
		t.Fatalf("adopters: %+v", adopters)
	}
	at, _ := s.Adopters(context.Background(), model.WasmHash(testutil.Wasm1), 502)
	if len(at) != 1 {
		t.Fatalf("historical: %+v", at)
	}
	c, _ := s.ContractsCount(context.Background())
	if c != 1 {
		t.Fatalf("contracts: %d", c)
	}
	w, _ := s.WasmCount(context.Background())
	if w != 2 {
		t.Fatalf("wasm: %d", w)
	}
	latest, _ := s.LatestLedger(context.Background())
	if latest != 505 {
		t.Fatalf("latest: %d", latest)
	}
}
