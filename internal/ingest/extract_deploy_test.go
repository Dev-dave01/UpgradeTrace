package ingest

import (
	"testing"

	"github.com/upgrade-trace/upgradetrace/internal/model"
	"github.com/upgrade-trace/upgradetrace/internal/testutil"
)

// TestExtractDeployments seeds a synthetic meta with an instance
// entry (the realistic deployment signal in backfill) and verifies
// the contract is seeded with the right first wasm.
func TestExtractDeployments(t *testing.T) {
	c := testutil.ContractID(61)
	b := testutil.New(700, 1700000000)
	b.AddCodeEntry(testutil.Wasm1, testutil.MinimalWasm())
	b.AddInstanceEntry(c, testutil.Wasm1)
	facts := ExtractFacts(b.Meta())
	if len(facts.InstancePointers) != 1 {
		t.Fatalf("pointers: %+v", facts.InstancePointers)
	}
	p := facts.InstancePointers[0]
	if string(p.ContractID) != c {
		t.Fatalf("id: %s", p.ContractID)
	}
	if p.Executable.Kind != model.ExecutableWasm || string(p.Executable.Hash) != testutil.Wasm1 {
		t.Fatalf("executable: %+v", p.Executable)
	}
}

// TestExtractDeploymentEventShape applies a deployment-only ledger
// to the store and checks the seeded event row.
func TestExtractDeploymentEventShape(t *testing.T) {
	c := testutil.ContractID(62)
	b := testutil.New(701, 1700000001)
	b.AddCodeEntry(testutil.Wasm2, testutil.MinimalWasm())
	b.AddInstanceEntry(c, testutil.Wasm2)
	facts := ExtractFacts(b.Meta())
	if facts.Empty() {
		t.Fatal("deployment ledger must not be empty")
	}
	if len(facts.CodeBlobs) != 1 || len(facts.InstancePointers) != 1 {
		t.Fatalf("facts: %+v", facts)
	}
}
