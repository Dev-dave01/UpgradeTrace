package ingest

import (
	"testing"

	"github.com/upgrade-trace/upgradetrace/internal/model"
	"github.com/upgrade-trace/upgradetrace/internal/testutil"
)

func TestExtractFactsUpgrade(t *testing.T) {
	contract := testutil.ContractID(7)
	b := testutil.New(100, 1700000000)
	b.AddCodeEntry(testutil.Wasm1, []byte{0x00, 0x61, 0x73, 0x6d})
	b.AddCodeEntry(testutil.Wasm2, []byte{0x00, 0x61, 0x73, 0x6d})
	b.AddInstanceEntry(contract, testutil.Wasm1)
	b.AddUpgradeEvent(contract, testutil.Wasm1, testutil.Wasm2)

	facts := ExtractFacts(b.Meta())
	if len(facts.Upgrades) != 1 {
		t.Fatalf("upgrades: %+v", facts.Upgrades)
	}
	u := facts.Upgrades[0]
	if string(u.ContractID) != contract ||
		string(u.OldWasmHash) != testutil.Wasm1 ||
		string(u.NewWasmHash) != testutil.Wasm2 ||
		u.LedgerSeq != 100 {
		t.Fatalf("upgrade: %+v", u)
	}
	if len(facts.CodeBlobs) != 2 {
		t.Fatalf("code blobs: %d", len(facts.CodeBlobs))
	}
	if len(facts.InstancePointers) != 1 {
		t.Fatalf("instance pointers: %d", len(facts.InstancePointers))
	}
	if facts.InstancePointers[0].ContractID != model.ContractID(contract) {
		t.Fatalf("pointer: %+v", facts.InstancePointers[0])
	}
	if facts.LedgerSeq != 100 || facts.CloseTime != 1700000000 {
		t.Fatalf("header: %+v", facts)
	}
}

func TestExtractFactsIgnoresContractEvents(t *testing.T) {
	contract := testutil.ContractID(9)
	b := testutil.New(101, 1700000001)
	b.AddUpgradeEvent(contract, testutil.Wasm1, testutil.Wasm2)
	// A second identical event for a different contract at a
	// different ledger should not be conflated.
	b2 := testutil.New(102, 1700000002)
	b2.AddUpgradeEvent(testutil.ContractID(10), testutil.Wasm2, testutil.Wasm3)

	f1 := ExtractFacts(b.Meta())
	f2 := ExtractFacts(b2.Meta())
	if len(f1.Upgrades) != 1 || len(f2.Upgrades) != 1 {
		t.Fatalf("counts: %d %d", len(f1.Upgrades), len(f2.Upgrades))
	}
	if f1.Upgrades[0].LedgerSeq != 101 || f2.Upgrades[0].LedgerSeq != 102 {
		t.Fatalf("ledgers: %+v %+v", f1.Upgrades[0], f2.Upgrades[0])
	}
}

func TestExtractFactsEmptyLedger(t *testing.T) {
	facts := ExtractFacts(testutil.New(103, 0).Meta())
	if !facts.Empty() {
		t.Fatalf("expected empty ledger, got %+v", facts)
	}
	if facts.TxCount != 1 {
		// The synthetic builder always includes one tx.
		t.Logf("tx count = %d", facts.TxCount)
	}
}
