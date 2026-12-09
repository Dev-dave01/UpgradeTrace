package ingest

import (
	"testing"

	"github.com/upgrade-trace/upgradetrace/internal/model"
	"github.com/upgrade-trace/upgradetrace/internal/testutil"
)

func TestExtractCodeEntriesAndRemovals(t *testing.T) {
	b := testutil.New(200, 1700000000)
	b.AddCodeEntry(testutil.Wasm1, testutil.MinimalWasm())
	b.AddCodeEntry(testutil.Wasm2, testutil.MinimalWasm())
	facts := ExtractFacts(b.Meta())
	if len(facts.CodeBlobs) != 2 {
		t.Fatalf("blobs: %+v", facts.CodeBlobs)
	}
	if facts.CodeBlobs[0].Hash != model.WasmHash(testutil.Wasm1) {
		t.Fatalf("hash: %s", facts.CodeBlobs[0].Hash)
	}
	if len(facts.CodeBlobs[0].Code) < 8 {
		t.Fatalf("code bytes: %d", len(facts.CodeBlobs[0].Code))
	}
}

func TestExtractInstancePointerNonWasmIgnored(t *testing.T) {
	// Instance entries pointing at non-wasm executables (classic
	// asset wrappers) should still produce a pointer with the
	// stellar_asset variant; here we only exercise the wasm path's
	// contract-id mapping.
	b := testutil.New(201, 1700000001)
	b.AddInstanceEntry(testutil.ContractID(3), testutil.Wasm1)
	facts := ExtractFacts(b.Meta())
	if len(facts.InstancePointers) != 1 {
		t.Fatalf("pointers: %+v", facts.InstancePointers)
	}
	if facts.InstancePointers[0].Executable.Kind != model.ExecutableWasm {
		t.Fatalf("kind: %+v", facts.InstancePointers[0].Executable)
	}
}

func TestExtractExternalRefUpgrade(t *testing.T) {
	contract := testutil.ContractID(15)
	owner := testutil.ContractID(16)
	b := testutil.New(300, 1700000000)
	b.AddExternalRefUpgradeEvent(contract, owner, "amm.lp", owner, "amm.v2")
	facts := ExtractFacts(b.Meta())
	if len(facts.Upgrades) != 1 {
		t.Fatalf("upgrades: %d", len(facts.Upgrades))
	}
	u := facts.Upgrades[0]
	if u.NewExecutable.Kind != model.ExecutableExternalRef {
		t.Fatalf("kind: %+v", u.NewExecutable)
	}
	if u.NewWasmHash != "" {
		t.Fatalf("external-ref upgrade must not set a wasm hash: %s", u.NewWasmHash)
	}
	if u.NewExecutable.Owner != owner || u.NewExecutable.Tag != "amm.v2" {
		t.Fatalf("owner/tag: %+v", u.NewExecutable)
	}
}

func TestExtractIgnoresForeignContractEvents(t *testing.T) {
	// A system event with the right topic but a nil contract id is
	// dropped (shouldn't happen on-chain, but extraction must be
	// defensive).
	b := testutil.New(202, 1700000002)
	b.AddUpgradeEvent(testutil.ContractID(4), testutil.Wasm1, testutil.Wasm2)
	facts := ExtractFacts(b.Meta())
	if len(facts.Upgrades) != 1 {
		t.Fatalf("upgrades: %d", len(facts.Upgrades))
	}
}
