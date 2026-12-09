package sqlite

import (
	"context"
	"testing"

	"github.com/upgrade-trace/upgradetrace/internal/ingest"
	"github.com/upgrade-trace/upgradetrace/internal/model"
	"github.com/upgrade-trace/upgradetrace/internal/store"
	"github.com/upgrade-trace/upgradetrace/internal/testutil"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

// applyMeta is a shortcut: build a ledger, extract, apply.
func applyMeta(t *testing.T, s *Store, b *testutil.Builder) int {
	t.Helper()
	facts := ingest.ExtractFacts(b.Meta())
	n, err := s.ApplyFacts(context.Background(), facts)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestApplyAndHistory(t *testing.T) {
	s := testStore(t)
	contract := testutil.ContractID(7)

	// Ledger 100: deploy (instance entry on Wasm1) + wasm blobs.
	b1 := testutil.New(100, 1700000000)
	b1.AddCodeEntry(testutil.Wasm1, testutil.MinimalWasm())
	b1.AddInstanceEntry(contract, testutil.Wasm1)
	applyMeta(t, s, b1)

	// Ledger 105: upgrade to Wasm2.
	b2 := testutil.New(105, 1700000500)
	b2.AddCodeEntry(testutil.Wasm2, testutil.MinimalWasm())
	b2.AddInstanceEntry(contract, testutil.Wasm2)
	b2.AddUpgradeEvent(contract, testutil.Wasm1, testutil.Wasm2)
	if n := applyMeta(t, s, b2); n != 1 {
		t.Fatalf("expected 1 upgrade stored, got %d", n)
	}

	hist, err := s.History(context.Background(), model.ContractID(contract))
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 2 {
		t.Fatalf("history: %+v", hist)
	}
	if !hist[0].IsDeployment || hist[0].OldWasmHash != "" {
		t.Fatalf("first event should be the deployment: %+v", hist[0])
	}
	if string(hist[1].NewWasmHash) != testutil.Wasm2 ||
		string(hist[1].OldWasmHash) != testutil.Wasm1 {
		t.Fatalf("event: %+v", hist[1])
	}

	c, err := s.GetContract(context.Background(), model.ContractID(contract))
	if err != nil {
		t.Fatal(err)
	}
	if string(c.CurrentWasmHash) != testutil.Wasm2 {
		t.Fatalf("current: %+v", c)
	}
	if c.LastUpgradedLedger != 105 {
		t.Fatalf("last upgraded: %d", c.LastUpgradedLedger)
	}
}

func TestIdempotentApply(t *testing.T) {
	s := testStore(t)
	contract := testutil.ContractID(8)
	b := testutil.New(200, 1700000000)
	b.AddCodeEntry(testutil.Wasm1, testutil.MinimalWasm())
	b.AddUpgradeEvent(contract, testutil.Wasm1, testutil.Wasm2)
	if n := applyMeta(t, s, b); n != 1 {
		t.Fatalf("first apply: %d", n)
	}
	if n := applyMeta(t, s, b); n != 0 {
		t.Fatalf("second apply should be no-op, got %d", n)
	}
}

func TestAdopters(t *testing.T) {
	s := testStore(t)
	c1 := testutil.ContractID(11)
	c2 := testutil.ContractID(12)

	for i, c := range []string{c1, c2} {
		b := testutil.New(uint32(300+i), 1700000000)
		b.AddCodeEntry(testutil.Wasm1, testutil.MinimalWasm())
		b.AddInstanceEntry(c, testutil.Wasm1)
		applyMeta(t, s, b)
	}
	// c2 moves away.
	b := testutil.New(310, 1700000600)
	b.AddCodeEntry(testutil.Wasm3, testutil.MinimalWasm())
	b.AddInstanceEntry(c2, testutil.Wasm3)
	b.AddUpgradeEvent(c2, testutil.Wasm1, testutil.Wasm3)
	applyMeta(t, s, b)

	now, err := s.Adopters(context.Background(), model.WasmHash(testutil.Wasm1), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(now) != 1 || string(now[0].ContractID) != c1 {
		t.Fatalf("current adopters: %+v", now)
	}

	at305, err := s.Adopters(context.Background(), model.WasmHash(testutil.Wasm1), 305)
	if err != nil {
		t.Fatal(err)
	}
	if len(at305) != 2 {
		t.Fatalf("adopters at 305: %+v", at305)
	}
}

func TestWatchlistAndCursors(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()

	id, err := s.AddWatch(ctx, model.Watch{
		WatchType:  model.WatchTypeContract,
		WatchValue: testutil.ContractID(1),
		WebhookURL: "https://example.com/hook",
	})
	if err != nil || id == 0 {
		t.Fatalf("add watch: %d %v", id, err)
	}
	ws, err := s.ListWatches(ctx)
	if err != nil || len(ws) != 1 {
		t.Fatalf("list: %+v %v", ws, err)
	}
	if err := s.RemoveWatch(ctx, id); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveWatch(ctx, id); err != store.ErrNotFound {
		t.Fatalf("double remove: %v", err)
	}

	if err := s.SetCursor(ctx, "live", 42); err != nil {
		t.Fatal(err)
	}
	if v, _ := s.GetCursor(ctx, "live"); v != 42 {
		t.Fatalf("cursor: %d", v)
	}
	if v, _ := s.GetCursor(ctx, "nope"); v != 0 {
		t.Fatalf("missing cursor: %d", v)
	}
}

func TestUpgradesInLedgerAndMissingDiff(t *testing.T) {
	s := testStore(t)
	contract := testutil.ContractID(13)
	b := testutil.New(400, 1700000000)
	b.AddCodeEntry(testutil.Wasm1, testutil.MinimalWasm())
	b.AddCodeEntry(testutil.Wasm2, testutil.MinimalWasm())
	b.AddUpgradeEvent(contract, testutil.Wasm1, testutil.Wasm2)
	applyMeta(t, s, b)

	evs, err := s.UpgradesInLedger(context.Background(), 400)
	if err != nil || len(evs) != 1 {
		t.Fatalf("in ledger: %+v %v", evs, err)
	}
	pending, err := s.UpgradesMissingDiff(context.Background(), 10)
	if err != nil || len(pending) != 1 {
		t.Fatalf("pending: %+v %v", pending, err)
	}
	d := model.InterfaceDiff{Available: false, UnavailableReason: "test"}
	if err := s.SaveInterfaceDiff(context.Background(), evs[0].ID, d); err != nil {
		t.Fatal(err)
	}
	pending, _ = s.UpgradesMissingDiff(context.Background(), 10)
	if len(pending) != 0 {
		t.Fatalf("pending after save: %+v", pending)
	}
	ev, err := s.GetUpgrade(context.Background(), evs[0].ID)
	if err != nil || ev.InterfaceDiff == nil {
		t.Fatalf("get upgrade: %+v %v", ev, err)
	}
}
