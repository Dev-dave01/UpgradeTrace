package webhook

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/upgrade-trace/upgradetrace/internal/config"
	"github.com/upgrade-trace/upgradetrace/internal/model"
	sqlite "github.com/upgrade-trace/upgradetrace/internal/store/sqlite"
	"github.com/upgrade-trace/upgradetrace/internal/testutil"
)

func TestNotifierFiresOnWatch(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	contract := testutil.ContractID(51)
	if _, err := st.AddWatch(context.Background(), model.Watch{
		WatchType:  model.WatchTypeContract,
		WatchValue: contract,
		WebhookURL: "placeholder", // replaced below
	}); err != nil {
		t.Fatal(err)
	}

	var got model.Notification
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(200)
	}))
	defer srv.Close()

	// Point the watch at the test server.
	ws, _ := st.ListWatches(context.Background())
	if err := st.RemoveWatch(context.Background(), ws[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddWatch(context.Background(), model.Watch{
		WatchType:  model.WatchTypeContract,
		WatchValue: contract,
		WebhookURL: srv.URL,
	}); err != nil {
		t.Fatal(err)
	}

	n := &Notifier{Store: st, Cfg: config.Config{WebhookRetries: 1}, Log: testutil.TestLogger(), BaseURL: "http://x"}
	ev := model.UpgradeEvent{
		ID: 1, ContractID: model.ContractID(contract),
		LedgerSeq: 77, NewWasmHash: model.WasmHash(testutil.Wasm2),
		OldWasmHash: model.WasmHash(testutil.Wasm1), TxHash: "abc",
	}
	if err := n.NotifyUpgrade(context.Background(), ev); err != nil {
		t.Fatal(err)
	}
	if got.Type != "upgrade" || string(got.ContractID) != contract || got.Ledger != 77 {
		t.Fatalf("notification: %+v", got)
	}
	if got.DiffURL != "http://x/v1/upgrades/1/diff" {
		t.Fatalf("diff url: %s", got.DiffURL)
	}
}

func TestNotifierNoWatchNoDelivery(t *testing.T) {
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	n := &Notifier{Store: st, Cfg: config.Config{}, Log: testutil.TestLogger()}
	ev := model.UpgradeEvent{ID: 9, ContractID: "CWHOEVER"}
	if err := n.NotifyUpgrade(context.Background(), ev); err != nil {
		t.Fatal(err)
	}
}
