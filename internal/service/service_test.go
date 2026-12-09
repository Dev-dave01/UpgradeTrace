package service

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stellar/go-stellar-sdk/xdr"

	"github.com/upgrade-trace/upgradetrace/internal/config"
	"github.com/upgrade-trace/upgradetrace/internal/ingest"
	"github.com/upgrade-trace/upgradetrace/internal/model"
	sqlite "github.com/upgrade-trace/upgradetrace/internal/store/sqlite"
	"github.com/upgrade-trace/upgradetrace/internal/testutil"
	"github.com/upgrade-trace/upgradetrace/internal/webhook"
)

// lakeFixture writes one ledger's close meta to a directory in the
// SEP-54-ish local layout: raw XDR, gzipped.
func lakeFixture(t *testing.T, b *testutil.Builder) string {
	t.Helper()
	dir := t.TempDir()
	var raw bytes.Buffer
	if _, err := xdr.Marshal(&raw, b.Meta()); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, fmt.Sprintf("%09d.xdr.gz", b.Seq)))
	if err != nil {
		t.Fatal(err)
	}
	zw := gzip.NewWriter(f)
	if _, err := zw.Write(raw.Bytes()); err != nil {
		t.Fatal(err)
	}
	zw.Close()
	f.Close()
	return dir
}

func TestLocalLakeBackfill(t *testing.T) {
	dir := lakeFixture(t, func() *testutil.Builder {
		b := testutil.New(10, 1700000000)
		b.AddCodeEntry(testutil.Wasm1, testutil.MinimalWasm())
		b.AddInstanceEntry(testutil.ContractID(21), testutil.Wasm1)
		b.AddUpgradeEvent(testutil.ContractID(21), testutil.Wasm1, testutil.Wasm2)
		return b
	}())

	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	svc := &Service{
		Cfg:   config.Config{},
		Store: st,
		Log:   testutil.TestLogger(),
		Lake:  LocalLake{Dir: dir},
	}
	if err := svc.RunBackfill(context.Background(), 10, 10); err != nil {
		t.Fatal(err)
	}
	cursor, _ := st.GetCursor(context.Background(), "backfill")
	if cursor != 10 {
		t.Fatalf("backfill cursor: %d", cursor)
	}
	hist, err := st.History(context.Background(), model.ContractID(testutil.ContractID(21)))
	if err != nil || len(hist) != 2 {
		t.Fatalf("history after backfill: %+v %v", hist, err)
	}
	latest, _ := st.LatestLedger(context.Background())
	if latest != 10 {
		t.Fatalf("latest ledger: %d", latest)
	}
}

func TestBackfillResumable(t *testing.T) {
	dir := lakeFixture(t, testutil.New(10, 1700000000))
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	svc := &Service{Store: st, Log: testutil.TestLogger(), Lake: LocalLake{Dir: dir}}
	_ = st.SetCursor(context.Background(), "backfill", 8)
	if err := svc.RunBackfill(context.Background(), 9, 10); err != nil {
		t.Fatal(err)
	}
	cursor, _ := st.GetCursor(context.Background(), "backfill")
	if cursor != 10 {
		t.Fatalf("cursor: %d", cursor)
	}
}

func TestNotifierEndToEnd(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	contract := testutil.ContractID(31)
	b := testutil.New(20, 1700000000)
	b.AddCodeEntry(testutil.Wasm1, testutil.MinimalWasm())
	b.AddInstanceEntry(contract, testutil.Wasm1)
	b.AddCodeEntry(testutil.Wasm2, testutil.MinimalWasm())
	b.AddUpgradeEvent(contract, testutil.Wasm1, testutil.Wasm2)
	if _, err := st.ApplyFacts(context.Background(), ingest.ExtractFacts(b.Meta())); err != nil {
		t.Fatal(err)
	}

	svc := &Service{Store: st, Log: testutil.TestLogger()}
	svc.Notifiers = []Notifier{&webhook.Notifier{
		Store: st,
		Cfg:   config.Config{},
		Log:   testutil.TestLogger(),
	}}
	if _, err := svc.applyFacts(context.Background(), ingest.ExtractFacts(b.Meta())); err != nil {
		t.Fatal(err)
	}
	// No watches: no notifications, no error.
	// Add a watch and replay a further upgrade for the same flow.
	if _, err := st.AddWatch(context.Background(), watchFor(contract)); err != nil {
		t.Fatal(err)
	}
	b2 := testutil.New(21, 1700000100)
	b2.AddUpgradeEvent(contract, testutil.Wasm2, testutil.Wasm3)
	n, err := svc.applyFacts(context.Background(), ingest.ExtractFacts(b2.Meta()))
	if err != nil || n != 1 {
		t.Fatalf("apply: %d %v", n, err)
	}
	// The webhook has no receiver; delivery failure is logged, not
	// fatal. The important assertion is that no path panicked.
}

func watchFor(contract string) model.Watch {
	return model.Watch{
		WatchType:  model.WatchTypeContract,
		WatchValue: contract,
		WebhookURL: "http://127.0.0.1:1/hook",
	}
}
