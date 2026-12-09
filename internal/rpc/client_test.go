package rpc

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetLatestLedger(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.Method != "getLatestLedger" {
			t.Errorf("method: %s", req.Method)
		}
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"upgradetrace","result":{"sequence":123456}}`))
	}))
	defer srv.Close()

	c := New(srv.URL)
	seq, err := c.GetLatestLedger(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if seq != 123456 {
		t.Fatalf("seq: %d", seq)
	}
}

func TestGetLedgersError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"x","error":{"code":-32600,"message":"bad params"}}`))
	}))
	defer srv.Close()

	c := New(srv.URL)
	c.MaxAttempts = 1
	if _, err := c.GetLedgers(context.Background(), 1, 1); err == nil {
		t.Fatal("expected rpc error")
	}
}

func TestRetryOnTransientFailure(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits == 1 {
			w.WriteHeader(500)
			return
		}
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"x","result":{"sequence":7}}`))
	}))
	defer srv.Close()

	c := New(srv.URL)
	c.MaxAttempts = 2
	seq, err := c.GetLatestLedger(context.Background())
	if err != nil || seq != 7 || hits != 2 {
		t.Fatalf("seq=%d hits=%d err=%v", seq, hits, err)
	}
}
