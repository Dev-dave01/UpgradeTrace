package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/upgrade-trace/upgradetrace/internal/config"
	"github.com/upgrade-trace/upgradetrace/internal/ingest"
	"github.com/upgrade-trace/upgradetrace/internal/model"
	sqlite "github.com/upgrade-trace/upgradetrace/internal/store/sqlite"
	"github.com/upgrade-trace/upgradetrace/internal/testutil"
)

func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	st, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })

	contract := testutil.ContractID(7)
	b1 := testutil.New(100, 1700000000)
	b1.AddCodeEntry(testutil.Wasm1, testutil.MinimalWasm())
	b1.AddInstanceEntry(contract, testutil.Wasm1)
	n1, _ := st.ApplyFacts(context.Background(), ingest.ExtractFacts(b1.Meta()))
	b2 := testutil.New(105, 1700000500)
	b2.AddCodeEntry(testutil.Wasm2, testutil.MinimalWasm())
	b2.AddInstanceEntry(contract, testutil.Wasm2)
	b2.AddUpgradeEvent(contract, testutil.Wasm1, testutil.Wasm2)
	n2, _ := st.ApplyFacts(context.Background(), ingest.ExtractFacts(b2.Meta()))
	if n1+n2 != 2 {
		t.Fatalf("seed events: %d %d", n1, n2)
	}

	srv := New(config.Config{Network: "testnet"}, st, nil, nil, testutil.TestLogger())
	return httptest.NewServer(srv.Handler())
}

func get(t *testing.T, url string) (int, string) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var buf strings.Builder
	_, _ = io.Copy(&buf, resp.Body)
	return resp.StatusCode, buf.String()
}

func TestHistoryEndpoint(t *testing.T) {
	ts := testServer(t)
	defer ts.Close()
	code, body := get(t, ts.URL+"/v1/contracts/"+testutil.ContractID(7)+"/history")
	if code != 200 {
		t.Fatalf("code %d: %s", code, body)
	}
	var parsed struct {
		Upgrades []model.UpgradeEvent `json:"upgrades"`
	}
	if err := json.Unmarshal([]byte(body), &parsed); err != nil {
		t.Fatal(err)
	}
	if len(parsed.Upgrades) != 2 {
		t.Fatalf("upgrades: %d", len(parsed.Upgrades))
	}
}

func TestCurrentEndpoint(t *testing.T) {
	ts := testServer(t)
	defer ts.Close()
	code, body := get(t, ts.URL+"/v1/contracts/"+testutil.ContractID(7)+"/current")
	if code != 200 || !strings.Contains(body, testutil.Wasm2) {
		t.Fatalf("code %d: %s", code, body)
	}
}

func TestCurrentNotFound(t *testing.T) {
	ts := testServer(t)
	defer ts.Close()
	code, _ := get(t, ts.URL+"/v1/contracts/"+testutil.ContractID(99)+"/current")
	if code != 404 {
		t.Fatalf("expected 404, got %d", code)
	}
	code, _ = get(t, ts.URL+"/v1/contracts/not-a-strkey/current")
	if code != 400 {
		t.Fatalf("expected 400 for malformed id, got %d", code)
	}
}

func TestAdoptersEndpoint(t *testing.T) {
	ts := testServer(t)
	defer ts.Close()
	code, body := get(t, ts.URL+"/v1/wasm/"+testutil.Wasm1+"/adopters")
	if code != 200 || !strings.Contains(body, `"count":0`) {
		t.Fatalf("code %d: %s", code, body)
	}
	// Wasm2 has the one upgraded contract.
	code, body = get(t, ts.URL+"/v1/wasm/"+testutil.Wasm2+"/adopters")
	if code != 200 || !strings.Contains(body, `"count":1`) {
		t.Fatalf("code %d: %s", code, body)
	}
	// Historical view at ledger 100: contract ran Wasm1.
	code, body = get(t, ts.URL+"/v1/wasm/"+testutil.Wasm1+"/adopters?as_of_ledger=100")
	if code != 200 || !strings.Contains(body, `"count":1`) {
		t.Fatalf("as-of code %d: %s", code, body)
	}
}

func TestWatchlistRoundtrip(t *testing.T) {
	ts := testServer(t)
	defer ts.Close()

	resp, err := http.Post(ts.URL+"/v1/watchlist", "application/json",
		strings.NewReader(`{"watch_type":"contract","watch_value":"`+testutil.ContractID(7)+`","webhook_url":"https://example.com/h"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 201 {
		t.Fatalf("create: %d", resp.StatusCode)
	}
	var created model.Watch
	_ = json.NewDecoder(resp.Body).Decode(&created)
	resp.Body.Close()
	if created.ID == 0 {
		t.Fatal("id not assigned")
	}

	code, body := get(t, ts.URL+"/v1/watchlist")
	if code != 200 || !strings.Contains(body, "example.com/h") {
		t.Fatalf("list: %d %s", code, body)
	}

	req, _ := http.NewRequest(http.MethodDelete, ts.URL+"/v1/watchlist/1", nil)
	dresp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	dresp.Body.Close()
	if dresp.StatusCode != 204 {
		t.Fatalf("delete: %d", dresp.StatusCode)
	}
}

func TestRecentAndDiff(t *testing.T) {
	ts := testServer(t)
	defer ts.Close()
	code, body := get(t, ts.URL+"/v1/upgrades/recent?within_ledgers=1000")
	if code != 200 || !strings.Contains(body, testutil.ContractID(7)) {
		t.Fatalf("recent: %d %s", code, body)
	}
	// Diff of upgrade 2 (the upgrade, not the deployment).
	code, body = get(t, ts.URL+"/v1/upgrades/2/diff")
	if code != 200 || !strings.Contains(body, "unavailable") {
		t.Fatalf("diff: %d %s", code, body)
	}
}
